import SwiftUI
import UIKit

/// What the X share images show: the public issue record plus its escalation
/// state. Port of the web `ShareCardData` + `ShareCardAccountability`.
struct XShareCardData {
    struct Step {
        let label: String
        let state: XAccountability.CardStepState
    }

    let issueId: Int
    let title: String
    let description: String?
    let photo: UIImage?
    let categoryName: String?
    let statusLabel: String?
    let statusColor: Color
    let district: String?
    let constituency: String?
    let url: String
    /// e.g. "Day 15 · Escalated to the Minister" (already translated).
    let headline: String
    let steps: [Step]
    /// Handles tagged in the post, without "@".
    let tagged: [String]

    var place: String {
        [constituency, district].compactMap { $0?.trimmingCharacters(in: .whitespaces) }
            .filter { !$0.isEmpty }.joined(separator: " · ")
    }
}

/// Renders the X share images with SwiftUI `ImageRenderer` (scale 1, exact pixel
/// sizes), mirroring `src/app/core/share/share-card.service.ts`:
///   • `portrait`  — 1080 × 1350, attached to the citizen's post;
///   • `landscape` — 1200 × 630, uploaded as the link-preview card.
/// All text uses the bundled Noto Sans Tamil so Tamil shapes correctly. The card is
/// always drawn with the light theme tokens so a shared image looks the same
/// regardless of the sharer's appearance setting.
@MainActor
enum XShareCardRenderer {
    static let portraitSize = CGSize(width: 1080, height: 1350)
    static let landscapeSize = CGSize(width: 1200, height: 630)
    /// Family name of the bundled font (Resources/Fonts/NotoSansTamil.ttf, OFL).
    nonisolated static let fontFamily = "Noto Sans Tamil"

    static func portrait(_ d: XShareCardData) -> UIImage? {
        render(size: portraitSize) { ctx, _ in drawPortrait(ctx, d) }
    }

    static func landscape(_ d: XShareCardData) -> UIImage? {
        render(size: landscapeSize) { ctx, _ in drawLandscape(ctx, d) }
    }

    private static func render(size: CGSize,
                               _ draw: @escaping (GraphicsContext, CGSize) -> Void) -> UIImage? {
        let view = Canvas(opaque: true, rendersAsynchronously: false) { ctx, sz in draw(ctx, sz) }
            .frame(width: size.width, height: size.height)
            .environment(\.colorScheme, .light)
        let renderer = ImageRenderer(content: view)
        renderer.scale = 1
        renderer.isOpaque = true
        renderer.proposedSize = ProposedViewSize(size)
        return renderer.uiImage
    }

    // MARK: - Palette (theme tokens, light)

    private enum C {
        static let ink = AppColors.navy                 // --stone-950 / frame
        static let frame = AppColors.ink                // --text-primary
        static let paper = AppColors.card               // --surface-card
        static let surface = AppColors.muted            // --surface-muted
        static let textPrimary = AppColors.ink          // --text-primary
        static let textSecondary = AppColors.ink2       // --text-secondary
        static let textMuted = AppColors.ink2           // --text-muted (AA on paper)
        static let inverse = Color.white                // --text-inverse
        static let border = AppColors.border            // --border-default
        static let brand = AppColors.brandFill          // --brand-fill
        static let brandBright = AppColors.brand        // logo gradient start
        static let accent = AppColors.civicBright         // --civic-mid
        static let accentSoft = AppColors.civicSoft       // --civic-soft
        /// Scrim over photos (rgba(12,14,18,…) on the web) — black at the same alphas.
        static func scrim(_ a: Double) -> Color { Color.black.opacity(a) }
    }

    // MARK: - Portrait 1080 × 1350

