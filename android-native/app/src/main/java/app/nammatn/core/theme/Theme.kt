// DO NOT EDIT — generated from design-tokens/tokens.json
// Run: node scripts/design-tokens/generate.mjs
package app.nammatn.core.theme

import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.graphics.Color

// A fixed, brand-locked Material 3 scheme. We deliberately do NOT use wallpaper
// dynamic color for the core surfaces — the brand crimson/slate identity must stay
// consistent across devices for a civic/government-facing product. Material You
// motion, shapes, haptics and components are still used throughout.
private val NammaTNLightScheme = lightColorScheme(
    primary = Brand.Primary,
    onPrimary = Color.White,
    primaryContainer = Brand.PrimarySoft,
    onPrimaryContainer = Brand.PrimaryDeep,
    secondary = Brand.AccentStrong,
    onSecondary = Color.White,
    secondaryContainer = Brand.AccentSoft,
    onSecondaryContainer = Color(0xFF334155),
    tertiary = Brand.Navy,
    onTertiary = Color.White,
    background = Brand.Page,
    onBackground = Brand.Ink,
    surface = Brand.Card,
    onSurface = Brand.Ink,
    surfaceVariant = Brand.Muted,
    onSurfaceVariant = Brand.Ink2,
    surfaceContainerLowest = Color.White,
    surfaceContainerLow = Brand.Page,
    surfaceContainer = Brand.Muted,
    surfaceContainerHigh = Color(0xFFF1F2F6),
    surfaceContainerHighest = Brand.Sand,
    outline = Brand.Border,
    outlineVariant = Brand.Sand,
    error = StatusColors.Critical,
    onError = Color.White,
    errorContainer = StatusColors.CriticalBg,
    onErrorContainer = Color(0xFF7F1D1D),
)

private val NammaTNDarkScheme = darkColorScheme(
    primary = BrandDark.Primary,
    onPrimary = Color.White,
    primaryContainer = BrandDark.PrimarySoft,
    onPrimaryContainer = Color(0xFF2C1717),
    secondary = BrandDark.AccentHover,
    onSecondary = Color.Black,
    secondaryContainer = BrandDark.AccentSoft,
    onSecondaryContainer = Color(0xFFCBD5E1),
    tertiary = BrandDark.Navy,
    onTertiary = Color.White,
    background = BrandDark.Page,
    onBackground = BrandDark.Ink,
    surface = BrandDark.Card,
    onSurface = BrandDark.Ink,
    surfaceVariant = BrandDark.Muted,
    onSurfaceVariant = BrandDark.Ink2,
    surfaceContainerLowest = Color(0xFF0C0C0E),
    surfaceContainerLow = BrandDark.Page,
    surfaceContainer = BrandDark.Muted,
    surfaceContainerHigh = BrandDark.Sand,
    surfaceContainerHighest = BrandDark.Sand,
    outline = BrandDark.Border,
    outlineVariant = BrandDark.Sand,
    error = StatusColorsDark.Critical,
    onError = Color.Black,
    errorContainer = StatusColorsDark.CriticalBg,
    onErrorContainer = StatusColorsDark.Critical,
)

@Composable
fun NammaTNTheme(content: @Composable () -> Unit) {
    val colorScheme = if (isSystemInDarkTheme()) NammaTNDarkScheme else NammaTNLightScheme
    MaterialTheme(
        colorScheme = colorScheme,
        typography = AppTypography,
        shapes = AppShapes,
        content = content,
    )
}
