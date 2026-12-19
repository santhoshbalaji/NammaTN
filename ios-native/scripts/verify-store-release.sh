#!/usr/bin/env bash
set -euo pipefail

IOS_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ONLINE=0
FAILURES=0

if [[ "${1:-}" == "--online" ]]; then
  ONLINE=1
elif [[ $# -gt 0 ]]; then
  echo "Usage: $0 [--online]" >&2
  exit 2
fi

pass() { echo "PASS: $1"; }
fail() { echo "FAIL: $1" >&2; FAILURES=$((FAILURES + 1)); }

require_file() {
  if [[ -f "$1" ]]; then pass "$2"; else fail "$2 (missing: $1)"; fi
}

contains() {
  if grep -Fq "$2" "$1"; then pass "$3"; else fail "$3"; fi
}

require_file "$IOS_ROOT/NammaTN.xcodeproj/project.pbxproj" "Xcode project exists"
require_file "$IOS_ROOT/NammaTN/Resources/Info.plist" "Info.plist exists"
require_file "$IOS_ROOT/NammaTN/Resources/PrivacyInfo.xcprivacy" "privacy manifest exists"
require_file "$IOS_ROOT/NammaTN/Resources/NammaTN.entitlements" "app entitlements exist"
require_file "$IOS_ROOT/NammaTNWidgets/NammaTNWidgets.entitlements" "widget entitlements exist"

for plist in \
  "$IOS_ROOT/NammaTN/Resources/Info.plist" \
  "$IOS_ROOT/NammaTN/Resources/PrivacyInfo.xcprivacy" \
  "$IOS_ROOT/NammaTN/Resources/NammaTN.entitlements" \
  "$IOS_ROOT/NammaTNWidgets/Info.plist" \
  "$IOS_ROOT/NammaTNWidgets/NammaTNWidgets.entitlements"; do
  if plutil -lint "$plist" >/dev/null; then
    pass "valid plist: ${plist#"$IOS_ROOT/"}"
  else
    fail "invalid plist: ${plist#"$IOS_ROOT/"}"
  fi
done

contains "$IOS_ROOT/project.yml" "PRODUCT_BUNDLE_IDENTIFIER: in.nammatn.ios" "bundle id is in.nammatn.ios"
TEAM_ID=""
if [[ -f "$IOS_ROOT/LocalSigning.xcconfig" ]]; then
  TEAM_ID="$(sed -nE 's/^[[:space:]]*DEVELOPMENT_TEAM[[:space:]]*=[[:space:]]*([A-Z0-9]{10})[[:space:]]*$/\1/p' "$IOS_ROOT/LocalSigning.xcconfig")"
fi
if [[ "$TEAM_ID" =~ ^[A-Z0-9]{10}$ ]]; then
  pass "Apple team is set in LocalSigning.xcconfig"
else
  fail "set DEVELOPMENT_TEAM in LocalSigning.xcconfig to your Apple team ID"
fi
contains "$IOS_ROOT/project.yml" "API_BASE_URL: \"https://nammatn.in/api/v1\"" "Release API is production"
contains "$IOS_ROOT/NammaTN/Resources/NammaTN.entitlements" "applinks:nammatn.in" "Associated Domains entitlement is configured"
contains "$IOS_ROOT/NammaTN/Resources/NammaTN.entitlements" "com.apple.developer.applesignin" "Sign in with Apple entitlement is configured"

if command -v xcodebuild >/dev/null 2>&1; then
  XCODE_VERSION="$(xcodebuild -version | awk 'NR == 1 { print $2 }')"
  XCODE_MAJOR="${XCODE_VERSION%%.*}"
  if [[ "$XCODE_MAJOR" =~ ^[0-9]+$ ]] && ((XCODE_MAJOR >= 26)); then
    pass "Xcode $XCODE_VERSION satisfies the App Store Xcode 26 minimum"
  else
    fail "Xcode 26 or later is required (found: ${XCODE_VERSION:-unknown})"
  fi
else
  fail "xcodebuild is unavailable"
fi

if command -v xcrun >/dev/null 2>&1; then
  IOS_SDK_VERSION="$(xcrun --sdk iphoneos --show-sdk-version 2>/dev/null || true)"
  IOS_SDK_MAJOR="${IOS_SDK_VERSION%%.*}"
  if [[ "$IOS_SDK_MAJOR" =~ ^[0-9]+$ ]] && ((IOS_SDK_MAJOR >= 26)); then
    pass "iOS SDK $IOS_SDK_VERSION satisfies the App Store iOS 26 SDK minimum"
  else
    fail "iOS 26 SDK or later is required (found: ${IOS_SDK_VERSION:-unknown})"
  fi
else
  fail "xcrun is unavailable"
fi

if [[ -f "$IOS_ROOT/ExportOptions.plist" ]]; then
  if plutil -lint "$IOS_ROOT/ExportOptions.plist" >/dev/null; then
    EXPORT_TEAM="$(/usr/libexec/PlistBuddy -c 'Print :teamID' "$IOS_ROOT/ExportOptions.plist" 2>/dev/null || true)"
    if [[ -n "$TEAM_ID" && "$EXPORT_TEAM" == "$TEAM_ID" ]]; then
      pass "ExportOptions.plist matches the local Apple team"
    else
      fail "set teamID in ExportOptions.plist to match LocalSigning.xcconfig"
    fi
  else
    fail "ExportOptions.plist is invalid"
  fi
else
  fail "ExportOptions.plist is missing (copy ExportOptions.plist.example locally)"
fi

IDENTITIES="$(security find-identity -v -p codesigning 2>/dev/null || true)"
if grep -Eq '"(Apple Distribution|iPhone Distribution):' <<<"$IDENTITIES"; then
  pass "Apple Distribution signing identity is installed"
else
  fail "no Apple Distribution signing identity is installed"
fi

# ── Signed build: push must be wired to the PRODUCTION APNs environment ──
# The checked-in entitlements say `aps-environment = development`; Xcode rewrites
# it from the distribution provisioning profile at export. Verify what was actually
# signed into the archived / exported app. Override the search with
# NAMMATN_ARCHIVE=/path/to/NammaTN.xcarchive|NammaTN.ipa|NammaTN.app.
check_aps_environment() {
  local app="$1" label="$2" ents value
  ents="$(mktemp -t nammatn-ents)"
  if ! codesign -d --entitlements :- "$app" >"$ents" 2>/dev/null || [[ ! -s "$ents" ]]; then
    fail "could not read signed entitlements from $label"
    rm -f "$ents"
    return
  fi
  value="$(/usr/libexec/PlistBuddy -c 'Print :aps-environment' "$ents" 2>/dev/null || true)"
  rm -f "$ents"
  if [[ "$value" == "production" ]]; then
    pass "$label is signed with aps-environment = production"
  else
    fail "$label is signed with aps-environment = '${value:-missing}' (must be 'production'; export with an App Store distribution profile)"
  fi
}

SIGNED_CANDIDATES=()
if [[ -n "${NAMMATN_ARCHIVE:-}" ]]; then
  SIGNED_CANDIDATES+=("$NAMMATN_ARCHIVE")
else
  shopt -s nullglob
  for candidate in "$IOS_ROOT"/build/*.xcarchive "$IOS_ROOT"/build/export/*.ipa "$IOS_ROOT"/build/*.ipa; do
    SIGNED_CANDIDATES+=("$candidate")
  done
  shopt -u nullglob
fi

if [[ ${#SIGNED_CANDIDATES[@]} -eq 0 ]]; then
  echo "SKIP: no archive or exported .ipa under build/ (set NAMMATN_ARCHIVE to check one) — aps-environment not verified"
else
  for candidate in "${SIGNED_CANDIDATES[@]}"; do
    label="${candidate#"$IOS_ROOT/"}"
    case "$candidate" in
      *.xcarchive)
        app="$candidate/Products/Applications/NammaTN.app"
        if [[ -d "$app" ]]; then
          check_aps_environment "$app" "$label"
        else
          fail "archive has no Products/Applications/NammaTN.app: $label"
        fi
        ;;
      *.ipa)
        unpacked="$(mktemp -d -t nammatn-ipa)"
        if unzip -q "$candidate" 'Payload/*' -d "$unpacked" 2>/dev/null && [[ -d "$unpacked/Payload/NammaTN.app" ]]; then
          check_aps_environment "$unpacked/Payload/NammaTN.app" "$label"
        else
          fail "could not unpack Payload/NammaTN.app from $label"
        fi
        rm -rf "$unpacked"
        ;;
      *.app)
        if [[ -d "$candidate" ]]; then
          check_aps_environment "$candidate" "$label"
        else
          fail "app bundle not found: $label"
        fi
        ;;
      *)
        fail "unsupported NAMMATN_ARCHIVE (expected .xcarchive, .ipa or .app): $label"
        ;;
    esac
  done
fi

# Marketing / build versions come from build settings (project.yml) and must be
# shared by the app and the widget extension.
contains "$IOS_ROOT/project.yml" 'MARKETING_VERSION: "1.0"' "marketing version is set in build settings"
for plist in "$IOS_ROOT/NammaTN/Resources/Info.plist" "$IOS_ROOT/NammaTNWidgets/Info.plist"; do
  contains "$plist" '$(MARKETING_VERSION)' "${plist#"$IOS_ROOT/"} uses \$(MARKETING_VERSION)"
  contains "$plist" '$(CURRENT_PROJECT_VERSION)' "${plist#"$IOS_ROOT/"} uses \$(CURRENT_PROJECT_VERSION)"
done

if [[ $ONLINE -eq 1 ]]; then
  AASA="$(curl -fsSL https://nammatn.in/.well-known/apple-app-site-association || true)"
  if [[ -n "$TEAM_ID" ]] && grep -Fq "$TEAM_ID.in.nammatn.ios" <<<"$AASA"; then
    pass "live Apple association file contains the app id"
  else
    fail "live Apple association file is missing the app id"
  fi
  for path in '/issues/*' '/i/*' '/report'; do
    if grep -Fq "\"$path\"" <<<"$AASA"; then
      pass "live Apple association file claims $path"
    else
      fail "live Apple association file does not claim $path"
    fi
  done

  for url in https://nammatn.in/privacy/ https://nammatn.in/terms/; do
    if curl -fsSIL "$url" >/dev/null; then
      pass "reachable: $url"
    else
      fail "unreachable: $url"
    fi
  done
fi

if [[ $FAILURES -gt 0 ]]; then
  echo "iOS App Store release gate failed with $FAILURES item(s)." >&2
  exit 1
fi

echo "iOS App Store release inputs verified. Archive and validate the signed Release build next."