    private static func drawPortrait(_ ctx: GraphicsContext, _ d: XShareCardData) {
        let W: CGFloat = 1080, H: CGFloat = 1350
        let p = Painter(ctx: ctx)
        let x: CGFloat = 76, right = W - 76, contentW = right - x

        ctx.fill(Path(CGRect(x: 0, y: 0, width: W, height: H)), with: .color(C.frame))
        ctx.fill(Path(roundedRect: CGRect(x: 28, y: 28, width: W - 56, height: H - 56), cornerRadius: 38),
                 with: .color(C.paper))

        // Registry header.
        drawLogo(ctx, CGRect(x: x, y: 61, width: 46, height: 46))
        let brandX = x + 60
        p.text("NammaTN", x: brandX, baseline: 82, size: 27, weight: .heavy, color: C.textPrimary)
        p.text("PUBLIC ISSUE RECORD".loc, x: brandX, baseline: 106, size: 16, weight: .bold, color: C.textMuted)
        p.text("#\(d.issueId)", x: right, baseline: 88, size: 22, weight: .heavy, color: C.textSecondary, align: .trailing)
        ctx.fill(Path(CGRect(x: x, y: 126, width: contentW, height: 5)), with: .color(C.accent))

        // Evidence hero.
        let hero = CGRect(x: 56, y: 153, width: W - 112, height: 310)
        var heroCtx = ctx
        heroCtx.clip(to: Path(roundedRect: hero, cornerRadius: 25))
        if let photo = d.photo {
            heroCtx.draw(Image(uiImage: photo), in: coverRect(photo.size, in: hero))
            heroCtx.fill(Path(hero), with: .linearGradient(
                Gradient(stops: [.init(color: C.scrim(0.84), location: 0), .init(color: C.scrim(0.28), location: 0.58),
                                 .init(color: C.scrim(0.08), location: 1)]),
                startPoint: hero.origin, endPoint: CGPoint(x: hero.maxX, y: hero.maxY)))
        } else {
            drawWash(heroCtx, hero)
            drawRegistryPattern(heroCtx, hero)
        }
        let hp = Painter(ctx: heroCtx)
        let heroTextX = hero.minX + 42
        hp.text("CITIZEN REPORT · COMMUNITY TRACKED".loc, x: heroTextX, baseline: hero.minY + 61,
                size: 19, weight: .heavy, color: C.inverse, maxWidth: hero.width - 84)
        hp.wrapped(d.categoryName ?? "Civic issue".loc, x: heroTextX, baseline: hero.minY + 120,
                   maxWidth: d.photo != nil ? hero.width - 180 : hero.width - 390, lineHeight: 53, maxLines: 2,
                   size: 43, weight: .bold, color: C.inverse)
        var idCtx = heroCtx
        idCtx.opacity = d.photo != nil ? 0.78 : 0.2
        Painter(ctx: idCtx).text("#\(d.issueId)", x: hero.maxX - 38, baseline: hero.minY + 116,
                                 size: 102, weight: .heavy, color: C.inverse, align: .trailing)
        if let status = d.statusLabel, !status.isEmpty {
            let label = status.uppercased()
            let chipW = min(hp.width(label, size: 20, weight: .heavy) + 72, 360)
            let chip = CGRect(x: heroTextX, y: hero.maxY - 70, width: chipW, height: 43)
            heroCtx.fill(Path(roundedRect: chip, cornerRadius: 22), with: .color(C.paper))
            heroCtx.fill(Path(ellipseIn: CGRect(x: heroTextX + 16, y: hero.maxY - 55.5, width: 14, height: 14)),
                         with: .color(d.statusColor))
            hp.text(label, x: heroTextX + 42, baseline: hero.maxY - 41, size: 20, weight: .heavy,
                    color: C.ink, maxWidth: chipW - 58)
        }

        // The issue itself.
        var y = p.wrapped(d.title, x: x, baseline: 529, maxWidth: contentW, lineHeight: 68, maxLines: 2,
                          size: 57, weight: .heavy, color: C.textPrimary) + 46
        if !d.place.isEmpty {
            ctx.fill(Path(ellipseIn: CGRect(x: x, y: y - 17, width: 16, height: 16)), with: .color(C.accent))
            p.text(d.place, x: x + 28, baseline: y, size: 27, weight: .semibold, color: C.textSecondary,
                   maxWidth: contentW - 30)
            y += 48
        }
        if let desc = d.description?.trimmingCharacters(in: .whitespacesAndNewlines), !desc.isEmpty, y < 806 {
            p.wrapped(desc, x: x, baseline: y, maxWidth: contentW, lineHeight: 40, maxLines: y < 756 ? 2 : 1,
                      size: 28, weight: .regular, color: C.textSecondary)
        }

        drawAccountability(ctx, d, CGRect(x: x, y: 815, width: contentW, height: 250))

        // Disclosure that travels with the image.
        let notice = CGRect(x: x, y: 1085, width: contentW, height: 132)
        ctx.fill(Path(roundedRect: notice, cornerRadius: 18), with: .color(C.accentSoft))
        ctx.fill(Path(roundedRect: CGRect(x: x, y: notice.minY, width: 7, height: notice.height), cornerRadius: 4),
                 with: .color(C.accent))
        p.text("POSTED BY A CITIZEN ON X".loc, x: x + 32, baseline: notice.minY + 39, size: 17, weight: .heavy,
               color: C.brand, maxWidth: contentW - 64)
        p.wrapped("Officials are tagged publicly by a citizen. A post on X is not an official complaint; the community verifies progress on NammaTN.".loc,
                  x: x + 32, baseline: notice.minY + 76, maxWidth: contentW - 64, lineHeight: 26, maxLines: 3,
                  size: 18, weight: .semibold, color: C.textPrimary)

        // Footer.
        var line = Path()
        line.move(to: CGPoint(x: x, y: 1240))
        line.addLine(to: CGPoint(x: right, y: 1240))
        ctx.stroke(line, with: .color(C.border), lineWidth: 2)
        drawLogo(ctx, CGRect(x: x, y: 1261, width: 42, height: 42))
        let fx = x + 55
        p.text("NammaTN", x: fx, baseline: 1281, size: 23, weight: .heavy, color: C.textPrimary)
        p.text("Open to verify or follow".loc, x: fx, baseline: 1305, size: 17, weight: .semibold, color: C.textMuted,
               maxWidth: 420)
        p.text(displayURL(d.url), x: right, baseline: 1293, size: 20, weight: .bold, color: C.textSecondary,
               align: .trailing, maxWidth: 480)
    }

