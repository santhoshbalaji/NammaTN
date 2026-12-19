import Foundation
import ImageIO
import UniformTypeIdentifiers

// Strips EXIF metadata and re-compresses to JPEG at the given quality.
// Run on a background thread (Task.detached / actor).
func stripExifAndCompress(_ data: Data, quality: CGFloat = 0.88) -> Data? {
    guard
        let source = CGImageSourceCreateWithData(data as CFData, nil),
        let cgImage = CGImageSourceCreateImageAtIndex(source, 0, nil)
    else { return nil }

    let output = NSMutableData()
    guard let dest = CGImageDestinationCreateWithData(
        output, UTType.jpeg.identifier as CFString, 1, nil
    ) else { return nil }

    // Empty properties dict omits all EXIF/GPS/TIFF metadata
    CGImageDestinationAddImage(dest, cgImage, [
        kCGImageDestinationLossyCompressionQuality: quality
    ] as CFDictionary)
    guard CGImageDestinationFinalize(dest) else { return nil }
    return output as Data
}

// Resize to max 2400px on the longer side before stripping.
func resizeAndStrip(_ data: Data, maxDimension: CGFloat = 2400, quality: CGFloat = 0.88) -> Data {
    guard let source = CGImageSourceCreateWithData(data as CFData, nil),
          var cgImage = CGImageSourceCreateImageAtIndex(source, 0, nil)
    else { return data }

    let w = CGFloat(cgImage.width)
    let h = CGFloat(cgImage.height)
    let longest = max(w, h)
    if longest > maxDimension {
        let scale = maxDimension / longest
        let newW  = Int(w * scale)
        let newH  = Int(h * scale)
        let ctx   = CGContext(data: nil, width: newW, height: newH,
                              bitsPerComponent: 8, bytesPerRow: 0,
                              space: cgImage.colorSpace ?? CGColorSpaceCreateDeviceRGB(),
                              bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue)
        ctx?.draw(cgImage, in: CGRect(x: 0, y: 0, width: newW, height: newH))
        if let resized = ctx?.makeImage() { cgImage = resized }
    }

    let output = NSMutableData()
    guard let dest = CGImageDestinationCreateWithData(
        output, UTType.jpeg.identifier as CFString, 1, nil
    ) else { return data }
    CGImageDestinationAddImage(dest, cgImage, [kCGImageDestinationLossyCompressionQuality: quality] as CFDictionary)
    guard CGImageDestinationFinalize(dest) else { return data }
    return output as Data
}
