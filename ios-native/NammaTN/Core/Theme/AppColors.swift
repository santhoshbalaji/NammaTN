// DO NOT EDIT — generated from design-tokens/tokens.json
// Run: node scripts/design-tokens/generate.mjs

import SwiftUI
import UIKit

// NammaTN design tokens — Crimson × Slate × Grey civic palette.
// Surfaces, text and soft-tint backgrounds adapt to light/dark; the brand and
// functional status hues stay consistent (brightened slightly in dark for
// legibility on near-black surfaces). Mirrors the web design-tokens.css.
enum AppColors {
    // Brand — deep crimson (brightened in dark so brand-coloured text and
    // the profile avatar keep enough contrast on near-black).
    static let brand      = dyn(0xA00000, 0xEB5A5A)
    static let brandFill  = dyn(0x7A0000, 0x7A0000)
    static let brandSoft  = dyn(0xFDEEEE, 0x2C1717)

    // Civic — slate accent (dark text on slate fills; civicStrong is the text-safe deep slate)
    static let civic      = dyn(0xBCC8D8, 0x94A3B8)
    static let civicSoft  = dyn(0xF3F6FA, 0x1A1F27)
    static let civicHover = dyn(0xA7B5C8, 0x7D8DA3)
    static let civicTint  = dyn(0xDCE3EC, 0x64748B)
    static let civicBright = dyn(0xA7B5C8, 0xBCC8D8)
    static let civicStrong = dyn(0x475569, 0xBCC8D8)

    // Dark stone
    static let navy    = dyn(0x25282D, 0x44454A)
    static let navyMid = dyn(0x383A40, 0x53545A)

    // Ink / text
    static let ink  = dyn(0x25282D, 0xF2F2F4)
    static let ink2 = dyn(0x696D75, 0xA8AAAF)
    static let ink3 = dyn(0xA6A9B0, 0x747579)

    // Surfaces
    static let page     = dyn(0xFCFCFE, 0x0C0C0E)
    static let card     = dyn(0xFFFFFF, 0x1B1B1E)
    static let muted    = dyn(0xF8F9FC, 0x232327)
    static let sand     = dyn(0xE7E9EF, 0x303035)
    static let border   = dyn(0xE4E7EC, 0x36363B)

    // Status (functional hues — text/markers)
    static let statusReported = dyn(0x3B82F6, 0x5B9CF8)
    static let statusVerified = dyn(0x0D9488, 0x2DD4BF)
    static let statusPending  = dyn(0xD97706, 0xF59E0B)
    static let statusResolved = dyn(0x16A34A, 0x3DD17A)
    static let statusDisputed = dyn(0xEA580C, 0xFB8B4C)
    static let statusCritical = dyn(0xDC2626, 0xF26464)

    // Status pill backgrounds (light pastel → dark tinted)
    static let statusReportedBg = dyn(0xEFF6FF, 0x16243A)
    static let statusVerifiedBg = dyn(0xF0FDFA, 0x0E2A27)
    static let statusPendingBg  = dyn(0xFFFBEB, 0x2A2410)
    static let statusResolvedBg = dyn(0xF0FDF4, 0x12291C)
    static let statusDisputedBg = dyn(0xFFF7ED, 0x2E2014)
    static let statusCriticalBg = dyn(0xFEF2F2, 0x2E1717)
}

/// Resolves to `light` in light mode and `dark` in dark mode, switching live
/// when the system appearance changes.
private func dyn(_ light: UInt32, _ dark: UInt32) -> Color {
    Color(UIColor { trait in
        trait.userInterfaceStyle == .dark ? UIColor(rgb: dark) : UIColor(rgb: light)
    })
}

private extension UIColor {
    convenience init(rgb: UInt32) {
        self.init(
            red:   CGFloat((rgb >> 16) & 0xFF) / 255,
            green: CGFloat((rgb >> 8) & 0xFF) / 255,
            blue:  CGFloat(rgb & 0xFF) / 255,
            alpha: 1
        )
    }
}

extension Color {
    init(hex: UInt32, opacity: Double = 1) {
        let r = Double((hex >> 16) & 0xFF) / 255
        let g = Double((hex >>  8) & 0xFF) / 255
        let b = Double((hex      ) & 0xFF) / 255
        self.init(red: r, green: g, blue: b, opacity: opacity)
    }
}

// Hero gradient — crimson card at the top of the feed (branded; constant across
// light/dark since it always carries white content).
extension LinearGradient {
    static let brandHero = LinearGradient(
        colors: [Color(hex: 0x7A0000), Color(hex: 0xA00000)],
        startPoint: .topLeading, endPoint: .bottomTrailing
    )
}
