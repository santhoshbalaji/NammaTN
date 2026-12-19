# NammaTN unified app icon

One source of truth for the NammaTN app icon across **iOS, Android, web, macOS,
and Apple Icon Composer**. Every asset is rendered from a single SVG glyph so
the icon is identical on every platform and trivial to re-tune.

## The mark

The white **Tamil Nadu map silhouette** + a **steel-blue location pin** on a crimson
gradient — the project's heritage mark, refined and unified. Colours are the
design tokens from [`design-tokens/tokens.json`](../design-tokens/tokens.json):

| Token | Hex | Use |
|-------|-----|-----|
| `--brand-700` | `#A00000` | crimson gradient start · Icon Composer fill |
| `--brand-800` | `#7A0000` | gradient end |
| `--brand-900` | `#520A0A` | pin outline · pin dot |
| icon slate | `#9DB4CE` | steel-blue location pin (icon-only) |

The crimson tile is unchanged from the original icon; only the pin moved from
gold to slate (crimson + gold is a party pairing). The pin is a deeper,
bluer slate than the UI accent so it stays the focal point on the white map.
Tuned against Apple `ictool` renders (Default / Dark / Clear / Tinted, 60pt @3x).
Keep the single foreground layer — splitting the pin into its own group changes
the Dark appearance.

## Regenerating

Needs Node.js 20.9 or later (sharp 0.35 dropped Node 18).

```sh
cd icon-build
npm install      # installs sharp (SVG → PNG rasteriser)
npm run build    # renders every platform asset, in place
```

The build is **idempotent** — re-run it any time you tweak the glyph in
[`src/glyph.mjs`](src/glyph.mjs). It writes directly into each platform's real
asset paths (see the file list printed at the end of a run).

### Source files (`src/`)

| File | Purpose |
|------|---------|
| `glyph-paths.mjs` | auto-extracted authentic TN-map + pin geometry (don't hand-edit) |
| `glyph.mjs` | the single source of truth — builds every SVG variant |
| `master.svg` | full-bleed icon (iOS / PWA / store) |
| `master-rounded.svg` | corners baked in (web favicon / legacy Android) |
| `foreground-ios.svg` | transparent glyph, iOS proportions (Icon Composer layer) |
| `foreground-android.svg` | transparent glyph, Android adaptive safe zone |
| `background.svg` | crimson gradient background layer |
| `monochrome.svg` | white silhouette (Android 13+ themed icons) |

## What gets generated

- **iOS native** (`ios-native/`) — `AppIcon.appiconset/AppIcon-1024.png` **and**
  the layered **`AppIcon.icon`** (Icon Composer).
- **Native Android** (`icon-build/dist/android/`) — a portable `res/` tree
  (vector adaptive `ic_launcher_foreground/background/monochrome.xml`, the
  `mipmap-anydpi-v26` adaptive XML, legacy `mipmap-*/ic_launcher(.|_round)png`,
  and `drawable-*/ic_stat_nammatn.png` notification silhouette) plus a
  `README.md` with copy-in + manifest steps. Copy into your Android project's
  `app/src/main/res/`.
- **Web** (`public/`, `src/assets/logo/`) — `favicon.svg/.ico/-16/-32`,
  `apple-touch-icon.png`, PWA `icon-192/512.png` (`purpose:any`) **and**
  `icon-maskable-192/512.png` (`purpose:maskable`), plus the in-app `logo-mark.svg`.
- **iOS in-app** — `Assets.xcassets/BrandGlyph.imageset` (vector mark used on the
  splash / login / feed-header inside the SwiftUI app).
- **Stores / generic** (`icon-build/dist/`) — `NammaTN.icns`, `icon-1024.png`
  (App Store / Electron) and `play-store-icon-512.png` (Google Play listing).

## Platform guideline compliance

- **Android adaptive icons** — vector (`VectorDrawable`) foreground/background/
  monochrome on a 108dp canvas; the mark sits inside the 66dp safe zone so it is
  never clipped under any mask (circle/squircle/teardrop); opaque gradient
  background; `<monochrome>` layer for Android 13+ themed icons; legacy raster
  mipmaps cover API < 26.
- **Web maskable** — a *dedicated* `purpose:maskable` icon (mark inside the 80%
  safe circle) is kept separate from the full-bleed `purpose:any` icon, per the
  Web App Manifest spec — neither context crops or letterboxes the mark.
- **Notifications** — Android draws notification icons by alpha only, so a white
  silhouette (`ic_stat_nammatn`) is shipped. Reference it from your notification
  channel / FCM as `@drawable/ic_stat_nammatn` (otherwise Android shows a blank
  white square for a full-colour icon).

## Apple Icon Composer (`.icon`)

`NammaTN.icon/` is a hand-authored Icon Composer document
(`icon.json` + `Assets/Foreground.svg`). It is validated against Xcode 26's
`actool` and renders with the full **Liquid Glass** treatment. Open it with:

```sh
open "/Applications/Xcode.app/Contents/Applications/Icon Composer.app" NammaTN.icon
```

A copy is placed at `ios-native/NammaTN/Resources/AppIcon.icon`.

### Wiring it into the iOS-native app (Xcode 26+)

The native target already sets `ASSETCATALOG_COMPILER_APPICON_NAME = AppIcon`.
`AppIcon.icon` and the legacy `AppIcon.appiconset` **coexist** — Xcode 26 prefers
the `.icon`, while older Xcode / iOS 16.4 and earlier fall back to the
asset-catalog PNG automatically. After regenerating the Xcode project
(`xcodegen generate`, which globs `Resources/`), the `.icon` is picked up with no
further changes. To bump the toolchain, set `xcodeVersion: "26.0"` in
[`project.yml`](../ios-native/project.yml).
