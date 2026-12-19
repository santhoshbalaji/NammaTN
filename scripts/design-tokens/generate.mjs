#!/usr/bin/env node
/**
 * NammaTN design-token generator.
 * Reads design-tokens/tokens.json and writes four generated files:
 *   1. ios-native/NammaTN/Core/Theme/AppColors.swift
 *   2. android-native/app/src/main/java/app/nammatn/core/theme/Color.kt
 *   3. android-native/app/src/main/java/app/nammatn/core/theme/Theme.kt
 *   4. src/styles/_tokens-generated.css
 *
 * Run: node scripts/design-tokens/generate.mjs
 */

import { readFileSync, writeFileSync } from 'fs';
import { fileURLToPath } from 'url';
import { dirname, join } from 'path';

const __filename = fileURLToPath(import.meta.url);
const __dirname = dirname(__filename);
const ROOT = join(__dirname, '..', '..');

const tokens = JSON.parse(readFileSync(join(ROOT, 'design-tokens', 'tokens.json'), 'utf8'));
const sem = tokens.semantic;
const prim = tokens.primitives;
const darkOverrides = tokens.darkSemanticOverrides;

const GENERATED_HEADER = '// DO NOT EDIT — generated from design-tokens/tokens.json\n// Run: node scripts/design-tokens/generate.mjs\n';
const GENERATED_HEADER_CSS = '/* DO NOT EDIT — generated from design-tokens/tokens.json */\n/* Run: node scripts/design-tokens/generate.mjs */\n';
const GENERATED_HEADER_BASH = '# DO NOT EDIT — generated from design-tokens/tokens.json\n# Run: node scripts/design-tokens/generate.mjs\n';

// ─── helpers ────────────────────────────────────────────────────────────────

/** Convert "#RRGGBB" → 0xRRGGBB as a decimal number string */
function hexToNum(hex) {
  return parseInt(hex.replace('#', ''), 16);
}

/** Convert "#RRGGBB" → "0xRRGGBB" Swift/Kotlin literal */
function hexLit(hex) {
  return `0x${hex.replace('#', '').toUpperCase()}`;
}

/** Convert "#RRGGBB" → "0xFFRRGGBB" Android Color literal (full alpha) */
function hexAndroid(hex) {
  return `0xFF${hex.replace('#', '').toUpperCase()}`;
}

// ─── 1. iOS AppColors.swift ──────────────────────────────────────────────────