    /// Escalation panel: headline, step ladder and the officials tagged on X.
    private static func drawAccountability(_ ctx: GraphicsContext, _ d: XShareCardData, _ r: CGRect) {
        let p = Painter(ctx: ctx)
        ctx.fill(Path(roundedRect: r, cornerRadius: 22), with: .color(C.surface))
        ctx.stroke(Path(roundedRect: r, cornerRadius: 22), with: .color(C.border), lineWidth: 2)
        ctx.fill(Path(roundedRect: CGRect(x: r.minX, y: r.minY, width: 7, height: r.height), cornerRadius: 4),
                 with: .color(C.brand))
        p.text("PUBLIC ACCOUNTABILITY ON X".loc, x: r.minX + 32, baseline: r.minY + 42, size: 18, weight: .heavy,
               color: C.brand, maxWidth: r.width - 64)
        p.text(d.headline, x: r.minX + 32, baseline: r.minY + 86, size: 31, weight: .heavy, color: C.textPrimary,
               maxWidth: r.width - 64)

        let steps = Array(d.steps.prefix(5))
        let left = r.minX + 52, span = r.width - 104
        let gap = steps.count > 1 ? span / CGFloat(steps.count - 1) : 0
        let lineY = r.minY + 128
        var base = Path()
        base.move(to: CGPoint(x: left, y: lineY))
        base.addLine(to: CGPoint(x: left + span, y: lineY))
        ctx.stroke(base, with: .color(C.border), lineWidth: 4)
        for (k, st) in steps.enumerated() {
            let cx = left + gap * CGFloat(k)
            if k > 0 && st.state != .next {
                var seg = Path()
                seg.move(to: CGPoint(x: left + gap * CGFloat(k - 1), y: lineY))
                seg.addLine(to: CGPoint(x: cx, y: lineY))
                ctx.stroke(seg, with: .color(C.brand), lineWidth: 4)
            }
            let radius: CGFloat = st.state == .now ? 15 : 11
            let dot = Path(ellipseIn: CGRect(x: cx - radius, y: lineY - radius, width: radius * 2, height: radius * 2))
            ctx.fill(dot, with: .color(st.state == .next ? C.surface : st.state == .now ? C.accent : C.brand))
            ctx.stroke(dot, with: .color(st.state == .next ? C.border : C.brand), lineWidth: 4)
            let align: Painter.Align = k == 0 ? .leading : (k == steps.count - 1 ? .trailing : .center)
            let tx = k == 0 ? cx - 11 : (k == steps.count - 1 ? cx + 11 : cx)
            p.text(st.label, x: tx, baseline: lineY + 40, size: 17, weight: st.state == .now ? .heavy : .semibold,
                   color: st.state == .next ? C.textMuted : C.textPrimary, align: align, maxWidth: max(gap - 12, 140))
        }

        if !d.tagged.isEmpty {
            let label = "Tagged on X".loc + ":  "
            let lw = p.width(label, size: 17, weight: .bold)
            p.text(label, x: r.minX + 32, baseline: r.maxY - 30, size: 17, weight: .bold, color: C.textSecondary)
            p.text(d.tagged.map { "@" + $0 }.joined(separator: "  "), x: r.minX + 32 + lw, baseline: r.maxY - 30,
                   size: 19, weight: .heavy, color: C.brand, maxWidth: r.width - 64 - lw)
        }
    }

