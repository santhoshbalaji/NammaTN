# API contract

`openapi.json` is the source-of-truth contract for the HTTP API that the web,
iOS, and Android clients consume. It is OpenAPI 3.1 (JSON form — valid OpenAPI,
and parseable by any tooling that reads YAML or JSON).

## Drift gate

`cmd/server/openapi_drift_test.go` (`TestRoutesMatchOpenAPISpec`) walks the real
chi router built by `buildRouter` and asserts that **every registered route is
documented here, and every documented operation has a matching route**. It runs
as a required CI step (Backend gate of the "CI gates" check, `scripts/ci/gate.sh`),
so adding/removing/renaming a route without updating this file fails the build.
The check compares method + path (path parameters are normalized, so parameter
names don't need to match exactly).

This is what turns contract drift — e.g. a client calling an endpoint the server
never registered (the original `near-pulse` 404) — into a build-time failure.

## When you change a route

1. Add/edit/remove the route in `cmd/server/main.go` (`buildRouter`).
2. Update `openapi.json` to match (path + method; add request/response schemas for
   citizen-facing endpoints).
3. `go test ./cmd/server/ -run TestRoutesMatchOpenAPISpec` until green.

## Schema depth

Core citizen flows (auth, issues, near-pulse, engagement, profile) carry full
request/response schemas under `components.schemas`. Government-reference, admin,
and sync endpoints are documented at path + operation level; enrich their schemas
as needed.

## Generated typed clients

`scripts/openapi-codegen/generate.mjs` (`npm run api:gen`) generates typed models
+ endpoint path/method constants for all three clients from this spec:

- Web (TS):     `src/app/core/api/generated/{models.ts,endpoints.ts}`
- iOS (Swift):  `ios-native/NammaTN/Generated/{APIModels.swift,APIEndpoints.swift}` (models namespaced under `enum API`)
- Android (KT): `android-native/app/src/main/java/app/nammatn/data/generated/{ApiModels.kt,ApiEndpoints.kt}`

The hand-written networking shells are kept and fed these generated models + path
constants, so a renamed/removed endpoint becomes a compile error in every client.
`npm run api:check` (a required CI gate) regenerates and fails if the committed
output drifts from the spec.

## Consumer contract gate

`cmd/server/consumer_contract_test.go` (`TestNativeClientsCallKnownEndpoints`,
required in CI) statically scans the native iOS/Android service sources for the
endpoint paths they call and fails if any is absent from this spec — the
*consumer* half of the contract. It caught three real drifts at introduction
(native `markRead`/`setVisibility` using the wrong verb/path, iOS `mark-fixed`
calling `/fix`).

## When you change a route

1. Add/edit/remove the route in `cmd/server/main.go` (`buildRouter`).
2. Update `openapi.json` to match (path + method; add request/response schemas).
3. `npm run api:gen` to regenerate the typed clients.
4. `go test ./cmd/server/ -run 'TestRoutesMatchOpenAPISpec|TestNativeClientsCallKnownEndpoints'` until green.
