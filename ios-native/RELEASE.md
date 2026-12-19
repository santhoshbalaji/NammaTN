# NammaTN iOS release

The project is configured for bundle id `in.nammatn.ios`, Sign in with Apple, Associated Domains, Push Notifications, App
Groups, and the privacy manifest. Version `1.0` / build `1` is suitable for the
first App Store Connect upload. Apple requires App Store uploads to be built with
Xcode 26 or later and the iOS 26 SDK or later; the verified local toolchain is
Xcode 26.5 / iOS SDK 26.5.

## Required account-owned inputs

- Apple Distribution certificate and an App Store provisioning profile (or
  automatic signing access for the selected team).
- The App ID capabilities enabled in Apple Developer: Sign in with Apple, Push
  Notifications, Associated Domains, and App Groups.
- An APNs production key/certificate installed on the backend.
- App Store Connect app record, agreements, tax/banking state, privacy answers,
  age rating, category, support URL, screenshots, and reviewer contact/test account.

## Build, archive, and export

From `ios-native/`, create the ignored `LocalSigning.xcconfig` with
`DEVELOPMENT_TEAM = YOUR_APPLE_TEAM_ID`. Both the app and widget load this
setting for Debug and Release. The checked-in default is empty.

Copy the export options template and replace `YOUR_APPLE_TEAM_ID` in the
local plist with the same team ID.

```bash
cp ExportOptions.plist.example ExportOptions.plist
# Set teamID in ExportOptions.plist before running the release check.
./scripts/verify-store-release.sh --online

xcodebuild -project NammaTN.xcodeproj -scheme NammaTN \
  -destination 'generic/platform=iOS' -archivePath build/NammaTN.xcarchive archive

xcodebuild -exportArchive -archivePath build/NammaTN.xcarchive \
  -exportPath build/export -exportOptionsPlist ExportOptions.plist
```

Validate the archive in Xcode Organizer before upload. Do not use a development
identity or simulator build as store evidence. Increment `CURRENT_PROJECT_VERSION`
for every subsequent upload.

The verification script is intentionally fail-closed. It checks the privacy and
entitlement plists, production bundle/team/API settings, local export options, an
installed Apple Distribution identity, and (with `--online`) the live Universal
Link, privacy, and terms endpoints.

## Account-owned completion sequence

1. In Certificates, Identifiers & Profiles, confirm App ID `in.nammatn.ios` has
   Sign in with Apple, Push Notifications, Associated Domains, and App Groups.
   Confirm the widget App ID and shared App Group as well.
2. Install an Apple Distribution certificate in this Mac's login keychain or give
   Xcode automatic-signing access to the configured team.
3. Create an APNs key, retain its `.p8` file and Key ID securely, and configure the
   production backend with `APNS_KEY_P8`/`APNS_KEY_P8_FILE`, `APNS_KEY_ID`,
   `APNS_TEAM_ID=<team-id>`, `APNS_TOPIC=in.nammatn.ios`, and
   `APNS_PRODUCTION=true`. Never commit the key.
4. Copy `ExportOptions.plist.example` to ignored `ExportOptions.plist`, run the
   release gate, archive, export, and validate in Xcode Organizer.
5. Upload to TestFlight and exercise guest, Apple/Google login, camera, photo
   library, location, anonymous and signed-in reports, offline replay, push,
   Universal Links, widgets/Live Activity, moderation, and account deletion on a
   physical iPhone.
6. Complete App Privacy, age rating, category, government-affiliation answer,
   export compliance, support/marketing/privacy URLs, screenshots, reviewer
   contact, review notes, and a working reviewer account before submitting.

Official references: [enable App ID capabilities](https://developer.apple.com/help/account/identifiers/enable-app-capabilities),
[create an APNs key](https://developer.apple.com/help/account/keys/create-a-private-key),
[create the App Store Connect record](https://developer.apple.com/help/app-store-connect/create-an-app-record/add-a-new-app/),
[upload builds](https://developer.apple.com/help/app-store-connect/manage-builds/upload-builds),
[complete App Privacy](https://developer.apple.com/help/app-store-connect/manage-app-information/manage-app-privacy),
[current SDK submission minimums](https://developer.apple.com/app-store/submitting/),
and [submit for review](https://developer.apple.com/help/app-store-connect/manage-submissions-to-app-review/submit-an-app).
