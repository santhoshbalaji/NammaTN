package app.nammatn.feature.xaccountability

import android.graphics.Bitmap
import android.graphics.Canvas
import android.graphics.LinearGradient
import android.graphics.Paint
import android.graphics.Path
import android.graphics.RectF
import android.graphics.Shader
import android.graphics.Typeface
import androidx.core.graphics.ColorUtils
import androidx.core.graphics.createBitmap
import androidx.core.graphics.withClip
import app.nammatn.feature.xaccountability.XLogic.StepState
import java.io.ByteArrayOutputStream
import kotlin.math.max
import kotlin.math.min

/**
 * Colours for the share card, resolved from the app theme / design tokens by the
 * caller ([rememberShareCardPalette]) — this file never hard-codes a colour. Names
 * mirror the CSS tokens `share-card.service.ts` resolves.
 */
data class ShareCardPalette(
    val frame: Int,
    val paper: Int,
    val surface: Int,
    val textPrimary: Int,
    val textSecondary: Int,
    val textMuted: Int,
    val inverse: Int,
    val border: Int,
    val brand: Int,
    val brandStrong: Int,
    val accent: Int,
    val accentSoft: Int,
    val ink: Int,
    val chipText: Int,
)

/** Already-localised fixed copy drawn on the card. */
data class ShareCardStrings(
    val publicRecord: String,
    val citizenReport: String,
    val civicIssue: String,
    val accountability: String,
    val taggedOnX: String,
    val postedByCitizen: String,
    val disclosure: String,
    val openToVerify: String,
    val communityTracked: String,
)

/** The accountability panel: headline, ladder steps (label + state), handles tagged. */
data class ShareCardAccountability(
    val headline: String,
    val steps: List<Pair<String, StepState>>,
    val tagged: List<String>,
)

/** Issue facts drawn on the card. */
data class ShareCardData(
    val issueId: Int,
    val title: String,
    val description: String?,
    val categoryName: String?,
    val statusLabel: String?,
    val statusColor: Int,
    val place: String?,
    val url: String,
    val accountability: ShareCardAccountability?,
)

/**
 * Builds the 1080 × 1350 portrait post image and the 1200 × 630 landscape link
 * preview with `android.graphics`, mirroring the web `ShareCardService` layout
 * (same coordinates, same hierarchy). All text uses the bundled Noto Sans Tamil
 * [typeface] (system fallback covers any Latin/emoji glyphs it lacks), so Tamil
 * shapes correctly regardless of the device's fonts.
 */
