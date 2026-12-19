#!/usr/bin/env bash
# CI drift gate for the generated API clients: regenerate from the OpenAPI spec
# and fail if the committed output differs (i.e. the spec changed but the
# generated clients were not regenerated, or a generated file was hand-edited).
set -euo pipefail
cd "$(dirname "$0")/../.."

node scripts/openapi-codegen/generate.mjs

GENERATED=(
  src/app/core/api/generated/models.ts
  src/app/core/api/generated/endpoints.ts
  ios-native/NammaTN/Generated/APIModels.swift
  ios-native/NammaTN/Generated/APIEndpoints.swift
  android-native/app/src/main/java/app/nammatn/data/generated/ApiModels.kt
  android-native/app/src/main/java/app/nammatn/data/generated/ApiEndpoints.kt
)

if ! git diff --quiet -- "${GENERATED[@]}"; then
  echo "ERROR: generated API clients are out of date with backend/api/openapi.json."
  echo "Run 'npm run api:gen' and commit the result."
  git --no-pager diff --stat -- "${GENERATED[@]}"
  exit 1
fi
echo "OK: generated API clients match the OpenAPI spec."
