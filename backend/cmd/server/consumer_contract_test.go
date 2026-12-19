package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// This is the consumer half of the contract gate. The route-vs-spec drift test
// proves the SERVER and the spec agree; this test proves the native CLIENTS only
// call endpoints the spec defines — catching exactly the failure the analysis
// flagged, where iOS and Android both called GET /issues/near-pulse, an endpoint
// the backend never registered, and silently swallowed the 404.
//
// It statically scans the iOS and Android service sources for the path literals
// passed to their HTTP-client methods, normalizes interpolations to {}, and
// asserts every (method, path) pair is present in api/openapi.json. It is
// DB-free, so it runs as a required CI gate.
//
// The web client composes URLs from a per-service `base` constant rather than
// passing whole-path literals, so it is not statically scannable the same way;
// its critical calls are instead spec-derived through the generated
// Endpoints/typed-model layer (scripts/openapi-codegen) guarded by api:check.

// callRE matches Swift/Kotlin calls like `.get("/x")`, `.get<T>("/x")`,
// `.post("/x")`, `.uploadMultipart("/x", ...)` — capturing the HTTP verb and the
// first string-literal argument (the path).
var callRE = regexp.MustCompile(`\.(get|post|put|patch|delete|uploadMultipart)\b\s*(?:<[^>]*>)?\s*\(\s*"([^"]*)"`)

// sendRE matches the Android `api.send("POST", "/x", ...)` shape.
var sendRE = regexp.MustCompile(`\.send\s*\(\s*"([A-Za-z]+)"\s*,\s*"([^"]*)"`)

// interpRE collapses Swift `\(...)`, Kotlin `${...}` and `$ident` interpolations
// to the spec's {} placeholder.
var interpRE = regexp.MustCompile(`\\\([^)]*\)|\$\{[^}]*\}|\$[A-Za-z_][A-Za-z0-9_]*`)

type clientCall struct {
	method, path, file string
}

func normClientPath(p string) string {
	if i := strings.IndexAny(p, "?#"); i >= 0 {
		p = p[:i] // drop query string / fragment
	}
	p = interpRE.ReplaceAllString(p, "{}")
	return normalizePath(p) // shared with the drift test: collapses {x} → {}
}

// scanClient walks a client source dir and returns every API call it can extract.
func scanClient(t *testing.T, root string, verb func(string) string) []clientCall {
	t.Helper()
	var calls []clientCall
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !(strings.HasSuffix(path, ".swift") || strings.HasSuffix(path, ".kt")) {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, m := range callRE.FindAllStringSubmatch(string(src), -1) {
			p := m[2]
			if !strings.HasPrefix(p, "/") {
				continue // not an API path (e.g. a query-only fragment)
			}
			calls = append(calls, clientCall{method: verb(m[1]), path: normClientPath(p), file: filepath.Base(path)})
		}
		for _, m := range sendRE.FindAllStringSubmatch(string(src), -1) {
			p := m[2]
			if !strings.HasPrefix(p, "/") {
				continue
			}
			calls = append(calls, clientCall{method: strings.ToUpper(m[1]), path: normClientPath(p), file: filepath.Base(path)})
		}
		return nil
	})
	if err != nil {
		t.Fatalf("scan %s: %v", root, err)
	}
	return calls
}

// relSpec returns the spec routes as a set of "METHOD /relative/path" (the
// /api/v1 prefix stripped to match how the clients address endpoints), plus a
// path-only set for a softer fallback assertion.
func relSpec(t *testing.T) (methodPath map[string]bool, pathOnly map[string]bool) {
	full := specRoutes(t) // "METHOD /api/v1/..." normalized
	methodPath = map[string]bool{}
	pathOnly = map[string]bool{}
	for k := range full {
		parts := strings.SplitN(k, " ", 2)
		if len(parts) != 2 {
			continue
		}
		rel := strings.TrimPrefix(parts[1], "/api/v1")
		if rel == "" {
			rel = "/"
		}
		methodPath[parts[0]+" "+rel] = true
		pathOnly[rel] = true
	}
	return methodPath, pathOnly
}

func TestNativeClientsCallKnownEndpoints(t *testing.T) {
	root := "../../.." // backend/cmd/server → repo root
	iosDir := filepath.Join(root, "ios-native/NammaTN")
	androidDir := filepath.Join(root, "android-native/app/src/main/java/app/nammatn")

	if _, err := os.Stat(iosDir); err != nil {
		t.Skipf("iOS source not found (%v) — skipping", err)
	}

	upper := func(s string) string { return strings.ToUpper(s) }
	// uploadMultipart is a POST.
	verb := func(s string) string {
		if s == "uploadMultipart" {
			return "POST"
		}
		return upper(s)
	}

	calls := append(scanClient(t, iosDir, verb), scanClient(t, androidDir, verb)...)
	if len(calls) == 0 {
		t.Fatal("extracted zero client API calls — the scanner regex is likely broken")
	}

	methodPath, pathOnly := relSpec(t)

	var problems []string
	seen := map[string]bool{}
	for _, c := range calls {
		key := c.method + " " + c.path
		if seen[key] {
			continue
		}
		seen[key] = true
		if methodPath[key] {
			continue
		}
		// The path exists but under a different verb — report as a method
		// mismatch (still a contract problem, but more specific).
		if pathOnly[c.path] {
			problems = append(problems, c.file+": "+key+" — path exists but not for method "+c.method)
			continue
		}
		problems = append(problems, c.file+": "+key+" — no such endpoint in api/openapi.json")
	}
	if len(problems) > 0 {
		t.Errorf("%d native client call(s) reference endpoints absent from the OpenAPI contract:\n  %s",
			len(problems), strings.Join(problems, "\n  "))
	}
}