function generateSwift() {
  const lines = [];
  lines.push(GENERATED_HEADER);
  lines.push(`import SwiftUI`);
  lines.push(`import UIKit`);
  lines.push(``);
  lines.push(`// NammaTN design tokens — Crimson × Slate × Grey civic palette.`);
  lines.push(`// Surfaces, text and soft-tint backgrounds adapt to light/dark; the brand and`);
  lines.push(`// functional status hues stay consistent (brightened slightly in dark for`);
  lines.push(`// legibility on near-black surfaces). Mirrors the web design-tokens.css.`);
  lines.push(`enum AppColors {`);
  lines.push(`    // Brand — deep crimson (brightened in dark so brand-coloured text and`);
  lines.push(`    // the profile avatar keep enough contrast on near-black).`);
  lines.push(`    static let brand      = dyn(${hexLit(sem.brand.light)}, ${hexLit(sem.brand.dark)})`);
  lines.push(`    static let brandFill  = dyn(${hexLit(sem.brandFill.light)}, ${hexLit(sem.brandFill.dark)})`);
  lines.push(`    static let brandSoft  = dyn(${hexLit(sem.brandSoft.light)}, ${hexLit(sem.brandSoft.dark)})`);
  lines.push(``);
  lines.push(`    // Civic — slate accent (dark text on slate fills; civicStrong is the text-safe deep slate)`);
  lines.push(`    static let civic      = dyn(${hexLit(sem.civic.light)}, ${hexLit(sem.civic.dark)})`);
  lines.push(`    static let civicSoft  = dyn(${hexLit(sem.civicSoft.light)}, ${hexLit(sem.civicSoft.dark)})`);
  lines.push(`    static let civicHover = dyn(${hexLit(sem.civicHover.light)}, ${hexLit(sem.civicHover.dark)})`);
  lines.push(`    static let civicTint  = dyn(${hexLit(sem.civicTint.light)}, ${hexLit(sem.civicTint.dark)})`);
  lines.push(`    static let civicBright = dyn(${hexLit(sem.civicBright.light)}, ${hexLit(sem.civicBright.dark)})`);
  lines.push(`    static let civicStrong = dyn(${hexLit(sem.civicStrong.light)}, ${hexLit(sem.civicStrong.dark)})`);
  lines.push(``);
  lines.push(`    // Dark stone`);
  lines.push(`    static let navy    = dyn(${hexLit(sem.navy.light)}, ${hexLit(sem.navy.dark)})`);
  lines.push(`    static let navyMid = dyn(${hexLit(sem.navyMid.light)}, ${hexLit(sem.navyMid.dark)})`);
  lines.push(``);
  lines.push(`    // Ink / text`);
  lines.push(`    static let ink  = dyn(${hexLit(sem.ink.light)}, ${hexLit(sem.ink.dark)})`);
  lines.push(`    static let ink2 = dyn(${hexLit(sem.ink2.light)}, ${hexLit(sem.ink2.dark)})`);
  lines.push(`    static let ink3 = dyn(${hexLit(sem.ink3.light)}, ${hexLit(sem.ink3.dark)})`);
  lines.push(``);
  lines.push(`    // Surfaces`);
  lines.push(`    static let page     = dyn(${hexLit(sem.page.light)}, ${hexLit(sem.page.dark)})`);
  lines.push(`    static let card     = dyn(${hexLit(sem.card.light)}, ${hexLit(sem.card.dark)})`);
  lines.push(`    static let muted    = dyn(${hexLit(sem.muted.light)}, ${hexLit(sem.muted.dark)})`);
  lines.push(`    static let sand     = dyn(${hexLit(sem.sand.light)}, ${hexLit(sem.sand.dark)})`);
  lines.push(`    static let border   = dyn(${hexLit(sem.border.light)}, ${hexLit(sem.border.dark)})`);
  lines.push(``);
  lines.push(`    // Status (functional hues — text/markers)`);
  lines.push(`    static let statusReported = dyn(${hexLit(sem.statusReported.light)}, ${hexLit(sem.statusReported.dark)})`);
  lines.push(`    static let statusVerified = dyn(${hexLit(sem.statusVerified.light)}, ${hexLit(sem.statusVerified.dark)})`);
  lines.push(`    static let statusPending  = dyn(${hexLit(sem.statusPending.light)}, ${hexLit(sem.statusPending.dark)})`);
  lines.push(`    static let statusResolved = dyn(${hexLit(sem.statusResolved.light)}, ${hexLit(sem.statusResolved.dark)})`);
  lines.push(`    static let statusDisputed = dyn(${hexLit(sem.statusDisputed.light)}, ${hexLit(sem.statusDisputed.dark)})`);
  lines.push(`    static let statusCritical = dyn(${hexLit(sem.statusCritical.light)}, ${hexLit(sem.statusCritical.dark)})`);
  lines.push(``);
  lines.push(`    // Status pill backgrounds (light pastel → dark tinted)`);
  lines.push(`    static let statusReportedBg = dyn(${hexLit(sem.statusReportedBg.light)}, ${hexLit(sem.statusReportedBg.dark)})`);
  lines.push(`    static let statusVerifiedBg = dyn(${hexLit(sem.statusVerifiedBg.light)}, ${hexLit(sem.statusVerifiedBg.dark)})`);
  lines.push(`    static let statusPendingBg  = dyn(${hexLit(sem.statusPendingBg.light)}, ${hexLit(sem.statusPendingBg.dark)})`);
  lines.push(`    static let statusResolvedBg = dyn(${hexLit(sem.statusResolvedBg.light)}, ${hexLit(sem.statusResolvedBg.dark)})`);
  lines.push(`    static let statusDisputedBg = dyn(${hexLit(sem.statusDisputedBg.light)}, ${hexLit(sem.statusDisputedBg.dark)})`);
  lines.push(`    static let statusCriticalBg = dyn(${hexLit(sem.statusCriticalBg.light)}, ${hexLit(sem.statusCriticalBg.dark)})`);
  lines.push(`}`);
  lines.push(``);
  lines.push(`/// Resolves to \`light\` in light mode and \`dark\` in dark mode, switching live`);
  lines.push(`/// when the system appearance changes.`);
  lines.push(`private func dyn(_ light: UInt32, _ dark: UInt32) -> Color {`);
  lines.push(`    Color(UIColor { trait in`);
  lines.push(`        trait.userInterfaceStyle == .dark ? UIColor(rgb: dark) : UIColor(rgb: light)`);
  lines.push(`    })`);
  lines.push(`}`);
  lines.push(``);
  lines.push(`private extension UIColor {`);
  lines.push(`    convenience init(rgb: UInt32) {`);
  lines.push(`        self.init(`);
  lines.push(`            red:   CGFloat((rgb >> 16) & 0xFF) / 255,`);
  lines.push(`            green: CGFloat((rgb >> 8) & 0xFF) / 255,`);
  lines.push(`            blue:  CGFloat(rgb & 0xFF) / 255,`);
  lines.push(`            alpha: 1`);
  lines.push(`        )`);
  lines.push(`    }`);
  lines.push(`}`);
  lines.push(``);
  lines.push(`extension Color {`);
  lines.push(`    init(hex: UInt32, opacity: Double = 1) {`);
  lines.push(`        let r = Double((hex >> 16) & 0xFF) / 255`);
  lines.push(`        let g = Double((hex >>  8) & 0xFF) / 255`);
  lines.push(`        let b = Double((hex      ) & 0xFF) / 255`);
  lines.push(`        self.init(red: r, green: g, blue: b, opacity: opacity)`);
  lines.push(`    }`);
  lines.push(`}`);
  lines.push(``);
  lines.push(`// Hero gradient — crimson card at the top of the feed (branded; constant across`);
  lines.push(`// light/dark since it always carries white content).`);
  lines.push(`extension LinearGradient {`);
  lines.push(`    static let brandHero = LinearGradient(`);
  lines.push(`        colors: [Color(hex: ${hexLit(prim.brandRamp['800'])}), Color(hex: ${hexLit(prim.brandRamp['700'])})],`);
  lines.push(`        startPoint: .topLeading, endPoint: .bottomTrailing`);
  lines.push(`    )`);
  lines.push(`}`);

  return lines.join('\n') + '\n';
}

