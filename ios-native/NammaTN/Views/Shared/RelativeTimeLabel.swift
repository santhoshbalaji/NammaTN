import SwiftUI
import ImageIO
import UIKit

struct RelativeTimeLabel: View {
    let date: Date?

    var body: some View {
        if let d = date {
            Text(d, style: .relative)
                .font(.caption)
                .foregroundStyle(AppColors.ink3)
        }
    }
}

// Shared async image with cache and placeholder. Loads via `ImageDownsampler`
// instead of plain `AsyncImage` — feed/detail photos come straight off a phone
// camera (often several megapixels) and decoding them at full resolution just to
// display in a small card wastes memory and stutters scrolling. Downsampling to
// the view's own pixel size keeps decode cost proportional to what's on screen.
struct CachedAsyncImage: View {
    let url: URL?
    var contentMode: ContentMode = .fill

    @State private var image: UIImage?
    @State private var failed = false

    var body: some View {
        GeometryReader { geo in
            content(pixelWidth: geo.size.width * UIScreen.main.scale)
        }
    }

    @ViewBuilder
    private func content(pixelWidth: CGFloat) -> some View {
        Group {
            if let image {
                Image(uiImage: image).resizable().aspectRatio(contentMode: contentMode)
            } else if failed {
                Rectangle().fill(AppColors.sand)
            } else {
                Rectangle().fill(AppColors.sand).overlay(ProgressView().tint(AppColors.ink3))
            }
        }
        .task(id: url) {
            image = nil
            failed = false
            guard let url else { return }
            let maxPixel = max(1, pixelWidth)
            if let cached = await ImageDownsampler.shared.load(url: url, maxPixelSize: maxPixel) {
                image = cached
            } else {
                failed = true
            }
        }
    }
}

/// Downsamples remote images to the requested pixel size using ImageIO — avoids
/// decoding a full-resolution photo into memory just to show a thumbnail — and
/// keeps a small in-memory cache of the decoded thumbnails so re-appearing cells
/// (list recycling / scroll-back) don't re-decode.
actor ImageDownsampler {
    static let shared = ImageDownsampler()

    /// Decoded-thumbnail cache, keyed by URL. `NSCache` is thread-safe on its own,
    /// but we still route access through the actor so concurrent loads of the same
    /// URL are naturally coalesced by the `inFlight` map below.
    private let cache: NSCache<NSURL, UIImage> = {
        let c = NSCache<NSURL, UIImage>()
        c.countLimit = 200
        return c
    }()

    /// URL-backed HTTP response cache for the raw (still full-size) image bytes, so
    /// a re-download (e.g. re-opening detail after the feed already fetched the same
    /// photo) hits disk instead of the network. Thumbnails themselves are cached
    /// separately in `cache` above, decoded at whatever size was last requested.
    private static let urlCache = URLCache(
        memoryCapacity: 20 * 1024 * 1024,   // 20 MB
        diskCapacity: 200 * 1024 * 1024,    // 200 MB
        directory: nil)

    private let session: URLSession = {
        let config = URLSessionConfiguration.default
        config.urlCache = ImageDownsampler.urlCache
        config.requestCachePolicy = .returnCacheDataElseLoad
        return URLSession(configuration: config)
    }()

    /// In-flight loads keyed by cache key, so concurrent requests for the same
    /// URL+size (e.g. a card appearing while it's still scrolling into place) share
    /// one download+decode instead of duplicating the work.
    private var inFlight: [String: Task<UIImage?, Never>] = [:]

    func load(url: URL, maxPixelSize: CGFloat) async -> UIImage? {
        let pixelSize = max(1, Int(maxPixelSize.rounded()))
        let key = "\(url.absoluteString)#\(pixelSize)"
        guard let cacheKey = NSURL(string: key) else { return nil }

        if let cached = cache.object(forKey: cacheKey) {
            return cached
        }
        if let existing = inFlight[key] {
            return await existing.value
        }

        let task = Task<UIImage?, Never> { [session] in
            guard let (data, _) = try? await session.data(from: url) else { return nil }
            return Self.downsample(data: data, maxPixelSize: pixelSize)
        }
        inFlight[key] = task
        let result = await task.value
        inFlight[key] = nil
        if let result {
            cache.setObject(result, forKey: cacheKey)
        }
        return result
    }

    /// ImageIO thumbnail decode — creates the CGImage at (approximately) the
    /// requested pixel size directly from the source, never materialising the
    /// full-resolution bitmap in memory.
    nonisolated private static func downsample(data: Data, maxPixelSize: Int) -> UIImage? {
        let sourceOptions = [kCGImageSourceShouldCache: false] as CFDictionary
        guard let source = CGImageSourceCreateWithData(data as CFData, sourceOptions) else { return nil }

        let thumbnailOptions: [CFString: Any] = [
            kCGImageSourceCreateThumbnailFromImageAlways: true,
            kCGImageSourceThumbnailMaxPixelSize: maxPixelSize,
            kCGImageSourceCreateThumbnailWithTransform: true,
            kCGImageSourceShouldCacheImmediately: true,
        ]
        guard let cgImage = CGImageSourceCreateThumbnailAtIndex(source, 0, thumbnailOptions as CFDictionary) else {
            return nil
        }
        return UIImage(cgImage: cgImage)
    }
}