    // MARK: - Landscape 1200 × 630

    private static func drawLandscape(_ ctx: GraphicsContext, _ d: XShareCardData) {
        let W: CGFloat = 1200, H: CGFloat = 630
        let p = Painter(ctx: ctx)
        ctx.fill(Path(CGRect(x: 0, y: 0, width: W, height: H)), with: .color(C.paper))

        // Left: evidence photo or the civic-record pattern.
        let pw: CGFloat = 470
        let left = CGRect(x: 0, y: 0, width: pw, height: H)
        var lc = ctx
        lc.clip(to: Path(left))
        if let photo = d.photo {
            lc.draw(Image(uiImage: photo), in: coverRect(photo.size, in: left))
        } else {
            drawWash(lc, left)
            drawRegistryPattern(lc, left)
        }
        lc.fill(Path(left), with: .linearGradient(
            Gradient(colors: [C.scrim(0), C.scrim(0.78)]),
            startPoint: CGPoint(x: 0, y: H * 0.55), endPoint: CGPoint(x: 0, y: H)))
        p.text("#\(d.issueId)", x: 34, baseline: H - 40, size: 64, weight: .heavy, color: C.inverse, maxWidth: pw - 60)
        ctx.fill(Path(CGRect(x: pw, y: 0, width: 8, height: H)), with: .color(C.accent))

        // Right: brand, issue, escalation.
        let x = pw + 56, w = W - x - 52
        drawLogo(ctx, CGRect(x: x, y: 44, width: 42, height: 42))
        let bx = x + 54
        p.text("NammaTN", x: bx, baseline: 68, size: 26, weight: .heavy, color: C.textPrimary)
        p.text("PUBLIC ISSUE RECORD".loc, x: bx, baseline: 88, size: 15, weight: .bold, color: C.textSecondary)

        var y: CGFloat = 150
        p.text((d.categoryName ?? "Civic issue".loc).uppercased(), x: x, baseline: y, size: 18, weight: .heavy,
               color: C.brand, maxWidth: w)
        y += 50
        y = p.wrapped(d.title, x: x, baseline: y, maxWidth: w, lineHeight: 50, maxLines: 3,
                      size: 40, weight: .heavy, color: C.textPrimary) + 42
        if !d.place.isEmpty {
            p.text(d.place, x: x, baseline: y, size: 22, weight: .semibold, color: C.textSecondary, maxWidth: w)
        }

        let panel = CGRect(x: x, y: H - 168, width: w, height: 116)
        ctx.fill(Path(roundedRect: panel, cornerRadius: 18), with: .color(C.accentSoft))
        ctx.fill(Path(roundedRect: CGRect(x: x, y: panel.minY, width: 7, height: panel.height), cornerRadius: 4),
                 with: .color(C.accent))
        p.text("PUBLIC ACCOUNTABILITY ON X".loc, x: x + 26, baseline: panel.minY + 34, size: 15, weight: .heavy,
               color: C.brand, maxWidth: w - 52)
        p.text(d.headline, x: x + 26, baseline: panel.minY + 70, size: 26, weight: .heavy, color: C.textPrimary,
               maxWidth: w - 52)
        p.text(displayURL(d.url), x: x + 26, baseline: panel.minY + 100, size: 18, weight: .bold,
               color: C.textSecondary, maxWidth: w - 52)
    }

