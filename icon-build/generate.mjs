// NammaTN unified icon generator.
//
//   cd icon-build && npm install && npm run build
//
// Renders the single-source SVG glyph (src/glyph.mjs) into:
//   • iOS native  — Xcode AppIcon + in-app BrandGlyph (written in place)
//   • web         — favicons + apple-touch + PWA any/maskable (written in place)
//   • native Android — a portable res/ tree under dist/android/ (vector adaptive
//                      icons, per Material guidelines) to copy into your project
//   • stores/generic — .icns, icon-1024, play-store-icon-512
// Idempotent — safe to re-run. (The legacy Flutter app is being retired,
// so it is no longer a target.)

import sharp from 'sharp';
import { mkdirSync, writeFileSync, rmSync, existsSync } from 'fs';
import { dirname, join } from 'path';
import { fileURLToPath } from 'url';
import { execFileSync } from 'child_process';
import svg2vectordrawable from 'svg2vectordrawable';
import {
  master, masterRounded, foregroundIOS, foregroundAndroid,
  background, monochrome, maskable, logoMark48, COLORS,
} from './src/glyph.mjs';

const HERE = dirname(fileURLToPath(import.meta.url));
const REPO = join(HERE, '..');                       // worktree root
const R = (...p) => join(REPO, ...p);
const ensure = (f) => { mkdirSync(dirname(f), { recursive: true }); return f; };

const buf = (svg) => Buffer.from(svg);
async function png(svg, size, out) {
  await sharp(buf(svg), { density: 512 }).resize(size, size, { fit: 'fill' }).png({ compressionLevel: 9 }).toFile(ensure(out));
  return out;
}
const wrote = [];
const track = (p) => { wrote.push(p.replace(REPO + '/', '')); return p; };

// Pre-build the SVG strings once.
const SVG = {
  master: master(),
  rounded: masterRounded(),
  circle: masterRounded(512),
  fgIOS: foregroundIOS(),
  fgAndroid: foregroundAndroid(),
  background: background(),
  monochrome: monochrome(),
  maskable: maskable(),
};

// 0) Reference SVG sources (committed so the design is editable/inspectable).
function writeSources() {
  const dir = join(HERE, 'src');
  const files = {
    'master.svg': SVG.master,
    'master-rounded.svg': SVG.rounded,
    'foreground-ios.svg': SVG.fgIOS,
    'foreground-android.svg': SVG.fgAndroid,
    'background.svg': SVG.background,
    'monochrome.svg': SVG.monochrome,
  };
  for (const [name, svg] of Object.entries(files)) writeFileSync(track(join(dir, name)), svg);
}

// 1) iOS native (Xcode asset catalog) — single 1024 marketing icon.
async function iosNative() {
  await png(SVG.master, 1024, track(R('ios-native/NammaTN/Resources/Assets.xcassets/AppIcon.appiconset/AppIcon-1024.png')));
}

// 1b) iOS native in-app brand mark — the white-map + slate-pin glyph as a
// vector asset, used inside the SwiftUI app (splash, login hero, feed header)
// on the crimson gradient. Single-source, so it tracks the launcher icon.
function iosInAppBrand() {
  const dir = R('ios-native/NammaTN/Resources/Assets.xcassets/BrandGlyph.imageset');
  writeFileSync(track(ensure(join(dir, 'BrandGlyph.svg'))), SVG.fgIOS);
  const contents = {
    images: [{ filename: 'BrandGlyph.svg', idiom: 'universal' }],
    info: { author: 'xcode', version: 1 },
    properties: { 'preserves-vector-representation': true, 'template-rendering-intent': 'original' },
  };
  writeFileSync(track(join(dir, 'Contents.json')), JSON.stringify(contents, null, 2) + '\n');
}