class ShareCardRenderer(
    private val typeface: Typeface,
    private val palette: ShareCardPalette,
    private val strings: ShareCardStrings,
) {

    private val paint = Paint(Paint.ANTI_ALIAS_FLAG or Paint.SUBPIXEL_TEXT_FLAG).apply { typeface = this@ShareCardRenderer.typeface }

    private fun font(weight: Int, size: Float) {
        paint.textSize = size
        paint.typeface = typeface
        // Variable-font weight (API 26+); fall back to synthetic bold if unsupported.
        val applied = runCatching { paint.setFontVariationSettings("'wght' ${weight.coerceIn(100, 900)}") }.getOrDefault(false)
        paint.isFakeBoldText = !applied && weight >= 700
        paint.style = Paint.Style.FILL
        paint.shader = null
        paint.textAlign = Paint.Align.LEFT
    }

    private fun fill(color: Int) {
        paint.shader = null
        paint.style = Paint.Style.FILL
        paint.color = color
        paint.alpha = android.graphics.Color.alpha(color)
    }

    fun portrait(d: ShareCardData, photo: Bitmap?): Bitmap {
        val w = 1080
        val h = 1350
        val bmp = createBitmap(w, h)
        val c = Canvas(bmp)
        val p = palette
        val cardX = 28f
        val cardY = 28f
        val x = 76f
        val right = w - x
        val contentW = right - x

        // A dark outer frame keeps the exported image legible against any feed.
        c.drawColor(p.frame)
        fillRoundRect(c, cardX, cardY, w - cardX * 2, h - cardY * 2, 38f, p.paper)

        // Compact registry header.
        fill(p.textPrimary); font(800, 27f)
        c.drawText("NammaTN", x, 82f, paint)
        fill(p.textMuted); font(700, 16f)
        c.drawText(strings.publicRecord, x, 106f, paint)
        val recordId = d.issueId.toString()
        fill(p.textSecondary); font(800, 22f); paint.textAlign = Paint.Align.RIGHT
        c.drawText("#$recordId", right, 88f, paint)
        paint.textAlign = Paint.Align.LEFT
        fill(p.accent)
        c.drawRect(x, 126f, x + contentW, 131f, paint)

        // Evidence hero: the photo, or the civic-record pattern.
        val heroX = 56f
        val heroY = 153f
        val heroW = w - heroX * 2
        val heroH = 310f
        c.withClip(roundRectPath(heroX, heroY, heroW, heroH, 25f)) {
            if (photo != null) {
                drawCover(c, photo, heroX, heroY, heroW, heroH)
                paint.shader = LinearGradient(
                    heroX, heroY, heroX + heroW, heroY + heroH,
                    intArrayOf(alpha(p.ink, 0.84f), alpha(p.ink, 0.28f), alpha(p.ink, 0.08f)),
                    floatArrayOf(0f, 0.58f, 1f), Shader.TileMode.CLAMP,
                )
                c.drawRect(heroX, heroY, heroX + heroW, heroY + heroH, paint)
                paint.shader = null
            } else {
                paint.shader = LinearGradient(
                    heroX, heroY, heroX + heroW, heroY + heroH,
                    intArrayOf(p.brandStrong, p.brand, p.ink), floatArrayOf(0f, 0.64f, 1f), Shader.TileMode.CLAMP,
                )
                c.drawRect(heroX, heroY, heroX + heroW, heroY + heroH, paint)
                paint.shader = null
                drawRegistryPattern(c, heroX, heroY, heroW, heroH)
            }
            val heroTextX = heroX + 42f
            fill(p.inverse); font(800, 19f)
            c.drawText(strings.citizenReport, heroTextX, heroY + 61f, paint)
            fill(p.inverse); font(750, 43f)
            drawWrapped(c, d.categoryName?.takeIf { it.isNotBlank() } ?: strings.civicIssue, heroTextX, heroY + 120f,
                if (photo != null) heroW - 180f else heroW - 390f, 53f, 2)
            font(800, 102f); paint.textAlign = Paint.Align.RIGHT
            fill(alpha(p.inverse, if (photo != null) 0.78f else 0.2f))
            c.drawText("#$recordId", heroX + heroW - 38f, heroY + 116f, paint)
            paint.textAlign = Paint.Align.LEFT
            d.statusLabel?.takeIf { it.isNotBlank() }?.let { raw ->
                val label = raw.uppercase()
                font(800, 20f)
                val chipW = min(paint.measureText(label) + 72f, 360f)
                fillRoundRect(c, heroTextX, heroY + heroH - 70f, chipW, 43f, 22f, p.paper)
                fill(d.statusColor)
                c.drawCircle(heroTextX + 23f, heroY + heroH - 48.5f, 7f, paint)
                fill(p.chipText); font(800, 20f)
                c.drawText(ellipsize(label, chipW - 58f), heroTextX + 42f, heroY + heroH - 41f, paint)
            }
        }

        // The issue itself is the strongest element; supporting metadata stays quiet.
        var y = 529f
        fill(p.textPrimary); font(800, 57f)
        y = drawWrapped(c, d.title, x, y, contentW, 68f, 2) + 46f
        val place = d.place?.takeIf { it.isNotBlank() }
        if (place != null) {
            fill(p.accent)
            c.drawCircle(x + 8f, y - 9f, 8f, paint)
            fill(p.textSecondary); font(600, 27f)
            c.drawText(ellipsize(place, contentW - 30f), x + 28f, y, paint)
            y += 48f
        }
        val desc = d.description?.trim().orEmpty()
        if (desc.isNotEmpty() && y < 806f) {
            fill(p.textSecondary); font(450, 28f)
            drawWrapped(c, desc, x, y, contentW, 40f, if (y < 756f) 2 else 1)
        }

        val contextY = 815f
        d.accountability?.let { drawAccountability(c, it, x, contextY, contentW, 250f) }

        // This disclosure travels with the image when it leaves the app.
        val noticeY = 1085f
        val noticeH = 132f
        fillRoundRect(c, x, noticeY, contentW, noticeH, 18f, p.accentSoft)
        fillRoundRect(c, x, noticeY, 7f, noticeH, 4f, p.accent)
        fill(p.brand); font(800, 17f)
        c.drawText(strings.postedByCitizen, x + 32f, noticeY + 39f, paint)
        fill(p.textPrimary); font(600, 18f)
        drawWrapped(c, strings.disclosure, x + 32f, noticeY + 76f, contentW - 64f, 26f, 3)

        // Quiet footer: brand/action on the left, durable public URL on the right.
        stroke(p.border, 2f)
        c.drawLine(x, 1240f, right, 1240f, paint)
        fill(p.textPrimary); font(800, 23f)
        c.drawText("NammaTN", x, 1281f, paint)
        fill(p.textMuted); font(600, 17f)
        c.drawText(strings.openToVerify, x, 1305f, paint)
        fill(p.textSecondary); font(700, 20f); paint.textAlign = Paint.Align.RIGHT
        c.drawText(ellipsize(displayUrl(d.url), 480f), right, 1293f, paint)
        paint.textAlign = Paint.Align.LEFT
        return bmp
    }

    /** 1200 × 630 link-preview card: photo on the left, issue + escalation on the right. */
    fun landscape(d: ShareCardData, photo: Bitmap?): Bitmap {
        val w = 1200
        val h = 630
        val bmp = createBitmap(w, h)
        val c = Canvas(bmp)
        val p = palette
        c.drawColor(p.paper)

        val pw = 470f
        c.withClip(0f, 0f, pw, h.toFloat()) {
            if (photo != null) {
                drawCover(c, photo, 0f, 0f, pw, h.toFloat())
            } else {
                paint.shader = LinearGradient(
                    0f, 0f, pw, h.toFloat(), intArrayOf(p.brandStrong, p.brand, p.ink),
                    floatArrayOf(0f, 0.64f, 1f), Shader.TileMode.CLAMP,
                )
                c.drawRect(0f, 0f, pw, h.toFloat(), paint)
                paint.shader = null
                drawRegistryPattern(c, 0f, 0f, pw, h.toFloat())
            }
            paint.shader = LinearGradient(
                0f, h * 0.55f, 0f, h.toFloat(), intArrayOf(alpha(p.ink, 0f), alpha(p.ink, 0.78f)),
                null, Shader.TileMode.CLAMP,
            )
            c.drawRect(0f, 0f, pw, h.toFloat(), paint)
            paint.shader = null
        }
        fill(p.inverse); font(800, 64f)
        c.drawText("#${d.issueId}", 34f, h - 40f, paint)
        fill(p.accent)
        c.drawRect(pw, 0f, pw + 8f, h.toFloat(), paint)

        val x = pw + 56f
        val cw = w - x - 52f
        fill(p.textPrimary); font(800, 26f)
        c.drawText("NammaTN", x, 68f, paint)
        fill(p.textSecondary); font(700, 15f)
        c.drawText(strings.publicRecord, x, 88f, paint)

        var y = 150f
        fill(p.brand); font(800, 18f)
        c.drawText(ellipsize((d.categoryName?.takeIf { it.isNotBlank() } ?: strings.civicIssue).uppercase(), cw), x, y, paint)
        y += 50f
        fill(p.textPrimary); font(800, 40f)
        y = drawWrapped(c, d.title, x, y, cw, 50f, 3) + 42f
        d.place?.takeIf { it.isNotBlank() }?.let {
            fill(p.textSecondary); font(600, 22f)
            c.drawText(ellipsize(it, cw), x, y, paint)
        }

        val a = d.accountability
        val panelY = h - 168f
        fillRoundRect(c, x, panelY, cw, 116f, 18f, p.accentSoft)
        fillRoundRect(c, x, panelY, 7f, 116f, 4f, p.accent)
        fill(p.brand); font(800, 15f)
        c.drawText(if (a != null) strings.accountability else strings.communityTracked, x + 26f, panelY + 34f, paint)
        fill(p.textPrimary); font(800, 26f)
        c.drawText(ellipsize(a?.headline ?: d.statusLabel.orEmpty(), cw - 52f), x + 26f, panelY + 70f, paint)
        fill(p.textSecondary); font(700, 18f)
        c.drawText(ellipsize(displayUrl(d.url), cw - 52f), x + 26f, panelY + 100f, paint)
        return bmp
    }

    /** Escalation panel: headline, step ladder and the officials tagged on X. */
    private fun drawAccountability(c: Canvas, a: ShareCardAccountability, x: Float, y: Float, w: Float, h: Float) {
        val p = palette
        fillRoundRect(c, x, y, w, h, 22f, p.surface)
        stroke(p.border, 2f)
        c.drawPath(roundRectPath(x, y, w, h, 22f), paint)
        fillRoundRect(c, x, y, 7f, h, 4f, p.brand)

        fill(p.brand); font(800, 18f)
        c.drawText(strings.accountability, x + 32f, y + 42f, paint)
        fill(p.textPrimary); font(800, 31f)
        c.drawText(ellipsize(a.headline, w - 64f), x + 32f, y + 86f, paint)

        val steps = a.steps.take(5)
        val left = x + 52f
        val span = w - 104f
        val gap = if (steps.size > 1) span / (steps.size - 1) else 0f
        val lineY = y + 128f
        stroke(p.border, 4f)
        c.drawLine(left, lineY, left + span, lineY, paint)
        steps.forEachIndexed { k, (label, state) ->
            val cx = left + gap * k
            if (k > 0 && state != StepState.Next) {
                stroke(p.brand, 4f)
                c.drawLine(left + gap * (k - 1), lineY, cx, lineY, paint)
            }
            val r = if (state == StepState.Now) 15f else 11f
            fill(
                when (state) {
                    StepState.Next -> p.surface
                    StepState.Now -> p.accent
                    StepState.Done -> p.brand
                },
            )
            c.drawCircle(cx, lineY, r, paint)
            stroke(if (state == StepState.Next) p.border else p.brand, 4f)
            c.drawCircle(cx, lineY, r, paint)
            fill(if (state == StepState.Next) p.textMuted else p.textPrimary)
            font(if (state == StepState.Now) 800 else 650, 17f)
            paint.textAlign = when (k) {
                0 -> Paint.Align.LEFT
                steps.size - 1 -> Paint.Align.RIGHT
                else -> Paint.Align.CENTER
            }
            val tx = when (k) {
                0 -> cx - 11f
                steps.size - 1 -> cx + 11f
                else -> cx
            }
            c.drawText(ellipsize(label, max(gap - 12f, 140f)), tx, lineY + 40f, paint)
            paint.textAlign = Paint.Align.LEFT
        }

        if (a.tagged.isNotEmpty()) {
            fill(p.textSecondary); font(700, 17f)
            val label = strings.taggedOnX + ":  "
            c.drawText(label, x + 32f, y + h - 30f, paint)
            val lw = paint.measureText(label)
            fill(p.brand); font(800, 19f)
            c.drawText(ellipsize(a.tagged.joinToString("  ") { "@$it" }, w - 64f - lw), x + 32f + lw, y + h - 30f, paint)
        }
    }

    /** Restrained registry/grid motif for reports without an image. */
    private fun drawRegistryPattern(c: Canvas, x: Float, y: Float, w: Float, h: Float) {
        val p = palette
        stroke(alpha(p.inverse, 0.12f), 1f)
        var gx = x + 32f
        while (gx < x + w) { c.drawLine(gx, y, gx, y + h, paint); gx += 56f }
        var gy = y + 30f
        while (gy < y + h) { c.drawLine(x, gy, x + w, gy, paint); gy += 56f }
        val cx = x + w - 152f
        val cy = y + h / 2f + 8f
        stroke(alpha(p.accent, 0.42f), 4f)
        for (radius in listOf(52f, 88f, 124f)) c.drawCircle(cx, cy, radius, paint)
        fill(alpha(p.accent, 0.9f))
        c.drawCircle(cx, cy, 17f, paint)
    }

    /** Draws an image scaled to cover a box (centre-crop), like CSS object-fit: cover. */
    private fun drawCover(c: Canvas, img: Bitmap, x: Float, y: Float, w: Float, h: Float) {
        val imageRatio = img.width.toFloat() / img.height.toFloat()
        val boxRatio = w / h
        var dw = w
        var dh = h
        var dx = x
        var dy = y
        if (imageRatio > boxRatio) {
            dw = h * imageRatio
            dx = x - (dw - w) / 2f
        } else {
            dh = w / imageRatio
            dy = y - (dh - h) / 2f
        }
        val bp = Paint(Paint.ANTI_ALIAS_FLAG or Paint.FILTER_BITMAP_FLAG)
        c.drawBitmap(img, null, RectF(dx, dy, dx + dw, dy + dh), bp)
    }

    private fun stroke(color: Int, width: Float) {
        paint.shader = null
        paint.style = Paint.Style.STROKE
        paint.strokeWidth = width
        paint.color = color
    }

    private fun roundRectPath(x: Float, y: Float, w: Float, h: Float, r: Float): Path {
        val radius = min(r, min(w / 2f, h / 2f))
        return Path().apply { addRoundRect(RectF(x, y, x + w, y + h), radius, radius, Path.Direction.CW) }
    }

    private fun fillRoundRect(c: Canvas, x: Float, y: Float, w: Float, h: Float, r: Float, color: Int) {
        fill(color)
        c.drawPath(roundRectPath(x, y, w, h, r), paint)
    }

    /** Draws wrapped text and returns the baseline of the last rendered line. */
    private fun drawWrapped(c: Canvas, text: String, x: Float, y: Float, maxW: Float, lineH: Float, maxLines: Int): Float {
        val lines = wrapLines(text, maxW, maxLines)
        lines.forEachIndexed { i, line -> c.drawText(line, x, y + i * lineH, paint) }
        return y + max(0, lines.size - 1) * lineH
    }

    private fun wrapLines(text: String, maxW: Float, maxLines: Int): List<String> {
        val words = text.trim().split(Regex("\\s+")).filter { it.isNotEmpty() }
        if (words.isEmpty()) return listOf("")
        val lines = mutableListOf<String>()
        var line = ""
        for (i in words.indices) {
            val test = if (line.isEmpty()) words[i] else "$line ${words[i]}"
            if (paint.measureText(test) <= maxW || line.isEmpty()) {
                line = test
                continue
            }
            if (lines.size == maxLines - 1) {
                lines += ellipsize((listOf(line) + words.drop(i)).joinToString(" "), maxW)
                return lines
            }
            lines += ellipsize(line, maxW)
            line = words[i]
        }
        if (lines.size < maxLines) lines += ellipsize(line, maxW)
        return lines
    }

    /** Trims [value] with an ellipsis until it fits [maxW] (code-point safe). */
    private fun ellipsize(value: String, maxW: Float): String {
        val clean = value.trim()
        if (paint.measureText(clean) <= maxW) return clean
        var text = clean
        while (text.codePointCount(0, text.length) > 1 && paint.measureText("${text.trimEnd()}…") > maxW) {
            text = text.substring(0, text.offsetByCodePoints(text.length, -1))
        }
        return "${text.trimEnd()}…"
    }

    private fun alpha(color: Int, a: Float): Int =
        ColorUtils.setAlphaComponent(color, (a.coerceIn(0f, 1f) * 255).toInt())

    companion object {
        /** `nammatn.in/i/42` style display of a share URL (host + path, no scheme/query). */
        fun displayUrl(value: String): String = runCatching {
            val uri = java.net.URI(value)
            ("${uri.host.orEmpty()}${uri.path.orEmpty()}").trimEnd('/').ifEmpty { null }
        }.getOrNull() ?: value.replace(Regex("^https?://"), "")

        fun toPng(bitmap: Bitmap): ByteArray =
            ByteArrayOutputStream().use { out ->
                bitmap.compress(Bitmap.CompressFormat.PNG, 100, out)
                out.toByteArray()
            }
    }
}
