package app.nammatn.core.media

import android.graphics.Bitmap
import android.graphics.BitmapFactory
import android.graphics.Matrix
import android.media.ExifInterface
import java.io.ByteArrayInputStream
import java.io.ByteArrayOutputStream

/**
 * Re-encodes a picked/captured image to a metadata-free JPEG before it ever leaves the
 * device, mirroring the iOS `PhotoProcessor.resizeAndStrip` contract (longest side
 * <= [MAX_DIMENSION] px, JPEG quality [JPEG_QUALITY]).
 *
 * Because the output is produced by [Bitmap.compress] from a freshly decoded bitmap, it
 * carries **no** EXIF / GPS / maker-note metadata — the reporter's home coordinates and
 * device model are never uploaded embedded in the photo. The original EXIF orientation is
 * baked into the pixels first, so dropping the orientation tag does not visually rotate
 * the image.
 *
 * Fails open: if the bytes can't be decoded (rare for real camera/gallery JPEGs) the
 * original bytes are returned so a report is never blocked — matching the web client's
 * strip-then-fail-open behaviour. Runs synchronously; call it off the main thread.
 */
object PhotoProcessor {
    private const val MAX_DIMENSION = 2400
    private const val JPEG_QUALITY = 88

    fun stripAndResize(input: ByteArray): ByteArray = runCatching {
        val orientation = readOrientation(input)

        // Cheap bounds pass to size the sampled decode.
        val bounds = BitmapFactory.Options().apply { inJustDecodeBounds = true }
        BitmapFactory.decodeByteArray(input, 0, input.size, bounds)
        if (bounds.outWidth <= 0 || bounds.outHeight <= 0) return input

        val decodeOpts = BitmapFactory.Options().apply {
            inSampleSize = sampleSizeFor(bounds.outWidth, bounds.outHeight)
        }
        val decoded = BitmapFactory.decodeByteArray(input, 0, input.size, decodeOpts) ?: return input

        // inSampleSize only halves, so finish the exact downscale + bake orientation in one matrix.
        val matrix = Matrix().apply {
            val longest = maxOf(decoded.width, decoded.height)
            if (longest > MAX_DIMENSION) {
                val s = MAX_DIMENSION.toFloat() / longest
                postScale(s, s)
            }
            applyOrientation(orientation)
        }
        val out = if (matrix.isIdentity) decoded
        else Bitmap.createBitmap(decoded, 0, 0, decoded.width, decoded.height, matrix, true)

        val stream = ByteArrayOutputStream()
        out.compress(Bitmap.CompressFormat.JPEG, JPEG_QUALITY, stream)
        if (out !== decoded) out.recycle()
        decoded.recycle()
        stream.toByteArray()
    }.getOrDefault(input)

    private fun readOrientation(input: ByteArray): Int = runCatching {
        ByteArrayInputStream(input).use { stream ->
            ExifInterface(stream).getAttributeInt(
                ExifInterface.TAG_ORIENTATION,
                ExifInterface.ORIENTATION_NORMAL,
            )
        }
    }.getOrDefault(ExifInterface.ORIENTATION_NORMAL)

    /** Largest power-of-two subsample that keeps the longest side within 2x of the cap. */
    private fun sampleSizeFor(width: Int, height: Int): Int {
        var sample = 1
        var longest = maxOf(width, height)
        while (longest / 2 >= MAX_DIMENSION) {
            longest /= 2
            sample *= 2
        }
        return sample
    }

    private fun Matrix.applyOrientation(orientation: Int) {
        when (orientation) {
            ExifInterface.ORIENTATION_ROTATE_90 -> postRotate(90f)
            ExifInterface.ORIENTATION_ROTATE_180 -> postRotate(180f)
            ExifInterface.ORIENTATION_ROTATE_270 -> postRotate(270f)
            ExifInterface.ORIENTATION_FLIP_HORIZONTAL -> postScale(-1f, 1f)
            ExifInterface.ORIENTATION_FLIP_VERTICAL -> postScale(1f, -1f)
            ExifInterface.ORIENTATION_TRANSPOSE -> {
                postRotate(90f)
                postScale(-1f, 1f)
            }
            ExifInterface.ORIENTATION_TRANSVERSE -> {
                postRotate(270f)
                postScale(-1f, 1f)
            }
        }
    }
}