// Convert an SVG string to an Android VectorDrawable sized for an adaptive
// layer (108×108dp viewport — Material adaptive-icon spec).
async function vectorDrawable(svg) {
  let xml = await svg2vectordrawable(svg, { floatPrecision: 2, xmlTag: true });
  // Adaptive icon layers must be 108dp; keep the original 1024 viewport.
  return xml.replace(/android:width="\d+dp"/, 'android:width="108dp"')
            .replace(/android:height="\d+dp"/, 'android:height="108dp"');
}

// 3) Native Android — a portable res/ tree (vector adaptive icons + legacy
// mipmaps + themed monochrome + notification silhouette) under dist/android/,
// ready to copy into a native project's app/src/main/res/.
async function androidNative() {
  const res = join(HERE, 'dist', 'android', 'res');
  rmSync(join(HERE, 'dist', 'android'), { recursive: true, force: true });

  // Adaptive layers as VectorDrawables (crisp at any density; Material default).
  writeFileSync(track(ensure(join(res, 'drawable/ic_launcher_foreground.xml'))), await vectorDrawable(SVG.fgAndroid));
  writeFileSync(track(ensure(join(res, 'drawable/ic_launcher_monochrome.xml'))), await vectorDrawable(SVG.monochrome));
  // Background: crimson gradient as a vector drawable (opaque, full-bleed).
  const bg = `<?xml version="1.0" encoding="utf-8"?>
<vector xmlns:android="http://schemas.android.com/apk/res/android"
    xmlns:aapt="http://schemas.android.com/aapt"
    android:width="108dp" android:height="108dp"
    android:viewportWidth="108" android:viewportHeight="108">
    <path android:pathData="M0,0h108v108h-108z">
        <aapt:attr name="android:fillColor">
            <gradient android:type="linear"
                android:startX="0" android:startY="0"
                android:endX="108" android:endY="108">
                <item android:offset="0" android:color="${COLORS.brand}" />
                <item android:offset="1" android:color="${COLORS.brandDeep}" />
            </gradient>
        </aapt:attr>
    </path>
</vector>
`;
  writeFileSync(track(ensure(join(res, 'drawable/ic_launcher_background.xml'))), bg);

  // Adaptive icon definitions (API 26+), including the themed monochrome layer.
  const adaptive = `<?xml version="1.0" encoding="utf-8"?>
<adaptive-icon xmlns:android="http://schemas.android.com/apk/res/android">
    <background android:drawable="@drawable/ic_launcher_background" />
    <foreground android:drawable="@drawable/ic_launcher_foreground" />
    <monochrome android:drawable="@drawable/ic_launcher_monochrome" />
</adaptive-icon>
`;
  writeFileSync(track(ensure(join(res, 'mipmap-anydpi-v26/ic_launcher.xml'))), adaptive);
  writeFileSync(track(ensure(join(res, 'mipmap-anydpi-v26/ic_launcher_round.xml'))), adaptive);

  // Legacy raster launcher icons for API < 26 (square + round).
  const legacy = { mdpi: 48, hdpi: 72, xhdpi: 96, xxhdpi: 144, xxxhdpi: 192 };
  for (const [d, size] of Object.entries(legacy)) {
    await png(SVG.rounded, size, track(join(res, `mipmap-${d}/ic_launcher.png`)));
    await png(SVG.circle, size, track(join(res, `mipmap-${d}/ic_launcher_round.png`)));
  }

  // Notification status-bar icon — white silhouette (Android renders these by
  // alpha only; a colour icon becomes a flat white square).
  const notif = { mdpi: 24, hdpi: 36, xhdpi: 48, xxhdpi: 72, xxxhdpi: 96 };
  for (const [d, size] of Object.entries(notif)) {
    await png(SVG.monochrome, size, track(join(res, `drawable-${d}/ic_stat_nammatn.png`)));
  }

  // Integration guide for dropping these into a native Android project.
  const readme = `# NammaTN — native Android icon resources

Copy the contents of \`res/\` into your project's \`app/src/main/res/\`
(merging the \`drawable*/\`, \`mipmap*/\` folders).

## AndroidManifest.xml

\`\`\`xml
<application
    android:icon="@mipmap/ic_launcher"
    android:roundIcon="@mipmap/ic_launcher_round"
    ... >
\`\`\`

## What's included (Material adaptive-icon guidelines)

| Resource | Purpose |
|----------|---------|
| \`drawable/ic_launcher_foreground.xml\` | adaptive foreground (vector) — mark within the 66dp safe zone |
| \`drawable/ic_launcher_background.xml\` | adaptive background (vector, crimson gradient) |
| \`drawable/ic_launcher_monochrome.xml\` | Android 13+ themed-icon layer (vector silhouette) |
| \`mipmap-anydpi-v26/ic_launcher*.xml\` | adaptive-icon definitions (API 26+) |
| \`mipmap-*/ic_launcher(_round).png\` | legacy launcher icons (API < 26) |
| \`drawable-*/ic_stat_nammatn.png\` | notification status-bar icon (white silhouette) |

## Notification icon

Reference it from your notification channel / builder as
\`@drawable/ic_stat_nammatn\` (and set an accent colour, e.g. \`#A00000\`).
Don't use \`@mipmap/ic_launcher\` for notifications — it renders as a white square.

## Play Store

Use \`../play-store-icon-512.png\` (512×512) for the store listing.
`;
  writeFileSync(track(join(HERE, 'dist', 'android', 'README.md')), readme);
}