// ─── 2. Android Color.kt ─────────────────────────────────────────────────────

function generateColorKt() {
  const lines = [];
  lines.push(GENERATED_HEADER);
  lines.push(`package app.nammatn.core.theme`);
  lines.push(``);
  lines.push(`import androidx.compose.ui.graphics.Color`);
  lines.push(``);
  lines.push(`/**`);
  lines.push(` * NammaTN civic design tokens — crimson × slate × stone-grey.`);
  lines.push(` * Mirrors the web design-tokens.css and the iOS \`AppColors\`.`);
  lines.push(` * Light values for the default (light) scheme.`);
  lines.push(` */`);
  lines.push(`object Brand {`);
  lines.push(`    // Brand — deep crimson`);
  lines.push(`    val Primary     = Color(${hexAndroid(sem.brand.light)})`);
  lines.push(`    val PrimaryDeep = Color(${hexAndroid(sem.brandFill.light)})`);
  lines.push(`    val PrimarySoft = Color(${hexAndroid(sem.brandSoft.light)})`);
  lines.push(``);
  lines.push(`    // Civic — slate accent`);
  lines.push(`    val Accent        = Color(${hexAndroid(sem.civic.light)})`);
  lines.push(`    val AccentBright  = Color(${hexAndroid(sem.civicBright.light)})`);
  lines.push(`    val AccentSoft    = Color(${hexAndroid(sem.civicSoft.light)})`);
  lines.push(`    val AccentHover   = Color(${hexAndroid(sem.civicHover.light)})`);
  lines.push(`    val AccentTint    = Color(${hexAndroid(sem.civicTint.light)})`);
  lines.push(`    val AccentStrong  = Color(${hexAndroid(sem.civicStrong.light)})`);
  lines.push(``);
  lines.push(`    // Dark stone`);
  lines.push(`    val Navy    = Color(${hexAndroid(sem.navy.light)})`);
  lines.push(`    val NavyMid = Color(${hexAndroid(sem.navyMid.light)})`);
  lines.push(``);
  lines.push(`    // Ink / text`);
  lines.push(`    val Ink  = Color(${hexAndroid(sem.ink.light)})`);
  lines.push(`    val Ink2 = Color(${hexAndroid(sem.ink2.light)})`);
  lines.push(`    val Ink3 = Color(${hexAndroid(sem.ink3.light)})`);
  lines.push(``);
  lines.push(`    // Surfaces`);
  lines.push(`    val Page   = Color(${hexAndroid(sem.page.light)})`);
  lines.push(`    val Card   = Color(${hexAndroid(sem.card.light)})`);
  lines.push(`    val Muted  = Color(${hexAndroid(sem.muted.light)})`);
  lines.push(`    val Sand   = Color(${hexAndroid(sem.sand.light)})`);
  lines.push(`    val Border = Color(${hexAndroid(sem.border.light)})`);
  lines.push(`}`);
  lines.push(``);
  lines.push(`/** Dark-scheme counterparts — used by NammaTNDarkScheme in Theme.kt. */`);
  lines.push(`object BrandDark {`);
  lines.push(`    val Primary     = Color(${hexAndroid(sem.brand.dark)})`);
  lines.push(`    val PrimaryDeep = Color(${hexAndroid(sem.brandFill.dark)})`);
  lines.push(`    val PrimarySoft = Color(${hexAndroid(sem.brandSoft.dark)})`);
  lines.push(``);
  lines.push(`    val Accent        = Color(${hexAndroid(sem.civic.dark)})`);
  lines.push(`    val AccentBright  = Color(${hexAndroid(sem.civicBright.dark)})`);
  lines.push(`    val AccentSoft    = Color(${hexAndroid(sem.civicSoft.dark)})`);
  lines.push(`    val AccentHover   = Color(${hexAndroid(sem.civicHover.dark)})`);
  lines.push(`    val AccentTint    = Color(${hexAndroid(sem.civicTint.dark)})`);
  lines.push(`    val AccentStrong  = Color(${hexAndroid(sem.civicStrong.dark)})`);
  lines.push(``);
  lines.push(`    val Navy    = Color(${hexAndroid(sem.navy.dark)})`);
  lines.push(`    val NavyMid = Color(${hexAndroid(sem.navyMid.dark)})`);
  lines.push(``);
  lines.push(`    val Ink  = Color(${hexAndroid(sem.ink.dark)})`);
  lines.push(`    val Ink2 = Color(${hexAndroid(sem.ink2.dark)})`);
  lines.push(`    val Ink3 = Color(${hexAndroid(sem.ink3.dark)})`);
  lines.push(``);
  lines.push(`    val Page   = Color(${hexAndroid(sem.page.dark)})`);
  lines.push(`    val Card   = Color(${hexAndroid(sem.card.dark)})`);
  lines.push(`    val Muted  = Color(${hexAndroid(sem.muted.dark)})`);
  lines.push(`    val Sand   = Color(${hexAndroid(sem.sand.dark)})`);
  lines.push(`    val Border = Color(${hexAndroid(sem.border.dark)})`);
  lines.push(`}`);
  lines.push(``);
  lines.push(`/** Functional status hues + their soft background tints. */`);
  lines.push(`object StatusColors {`);
  lines.push(`    val Reported = Color(${hexAndroid(sem.statusReported.light)})`);
  lines.push(`    val Verified = Color(${hexAndroid(sem.statusVerified.light)})`);
  lines.push(`    val Pending  = Color(${hexAndroid(sem.statusPending.light)})`);
  lines.push(`    val Resolved = Color(${hexAndroid(sem.statusResolved.light)})`);
  lines.push(`    val Disputed = Color(${hexAndroid(sem.statusDisputed.light)})`);
  lines.push(`    val Critical = Color(${hexAndroid(sem.statusCritical.light)})`);
  lines.push(``);
  lines.push(`    val ReportedBg = Color(${hexAndroid(sem.statusReportedBg.light)})`);
  lines.push(`    val VerifiedBg = Color(${hexAndroid(sem.statusVerifiedBg.light)})`);
  lines.push(`    val PendingBg  = Color(${hexAndroid(sem.statusPendingBg.light)})`);
  lines.push(`    val ResolvedBg = Color(${hexAndroid(sem.statusResolvedBg.light)})`);
  lines.push(`    val DisputedBg = Color(${hexAndroid(sem.statusDisputedBg.light)})`);
  lines.push(`    val CriticalBg = Color(${hexAndroid(sem.statusCriticalBg.light)})`);
  lines.push(`}`);
  lines.push(``);
  lines.push(`/** Dark-scheme status hues + their soft background tints. */`);
  lines.push(`object StatusColorsDark {`);
  lines.push(`    val Reported = Color(${hexAndroid(sem.statusReported.dark)})`);
  lines.push(`    val Verified = Color(${hexAndroid(sem.statusVerified.dark)})`);
  lines.push(`    val Pending  = Color(${hexAndroid(sem.statusPending.dark)})`);
  lines.push(`    val Resolved = Color(${hexAndroid(sem.statusResolved.dark)})`);
  lines.push(`    val Disputed = Color(${hexAndroid(sem.statusDisputed.dark)})`);
  lines.push(`    val Critical = Color(${hexAndroid(sem.statusCritical.dark)})`);
  lines.push(``);
  lines.push(`    val ReportedBg = Color(${hexAndroid(sem.statusReportedBg.dark)})`);
  lines.push(`    val VerifiedBg = Color(${hexAndroid(sem.statusVerifiedBg.dark)})`);
  lines.push(`    val PendingBg  = Color(${hexAndroid(sem.statusPendingBg.dark)})`);
  lines.push(`    val ResolvedBg = Color(${hexAndroid(sem.statusResolvedBg.dark)})`);
  lines.push(`    val DisputedBg = Color(${hexAndroid(sem.statusDisputedBg.dark)})`);
  lines.push(`    val CriticalBg = Color(${hexAndroid(sem.statusCriticalBg.dark)})`);
  lines.push(`}`);

  return lines.join('\n') + '\n';
}