    // MARK: - Shared drawing

    /// The web's logo-mark: a brand-teal rounded square carrying the brand glyph.
    private static func drawLogo(_ ctx: GraphicsContext, _ r: CGRect) {
        ctx.fill(Path(roundedRect: r, cornerRadius: r.width * 13 / 48), with: .linearGradient(
            Gradient(colors: [C.brandBright, C.brand]),
            startPoint: CGPoint(x: r.minX + r.width / 8, y: r.minY + r.height / 12),
            endPoint: CGPoint(x: r.maxX - r.width / 8, y: r.maxY - r.height / 12)))
        ctx.draw(Image("BrandGlyph"), in: r)
    }

    private static func drawWash(_ ctx: GraphicsContext, _ r: CGRect) {
        ctx.fill(Path(r), with: .linearGradient(
            Gradient(stops: [.init(color: C.brandBright, location: 0), .init(color: C.brand, location: 0.64),
                             .init(color: C.ink, location: 1)]),
            startPoint: r.origin, endPoint: CGPoint(x: r.maxX, y: r.maxY)))
    }

    /// Restrained registry grid + accent rings for reports without a photo.
    private static func drawRegistryPattern(_ ctx: GraphicsContext, _ r: CGRect) {
        var grid = Path()
        var gx = r.minX + 32
        while gx < r.maxX { grid.move(to: CGPoint(x: gx, y: r.minY)); grid.addLine(to: CGPoint(x: gx, y: r.maxY)); gx += 56 }
        var gy = r.minY + 30
        while gy < r.maxY { grid.move(to: CGPoint(x: r.minX, y: gy)); grid.addLine(to: CGPoint(x: r.maxX, y: gy)); gy += 56 }
        var g = ctx
        g.opacity = 0.12
        g.stroke(grid, with: .color(C.inverse), lineWidth: 1)
        let cx = r.maxX - 152, cy = r.midY + 8
        var rings = ctx
        rings.opacity = 0.42
        for radius: CGFloat in [52, 88, 124] {
            rings.stroke(Path(ellipseIn: CGRect(x: cx - radius, y: cy - radius, width: radius * 2, height: radius * 2)),
                         with: .color(C.accent), lineWidth: 4)
        }
        var core = ctx
        core.opacity = 0.9
        core.fill(Path(ellipseIn: CGRect(x: cx - 17, y: cy - 17, width: 34, height: 34)), with: .color(C.accent))
    }

    /// object-fit: cover — the image rect that fills `box` with a centre crop.
    nonisolated static func coverRect(_ image: CGSize, in box: CGRect) -> CGRect {
        guard image.width > 0, image.height > 0 else { return box }
        let ir = image.width / image.height, br = box.width / box.height
        if ir > br {
            let w = box.height * ir
            return CGRect(x: box.minX - (w - box.width) / 2, y: box.minY, width: w, height: box.height)
        }
        let h = box.width / ir
        return CGRect(x: box.minX, y: box.minY - (h - box.height) / 2, width: box.width, height: h)
    }

    /// `host/path` without scheme, query or trailing slash.
    nonisolated static func displayURL(_ value: String) -> String {
        guard let u = URL(string: value), let host = u.host else {
            return value.replacingOccurrences(of: "https://", with: "").replacingOccurrences(of: "http://", with: "")
        }
        var s = host + u.path
        while s.hasSuffix("/") { s.removeLast() }
        return s
    }
}