// 4) Web — favicons, apple-touch, PWA icons (in both public/ and src/assets/logo).
async function web() {
  // SVG favicons (rounded badge — scales crisply in tabs).
  writeFileSync(track(R('public/favicon.svg')), SVG.rounded);
  writeFileSync(track(R('src/assets/logo/favicon.svg')), SVG.rounded);
  // Raster favicons.
  await png(SVG.rounded, 16, track(R('public/favicon-16.png')));
  await png(SVG.rounded, 32, track(R('public/favicon-32.png')));
  await png(SVG.rounded, 16, track(R('src/assets/logo/icon-16.png')));
  await png(SVG.rounded, 32, track(R('src/assets/logo/icon-32.png')));
  // .ico (16/32/48 packed PNGs).
  const icoSizes = [16, 32, 48];
  const icoBufs = await Promise.all(icoSizes.map((s) => sharp(buf(SVG.rounded), { density: 512 }).resize(s, s).png().toBuffer()));
  writeFileSync(track(R('public/favicon.ico')), packIco(icoSizes, icoBufs));
  // apple-touch (full-bleed; iOS applies its own corner mask).
  await png(SVG.master, 180, track(R('public/apple-touch-icon.png')));
  await png(SVG.master, 180, track(R('src/assets/logo/apple-touch-icon.png')));
  // PWA "any" icons (full-bleed square — shown as-is on desktop/install).
  await png(SVG.master, 192, track(R('src/assets/logo/icon-192.png')));
  await png(SVG.master, 512, track(R('src/assets/logo/icon-512.png')));
  // PWA dedicated "maskable" icons (glyph inside the safe zone, per spec —
  // kept separate from "any" so neither context crops or letterboxes the mark).
  await png(SVG.maskable, 192, track(R('src/assets/logo/icon-maskable-192.png')));
  await png(SVG.maskable, 512, track(R('src/assets/logo/icon-maskable-512.png')));
}

// 5) In-app brand mark (keep 48 viewBox so existing layout/CSS is unaffected).
function brandMark() {
  writeFileSync(track(R('src/assets/logo/logo-mark.svg')), logoMark48());
}

