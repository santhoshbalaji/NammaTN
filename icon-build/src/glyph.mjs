// Single source of truth for the NammaTN unified app icon.
//
// Identity: the white Tamil Nadu map silhouette + a steel-blue location pin on
// a crimson gradient — the "evolved heritage" mark.
//
// Colours are the project design tokens (design-tokens/tokens.json):
//   --brand-700    #A00000  crimson          (gradient start / Icon Composer fill)
//   --brand-800    #7A0000  deep crimson     (gradient end)
//   --brand-900    #520A0A  ink crimson      (pin outline + centre dot)
//   icon slate     #9DB4CE  steel-blue slate (location pin — icon-only)
//
// The crimson tile is exactly the original icon's. The pin replaced the old gold
// one (crimson + gold is a party pairing): a steel-blue slate, deeper than the UI
// accent so it stays the focal point on the white map, with the ink-crimson
// outline keeping it crisp at home-screen size. Tuned against Apple ictool
// renders (Default / Dark / Clear / Tinted, 60pt @3x).

import { TN_MAP_PATH, TN_MAP_TRANSFORM, PIN_PATH, PIN_TRANSFORM, DOT } from './glyph-paths.mjs';

export const COLORS = {
  brand: '#A00000',
  brandDeep: '#7A0000',
  ink: '#520A0A',
  pin: '#9DB4CE',
  white: '#FFFFFF',
};

export const CANVAS = 1024;        // master canvas
const S = CANVAS / 48;             // original art was authored in 48-space
const CORNER = 0.1758 * CANVAS;    // ~180px — Apple "squircle"-ish corner for baked-rounded outputs

// ---- glyph -----------------------------------------------------------------
// Build the map + pin + dot group in 1024-space.
//   mono:  single-colour silhouette (for Android monochrome / themed icons)
//   scale: uniform scale about the canvas centre (Android adaptive safe-zone)
function glyph({ mono = false, scale = 1 } = {}) {
  const mapT = `translate(${(TN_MAP_TRANSFORM.tx * S).toFixed(3)} ${(TN_MAP_TRANSFORM.ty * S).toFixed(3)}) scale(${(TN_MAP_TRANSFORM.scale * S).toFixed(5)})`;
  const pinT = `translate(${(PIN_TRANSFORM.tx * S).toFixed(3)} ${(PIN_TRANSFORM.ty * S).toFixed(3)}) scale(${(PIN_TRANSFORM.scale * S).toFixed(5)})`;
  const dot = { cx: DOT.cx * S, cy: DOT.cy * S, r: DOT.r * S };

  const mapFill = COLORS.white;
  // The map uses a same-colour stroke to fatten its thin coastline features
  // (this is how the original mark stayed legible when shrunk).
  const map = `<g transform="${mapT}"><path d="${TN_MAP_PATH}" fill="${mapFill}" stroke="${mapFill}" stroke-width="${TN_MAP_TRANSFORM.strokeWidth}" stroke-linejoin="round"/></g>`;

  let pin;
  if (mono) {
    // Silhouette only — system tints it. Keep the map shape; the pin reads as
    // part of the same white fill, the dot is dropped (single channel).
    pin = `<g transform="${pinT}"><path d="${PIN_PATH}" fill="${COLORS.white}"/></g>`;
  } else {
    // Steel-blue pin with a thin ink-crimson outline so it separates cleanly
    // from the white map, plus an ink-crimson centre dot.
    pin =
      `<g transform="${pinT}"><path d="${PIN_PATH}" fill="${COLORS.pin}" stroke="${COLORS.ink}" stroke-width="0.5" stroke-linejoin="round"/></g>` +
      `<circle cx="${dot.cx.toFixed(2)}" cy="${dot.cy.toFixed(2)}" r="${dot.r.toFixed(2)}" fill="${COLORS.ink}"/>`;
  }

  const inner = mono ? map : map + pin; // mono: pin is inside the map silhouette anyway
  if (scale === 1) return inner;
  const c = CANVAS / 2;
  return `<g transform="translate(${c} ${c}) scale(${scale}) translate(${-c} ${-c})">${inner}</g>`;
}

// ---- backgrounds -----------------------------------------------------------
const GRADIENT = `<defs><linearGradient id="bg" x1="0" y1="0" x2="${CANVAS}" y2="${CANVAS}" gradientUnits="userSpaceOnUse"><stop stop-color="${COLORS.brand}"/><stop offset="1" stop-color="${COLORS.brandDeep}"/></linearGradient></defs>`;

function open(extra = '') {
  return `<svg width="${CANVAS}" height="${CANVAS}" viewBox="0 0 ${CANVAS} ${CANVAS}" fill="none" xmlns="http://www.w3.org/2000/svg"${extra}>`;
}

// ---- public SVG builders ---------------------------------------------------

// Full-bleed icon (square). iOS, Android adaptive preview, PWA maskable, etc.
export function master() {
  return `${open(' role="img" aria-label="NammaTN — Tamil Nadu">')}${GRADIENT}<rect width="${CANVAS}" height="${CANVAS}" fill="url(#bg)"/>${glyph()}</svg>`;
}

// Rounded-square icon (corners baked in). Web favicon, legacy Android mipmap,
// in-app brand badge — anywhere the platform will NOT mask the corners itself.
export function masterRounded(corner = CORNER) {
  return `${open(' role="img" aria-label="NammaTN — Tamil Nadu">')}${GRADIENT}<rect width="${CANVAS}" height="${CANVAS}" rx="${corner.toFixed(1)}" fill="url(#bg)"/>${glyph()}</svg>`;
}

// Transparent foreground glyph at iOS proportions (Icon Composer layer).
export function foregroundIOS() {
  return `${open('>')}${glyph()}</svg>`;
}

// Transparent foreground glyph scaled into the Android adaptive safe zone.
export function foregroundAndroid() {
  return `${open('>')}${glyph({ scale: 0.84 })}</svg>`;
}

// Crimson gradient background layer (Android adaptive / Icon Composer bg).
export function background() {
  return `${open('>')}${GRADIENT}<rect width="${CANVAS}" height="${CANVAS}" fill="url(#bg)"/></svg>`;
}

// Full-bleed icon with the glyph pulled into the maskable safe zone (PWA
// "purpose":"maskable" — the OS may crop ~20% on each edge to a circle/squircle).
export function maskable() {
  return `${open('>')}${GRADIENT}<rect width="${CANVAS}" height="${CANVAS}" fill="url(#bg)"/>${glyph({ scale: 0.84 })}</svg>`;
}

// White monochrome silhouette on transparent (Android 13+ themed icon).
export function monochrome() {
  return `${open('>')}${glyph({ mono: true, scale: 0.84 })}</svg>`;
}

// 48-space rounded badge for the in-app logo-mark.svg (keeps the original
// viewBox/size so existing CSS that sizes it at 48px keeps working).
export function logoMark48() {
  const s48 = (n) => (n / S).toFixed(2);
  // Reuse the 1024 glyph but emit at a 48 viewBox by scaling the whole thing down.
  return `<svg width="48" height="48" viewBox="0 0 48 48" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="NammaTN — Tamil Nadu">` +
    `<defs><linearGradient id="bg" x1="6" y1="4" x2="42" y2="44" gradientUnits="userSpaceOnUse"><stop stop-color="${COLORS.brand}"/><stop offset="1" stop-color="${COLORS.brandDeep}"/></linearGradient></defs>` +
    `<rect width="48" height="48" rx="13" fill="url(#bg)"/>` +
    `<g transform="scale(${s48(1)})">${glyph()}</g>` +
    `</svg>`;
}
