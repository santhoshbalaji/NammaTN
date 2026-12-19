# NammaTN Android — Release / Google Cloud checklist

The code is release-capable, but a store upload must pass the credential and signing
gate below. Google **Sign-In** and **Maps** depend on the
app's **signing fingerprint (SHA-1)** being registered in the Google Cloud project
(`875300393873`). Each signing key (debug, release, Play App Signing) is a *different*
SHA-1, and **each must be registered** or sign-in / maps silently fail on that build.
The app already compiles and targets Android 16 / API 36, which is Google's required
target for new apps and updates from 31 August 2026.

## Signing fingerprints

| Build | Keystore | SHA-1 |
|-------|----------|-------|
| debug / **preview** APK | `~/.android/debug.keystore` | `A9:35:6B:BB:DC:B2:E1:CA:08:E3:9B:8C:5E:5C:C6:22:16:B5:1E:6C` |
| **release/upload** AAB | `android-native/nammatn-upload.jks` (alias `nammatn-upload`) | `53:0C:D0:2B:78:01:DB:16:3B:5B:E4:4C:22:48:59:E5:8A:5E:7F:06` |
| Play Store (later) | Google Play App Signing | from Play Console → Setup → App signing |

Re-read a fingerprint anytime:
```bash
cd android-native
./scripts/with-upload-key.sh keytool -list -v \
  -keystore nammatn-upload.jks -alias nammatn-upload \
  -storepass:env NAMMATN_UPLOAD_STORE_PASSWORD
```
(The upload-key password is stored in macOS Keychain service
`in.nammatn.app.upload-keystore`; `keystore.properties` contains only the ignored
keystore path and alias. Back up the keystore and password securely.)

## What must exist in Cloud Console (project 875300393873)

1. **Web OAuth client** — used as `serverClientId` in the app (already wired):
   `875300393873-qgmb17nhrb5rr5e6vvi7jem67vkm764g.apps.googleusercontent.com`
   This is also the backend's `GOOGLE_CLIENT_ID` (token audience). **Do NOT** put an
   Android client ID here.

2. **Android OAuth client(s)** — one per signing SHA-1, package `in.nammatn.app`.
   Needed for "Sign in with Google" (Credential Manager). Add the SHA-1 read from
   the actual release key. (You never reference these client IDs in code.)

3. **Maps API key** (supplied at build time and embedded in the APK):
   - **API restrictions** → enable **Maps SDK for Android**.
   - **Application restrictions** → Android apps → add `in.nammatn.app` + each SHA-1
     (debug for preview, release for release). Or "None" for quick testing.
   - The project must have a **billing account** linked (Android map loads are free,
     but Maps Platform requires billing to be set up).

## Store release gate

Before uploading, restore/create the release keystore, copy
`keystore.properties.example` to the ignored `keystore.properties`, add the Firebase
`app/google-services.json`, and set the production Maps and OAuth Gradle properties.
On macOS, store the upload password in Keychain service
`in.nammatn.app.upload-keystore` and run Gradle through
`scripts/with-upload-key.sh`. The gate fails if an AAB is unsigned or
partially unsigned, or if Maps, Google Sign-In, push, or the production API is not
configured. On success it prints the upload certificate SHA-1 and SHA-256; record
those fingerprints without recording the keystore passwords.

After the first internal-track upload, copy the **Play App Signing** SHA-256 from
Play Console (not the upload-key SHA-256) into
`public/.well-known/assetlinks.json`, deploy the web release, and verify the live
file before testing App Links from the Play-installed build.

## Build commands
```bash
cd android-native
export JAVA_HOME="/Applications/Android Studio.app/Contents/jbr/Contents/Home"
export ANDROID_HOME="$HOME/Library/Android/sdk"
./gradlew :app:assemblePreview    # debug-signed, prod backend — share for quick testing
./scripts/with-upload-key.sh ./gradlew :app:verifyStoreRelease
                                  # builds and validates the store-bound AAB
```
For release builds, set `MAPS_API_KEY` in `~/.gradle/gradle.properties` or via
`ORG_GRADLE_PROJECT_MAPS_API_KEY`.

## Version numbers

`versionCode` and `versionName` default to `1` / `1.0.0` and can be overridden per
build with Gradle properties, so CI can bump them without editing
`app/build.gradle.kts`:
```bash
./scripts/with-upload-key.sh ./gradlew :app:verifyStoreRelease \
  -PversionCode=42 -PversionName=1.2.0
```
- `versionCode` must be a positive integer and **strictly greater** than every
  build already uploaded to Play (any track); Play rejects a reused code. A
  non-numeric value fails the build. A CI run number (e.g.
  `-PversionCode=$GITHUB_RUN_NUMBER`) is a simple monotonic source.
- `versionName` is the user-visible string; it is also sent as
  `X-Client-Version`, which `/app-config` compares against `minSupportedVersion` for the
  "Update required" gate, so keep it semver-like (`MAJOR.MINOR.PATCH`).
- The same values can be set in `~/.gradle/gradle.properties` or with
  `ORG_GRADLE_PROJECT_versionCode` / `ORG_GRADLE_PROJECT_versionName` env vars.

## Account-owned completion sequence

1. Back up the created `nammatn-upload.jks` and its Keychain/password-manager
   credential in separate secure locations. Keep this same upload key for later
   Play releases unless Google Play's supported upload-key reset process is used.
2. Keep ignored `keystore.properties` configured with `storeFile` and `keyAlias`;
   never add signing passwords to the repository.
3. Keep Firebase project `875300393873` app `in.nammatn.app` and its ignored
   `android-native/app/google-services.json` synchronized.
4. Register each certificate as a separate Android OAuth client and as an
   additional Maps restriction so older builds remain authorized.
5. Run unit tests, `assemblePreview`, and `verifyStoreRelease`; install the preview
   on a device and exercise guest, Google login, camera, location, report, map,
   notifications, account deletion, and deep links.
6. Upload the verified AAB to Play Console's internal track, enable Play App
   Signing, add its SHA-1 to OAuth/Maps and its SHA-256 to `assetlinks.json`, then
   repeat the device checks using the Play-installed build.
7. Complete App access, Data safety, content rating, government affiliation,
   privacy policy, screenshots, feature graphic, support contact, and release notes
   before promoting beyond internal testing.

Official references: [Play App Signing](https://support.google.com/googleplay/android-developer/answer/9842756),
[prepare and roll out a release](https://support.google.com/googleplay/android-developer/answer/9859348),
[prepare the app for review](https://support.google.com/googleplay/android-developer/answer/9859455),
[target API requirements](https://support.google.com/googleplay/android-developer/answer/11926878),
and [Firebase Android setup](https://firebase.google.com/docs/android/learn-more).
