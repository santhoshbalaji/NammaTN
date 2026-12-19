// DO NOT EDIT — generated from design-tokens/tokens.json
// Run: node scripts/design-tokens/generate.mjs

package app.nammatn.core.theme

import androidx.compose.ui.graphics.Color

/**
 * NammaTN civic design tokens — crimson × slate × stone-grey.
 * Mirrors the web design-tokens.css and the iOS `AppColors`.
 * Light values for the default (light) scheme.
 */
object Brand {
    // Brand — deep crimson
    val Primary     = Color(0xFFA00000)
    val PrimaryDeep = Color(0xFF7A0000)
    val PrimarySoft = Color(0xFFFDEEEE)

    // Civic — slate accent
    val Accent        = Color(0xFFBCC8D8)
    val AccentBright  = Color(0xFFA7B5C8)
    val AccentSoft    = Color(0xFFF3F6FA)
    val AccentHover   = Color(0xFFA7B5C8)
    val AccentTint    = Color(0xFFDCE3EC)
    val AccentStrong  = Color(0xFF475569)

    // Dark stone
    val Navy    = Color(0xFF25282D)
    val NavyMid = Color(0xFF383A40)

    // Ink / text
    val Ink  = Color(0xFF25282D)
    val Ink2 = Color(0xFF696D75)
    val Ink3 = Color(0xFFA6A9B0)

    // Surfaces
    val Page   = Color(0xFFFCFCFE)
    val Card   = Color(0xFFFFFFFF)
    val Muted  = Color(0xFFF8F9FC)
    val Sand   = Color(0xFFE7E9EF)
    val Border = Color(0xFFE4E7EC)
}

/** Dark-scheme counterparts — used by NammaTNDarkScheme in Theme.kt. */
object BrandDark {
    val Primary     = Color(0xFFEB5A5A)
    val PrimaryDeep = Color(0xFF7A0000)
    val PrimarySoft = Color(0xFF2C1717)

    val Accent        = Color(0xFF94A3B8)
    val AccentBright  = Color(0xFFBCC8D8)
    val AccentSoft    = Color(0xFF1A1F27)
    val AccentHover   = Color(0xFF7D8DA3)
    val AccentTint    = Color(0xFF64748B)
    val AccentStrong  = Color(0xFFBCC8D8)

    val Navy    = Color(0xFF44454A)
    val NavyMid = Color(0xFF53545A)

    val Ink  = Color(0xFFF2F2F4)
    val Ink2 = Color(0xFFA8AAAF)
    val Ink3 = Color(0xFF747579)

    val Page   = Color(0xFF0C0C0E)
    val Card   = Color(0xFF1B1B1E)
    val Muted  = Color(0xFF232327)
    val Sand   = Color(0xFF303035)
    val Border = Color(0xFF36363B)
}

/** Functional status hues + their soft background tints. */
object StatusColors {
    val Reported = Color(0xFF3B82F6)
    val Verified = Color(0xFF0D9488)
    val Pending  = Color(0xFFD97706)
    val Resolved = Color(0xFF16A34A)
    val Disputed = Color(0xFFEA580C)
    val Critical = Color(0xFFDC2626)

    val ReportedBg = Color(0xFFEFF6FF)
    val VerifiedBg = Color(0xFFF0FDFA)
    val PendingBg  = Color(0xFFFFFBEB)
    val ResolvedBg = Color(0xFFF0FDF4)
    val DisputedBg = Color(0xFFFFF7ED)
    val CriticalBg = Color(0xFFFEF2F2)
}

/** Dark-scheme status hues + their soft background tints. */
object StatusColorsDark {
    val Reported = Color(0xFF5B9CF8)
    val Verified = Color(0xFF2DD4BF)
    val Pending  = Color(0xFFF59E0B)
    val Resolved = Color(0xFF3DD17A)
    val Disputed = Color(0xFFFB8B4C)
    val Critical = Color(0xFFF26464)

    val ReportedBg = Color(0xFF16243A)
    val VerifiedBg = Color(0xFF0E2A27)
    val PendingBg  = Color(0xFF2A2410)
    val ResolvedBg = Color(0xFF12291C)
    val DisputedBg = Color(0xFF2E2014)
    val CriticalBg = Color(0xFF2E1717)
}