// ─── 3. Android Theme.kt ─────────────────────────────────────────────────────

function generateThemeKt() {
  return `${GENERATED_HEADER}package app.nammatn.core.theme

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
    onSecondaryContainer = Color(${hexAndroid(prim.civicRamp['900'])}),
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
    onPrimaryContainer = Color(${hexAndroid(sem.brandSoft.dark)}),
    secondary = BrandDark.AccentHover,
    onSecondary = Color.Black,
    secondaryContainer = BrandDark.AccentSoft,
    onSecondaryContainer = Color(${hexAndroid(prim.civicRamp['300'])}),
    tertiary = BrandDark.Navy,
    onTertiary = Color.White,
    background = BrandDark.Page,
    onBackground = BrandDark.Ink,
    surface = BrandDark.Card,
    onSurface = BrandDark.Ink,
    surfaceVariant = BrandDark.Muted,
    onSurfaceVariant = BrandDark.Ink2,
    surfaceContainerLowest = Color(${hexAndroid(sem.page.dark)}),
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
`;
}

// ─── 4. Web _tokens-generated.css ────────────────────────────────────────────

function generateCss() {
  const br = prim.brandRamp;
  const cv = prim.civicRamp;
  const st = prim.statusPrimitives;
  const do_ = darkOverrides;

  const lines = [];
  lines.push(GENERATED_HEADER_CSS);
  lines.push(`/* Primitive color ramps — imported by design-tokens.css.`);
  lines.push(` * Light values in :root; dark semantic overrides in @media block. */`);
  lines.push(``);
  lines.push(`:root {`);
  lines.push(`  /* ── 1a. BRAND family — CRIMSON ── */`);
  for (const [step, hex] of Object.entries(br)) lines.push(`  --brand-${step}:${' '.repeat(Math.max(1, 5 - step.length))}${hex};`);
  lines.push(``);
  lines.push(`  /* ── 1b. CIVIC accent family — SLATE ── */`);
  for (const [step, hex] of Object.entries(cv)) lines.push(`  --civic-${step}:${' '.repeat(Math.max(1, 5 - step.length))}${hex};`);
  lines.push(``);
  lines.push(`  /* ── 1e. Status palette ── */`);
  lines.push(`  --blue-600:          ${st.blue600};`);
  lines.push(`  --blue-100:          ${st.blue100};`);
  lines.push(`  --blue-50:           ${st.blue50};`);
  lines.push(`  --amber-600:         ${st.amber600};`);
  lines.push(`  --amber-100:         ${st.amber100};`);
  lines.push(`  --amber-50:          ${st.amber50};`);
  lines.push(`  --red-600:           ${st.red600};`);
  lines.push(`  --red-100:           ${st.red100};`);
  lines.push(`  --red-50:            ${st.red50};`);
  lines.push(`  --orange-600:        ${st.orange600};`);
  lines.push(`  --orange-50:         ${st.orange50};`);
  lines.push(`  --status-green-700:  ${st.green700};`);
  lines.push(`  --status-green-100:  ${st.green100};`);
  lines.push(`  --status-green-50:   ${st.green50};`);
  lines.push(`  --teal-700:          ${st.teal700};`);
  lines.push(`  --teal-600:          ${st.teal600};`);
  lines.push(`  --teal-100:          ${st.teal100};`);
  lines.push(`  --teal-50:           ${st.teal50};`);
  lines.push(`}`);
  lines.push(``);
  // ── Scales (radius / type / shadow / space) — the /issues look, web-only ──
  const sc = tokens.scale;
  if (sc) {
    lines.push(`/* ── Scales — the /issues look (radius · type · shadow · space) ──────── */`);
    lines.push(`/* Theme-independent. Utilities: rounded-ds-*, text-ds-*, shadow-ds-*,    */`);
    lines.push(`/* p-ds-* / gap-ds-* (src/styles.css); spartan --radius → --ds-radius-sm.  */`);
    lines.push(`:root {`);
    for (const [k, v] of Object.entries(sc.radius)) lines.push(`  --ds-radius-${k}: ${v};`);
    lines.push(``);
    for (const [k, v] of Object.entries(sc.type)) {
      lines.push(`  --ds-text-${k}: ${v.size};`);
      lines.push(`  --ds-text-${k}-weight: ${v.weight};`);
      lines.push(`  --ds-text-${k}-leading: ${v.leading};`);
    }
    lines.push(``);
    for (const [k, v] of Object.entries(sc.shadow)) lines.push(`  --ds-shadow-${k}: ${v};`);
    lines.push(``);
    for (const [k, v] of Object.entries(sc.space)) lines.push(`  --ds-space-${k}: ${v};`);
    lines.push(`}`);
    lines.push(``);
  }
  // ── Heritage era palette (data colours, theme-independent) — web-only ──
  const hx = tokens.heritage;
  if (hx) {
    lines.push(`/* ── Heritage data palette — one hue per historical era + UNESCO navy ── */`);
    lines.push(`/* Map markers, the era band and era accents (pages/heritage).            */`);
    lines.push(`:root {`);
    for (const [k, v] of Object.entries(hx.era)) lines.push(`  --heritage-era-${k}:${' '.repeat(Math.max(1, 9 - k.length))}${v};`);
    lines.push(`  --heritage-unesco:       ${hx.unesco};`);
    lines.push(`}`);
    lines.push(``);
  }
  lines.push(`/* ── Dark mode semantic overrides ───────────────────────────────────── */`);
  lines.push(`/* Surface, text, and border tokens flip to dark equivalents drawn from  */`);
  lines.push(`/* the iOS AppColors dark values (the canonical dark-mode source).        */`);
  lines.push(`@media (prefers-color-scheme: dark) {`);
  lines.push(`  :root {`);
  // Filter out the _comment key
  for (const [prop, value] of Object.entries(do_)) {
    if (prop.startsWith('_')) continue;
    lines.push(`    ${prop}: ${value};`);
  }
  lines.push(`  }`);
  lines.push(`}`);

  return lines.join('\n') + '\n';
}

// ─── write files ─────────────────────────────────────────────────────────────

const files = [
  {
    path: join(ROOT, 'ios-native', 'NammaTN', 'Core', 'Theme', 'AppColors.swift'),
    content: generateSwift(),
    label: 'iOS AppColors.swift',
  },
  {
    path: join(ROOT, 'android-native', 'app', 'src', 'main', 'java', 'app', 'nammatn', 'core', 'theme', 'Color.kt'),
    content: generateColorKt(),
    label: 'Android Color.kt',
  },
  {
    path: join(ROOT, 'android-native', 'app', 'src', 'main', 'java', 'app', 'nammatn', 'core', 'theme', 'Theme.kt'),
    content: generateThemeKt(),
    label: 'Android Theme.kt',
  },
  {
    path: join(ROOT, 'src', 'styles', '_tokens-generated.css'),
    content: generateCss(),
    label: 'Web _tokens-generated.css',
  },
];

for (const { path, content, label } of files) {
  writeFileSync(path, content, 'utf8');
  console.log(`✓ Generated ${label}`);
  console.log(`  → ${path}`);
}

console.log(`\nAll ${files.length} files generated successfully.`);