// 6) Apple Icon Composer .icon bundle (layered, Liquid-Glass aware).
async function iconComposer() {
  // Bundle lives in the repo for source control, and is also placed into the
  // iOS-native project so Xcode 26 can compile it as the primary app icon.
  const targets = [
    join(HERE, 'NammaTN.icon'),
    R('ios-native/NammaTN/Resources/AppIcon.icon'),
  ];
  // extended-srgb literal of #A00000 (160,0,0) = --brand-700, the original icon fill.
  const brand = 'extended-srgb:0.62745,0.00000,0.00000,1.00000';
  const iconJson = {
    fill: { 'automatic-gradient': brand },
    groups: [
      {
        layers: [
          {
            'image-name': 'Foreground.svg',
            name: 'NammaTN',
            position: { scale: 1, 'translation-in-points': [0, 0] },
          },
        ],
      },
    ],
    'supported-platforms': {
      circles: ['watchOS'],
      squares: 'shared',
    },
  };
  for (const dir of targets) {
    if (existsSync(dir)) rmSync(dir, { recursive: true, force: true });
    mkdirSync(join(dir, 'Assets'), { recursive: true });
    writeFileSync(join(dir, 'icon.json'), JSON.stringify(iconJson, null, 2) + '\n');
    writeFileSync(join(dir, 'Assets', 'Foreground.svg'), SVG.fgIOS);
    track(dir);
  }
}

// 7) macOS / generic .icns (covers "future cases" — Mac apps, Electron, etc.).
async function icns() {
  const tmp = join(HERE, 'dist', 'NammaTN.iconset');
  rmSync(tmp, { recursive: true, force: true }); // clean only our intermediate, not sibling dist/ outputs
  mkdirSync(tmp, { recursive: true });
  const specs = [
    ['icon_16x16.png', 16], ['icon_16x16@2x.png', 32],
    ['icon_32x32.png', 32], ['icon_32x32@2x.png', 64],
    ['icon_128x128.png', 128], ['icon_128x128@2x.png', 256],
    ['icon_256x256.png', 256], ['icon_256x256@2x.png', 512],
    ['icon_512x512.png', 512], ['icon_512x512@2x.png', 1024],
  ];
  for (const [name, size] of specs) await png(SVG.rounded, size, join(tmp, name));
  // a clean 1024 master for reuse (App Store marketing, etc.)
  await png(SVG.master, 1024, track(join(HERE, 'dist', 'icon-1024.png')));
  // Google Play Store listing icon — exactly 512×512, 32-bit, full-bleed.
  await png(SVG.master, 512, track(join(HERE, 'dist', 'play-store-icon-512.png')));
  try {
    execFileSync('iconutil', ['-c', 'icns', tmp, '-o', join(HERE, 'dist', 'NammaTN.icns')]);
    track(join(HERE, 'dist', 'NammaTN.icns'));
  } catch (e) {
    console.warn('iconutil failed (skipping .icns):', e.message);
  }
  rmSync(tmp, { recursive: true, force: true }); // drop the intermediate .iconset
}

// Minimal ICO encoder (PNG-in-ICO; supported by all modern browsers).
function packIco(sizes, pngBufs) {
  const count = sizes.length;
  const header = Buffer.alloc(6);
  header.writeUInt16LE(0, 0); header.writeUInt16LE(1, 2); header.writeUInt16LE(count, 4);
  const entries = Buffer.alloc(16 * count);
  let offset = 6 + 16 * count;
  sizes.forEach((s, i) => {
    const e = entries.subarray(16 * i, 16 * i + 16);
    e.writeUInt8(s >= 256 ? 0 : s, 0);
    e.writeUInt8(s >= 256 ? 0 : s, 1);
    e.writeUInt8(0, 2); e.writeUInt8(0, 3);
    e.writeUInt16LE(1, 4); e.writeUInt16LE(32, 6);
    e.writeUInt32LE(pngBufs[i].length, 8);
    e.writeUInt32LE(offset, 12);
    offset += pngBufs[i].length;
  });
  return Buffer.concat([header, entries, ...pngBufs]);
}

async function main() {
  writeSources();
  await iosNative();
  iosInAppBrand();
  await androidNative();
  await web();
  brandMark();
  await iconComposer();
  await icns();
  console.log(`\n✅ Generated ${wrote.length} artifacts:\n`);
  for (const p of wrote.sort()) console.log('   ' + p);
}

main().catch((e) => { console.error(e); process.exit(1); });