/// Canvas text helper: baseline-positioned drawing, measuring, ellipsizing and
/// word-wrapping — a port of the web canvas `fillText`/`measureText` logic.
private struct Painter {
    enum Align { case leading, center, trailing }
    let ctx: GraphicsContext
    private static let unbounded = CGSize(width: CGFloat.greatestFiniteMagnitude, height: CGFloat.greatestFiniteMagnitude)

    private func resolve(_ s: String, size: CGFloat, weight: Font.Weight, color: Color) -> GraphicsContext.ResolvedText {
        var r = ctx.resolve(Text(verbatim: s).font(.custom(XShareCardRenderer.fontFamily, fixedSize: size).weight(weight)))
        r.shading = .color(color)
        return r
    }

    func width(_ s: String, size: CGFloat, weight: Font.Weight) -> CGFloat {
        resolve(s, size: size, weight: weight, color: .black).measure(in: Self.unbounded).width
    }

    /// Trim from the end until `s…` fits `maxW` (returns `s` untouched if it fits).
    func ellipsize(_ s: String, maxW: CGFloat, size: CGFloat, weight: Font.Weight) -> String {
        let clean = s.trimmingCharacters(in: .whitespacesAndNewlines)
        if width(clean, size: size, weight: weight) <= maxW { return clean }
        var chars = Array(clean)
        while chars.count > 1 {
            chars.removeLast()
            let candidate = String(chars).trimmingCharacters(in: .whitespaces) + "…"
            if width(candidate, size: size, weight: weight) <= maxW { return candidate }
        }
        return String(chars) + "…"
    }

    /// Draw one line with its baseline at `baseline`.
    func text(_ s: String, x: CGFloat, baseline: CGFloat, size: CGFloat, weight: Font.Weight, color: Color,
              align: Align = .leading, maxWidth: CGFloat? = nil) {
        let value = maxWidth.map { ellipsize(s, maxW: $0, size: size, weight: weight) } ?? s
        let r = resolve(value, size: size, weight: weight, color: color)
        let top = baseline - r.firstBaseline(in: Self.unbounded)
        let anchor: UnitPoint = align == .leading ? .topLeading : (align == .trailing ? .topTrailing : .top)
        ctx.draw(r, at: CGPoint(x: x, y: top), anchor: anchor)
    }

    /// Word-wrap into at most `maxLines` (last line ellipsized); returns the
    /// baseline of the last line drawn.
    @discardableResult
    func wrapped(_ s: String, x: CGFloat, baseline: CGFloat, maxWidth: CGFloat, lineHeight: CGFloat, maxLines: Int,
                 size: CGFloat, weight: Font.Weight, color: Color) -> CGFloat {
        let lines = wrapLines(s, maxW: maxWidth, maxLines: maxLines, size: size, weight: weight)
        for (i, line) in lines.enumerated() {
            text(line, x: x, baseline: baseline + CGFloat(i) * lineHeight, size: size, weight: weight, color: color)
        }
        return baseline + CGFloat(max(0, lines.count - 1)) * lineHeight
    }

    private func wrapLines(_ s: String, maxW: CGFloat, maxLines: Int, size: CGFloat, weight: Font.Weight) -> [String] {
        let words = s.split(whereSeparator: { $0.isWhitespace }).map(String.init)
        guard !words.isEmpty else { return [""] }
        var lines: [String] = []
        var line = ""
        for (i, word) in words.enumerated() {
            let test = line.isEmpty ? word : line + " " + word
            if line.isEmpty || width(test, size: size, weight: weight) <= maxW {
                line = test
                continue
            }
            if lines.count == maxLines - 1 {
                lines.append(ellipsize(([line] + words[i...]).joined(separator: " "), maxW: maxW, size: size, weight: weight))
                return lines
            }
            lines.append(ellipsize(line, maxW: maxW, size: size, weight: weight))
            line = word
        }
        if lines.count < maxLines { lines.append(ellipsize(line, maxW: maxW, size: size, weight: weight)) }
        return lines
    }
}
