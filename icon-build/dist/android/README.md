# NammaTN — native Android icon resources

Copy the contents of `res/` into your project's `app/src/main/res/`
(merging the `drawable*/`, `mipmap*/` folders).

## AndroidManifest.xml

```xml
<application
    android:icon="@mipmap/ic_launcher"
    android:roundIcon="@mipmap/ic_launcher_round"
    ... >
```

## What's included (Material adaptive-icon guidelines)

| Resource | Purpose |
|----------|---------|
| `drawable/ic_launcher_foreground.xml` | adaptive foreground (vector) — mark within the 66dp safe zone |
| `drawable/ic_launcher_background.xml` | adaptive background (vector, crimson gradient) |
| `drawable/ic_launcher_monochrome.xml` | Android 13+ themed-icon layer (vector silhouette) |
| `mipmap-anydpi-v26/ic_launcher*.xml` | adaptive-icon definitions (API 26+) |
| `mipmap-*/ic_launcher(_round).png` | legacy launcher icons (API < 26) |
| `drawable-*/ic_stat_nammatn.png` | notification status-bar icon (white silhouette) |

## Notification icon

Reference it from your notification channel / builder as
`@drawable/ic_stat_nammatn` (and set an accent colour, e.g. `#A00000`).
Don't use `@mipmap/ic_launcher` for notifications — it renders as a white square.

## Play Store

Use `../play-store-icon-512.png` (512×512) for the store listing.
