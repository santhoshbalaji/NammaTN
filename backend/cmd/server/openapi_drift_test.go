package main

import (
	"encoding/json"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

var pathParamRE = regexp.MustCompile(`\{[^}]+\}`)

// normalizePath collapses path parameters to a placeholder so the route↔spec diff
// ignores parameter-name differences (chi {districtID} vs spec {districtId}).
func normalizePath(p string) string {
	return pathParamRE.ReplaceAllString(p, "{}")
}

// walkRoutes enumerates every "METHOD path" the real router registers. Built with a
// zero routerDeps: handlers are never invoked, only their method values are
// registered, which chi.Walk traverses fine.
func walkRoutes(t *testing.T) map[string]bool {
	t.Helper()
	r := buildRouter(routerDeps{})
	out := map[string]bool{}
	err := chi.Walk(r, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		route = strings.TrimSuffix(route, "/*")
		out[method+" "+normalizePath(route)] = true
		return nil
	})
	if err != nil {
		t.Fatalf("walk: %v", err)
	}
	return out
}

var httpMethods = map[string]bool{"get": true, "head": true, "post": true, "put": true, "patch": true, "delete": true}

// specRoutes parses the OpenAPI document into the same "METHOD path" set.
func specRoutes(t *testing.T) map[string]bool {
	t.Helper()
	raw, err := os.ReadFile("../../api/openapi.json")
	if err != nil {
		t.Fatalf("read spec: %v", err)
	}
	var doc struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse spec: %v", err)
	}
	out := map[string]bool{}
	for path, ops := range doc.Paths {
		for method := range ops {
			if !httpMethods[strings.ToLower(method)] {
				continue
			}
			out[strings.ToUpper(method)+" "+normalizePath(path)] = true
		}
	}
	return out
}

func diff(a, b map[string]bool) []string {
	var only []string
	for k := range a {
		if !b[k] {
			only = append(only, k)
		}
	}
	sort.Strings(only)
	return only
}

// TestRoutesMatchOpenAPISpec is the contract drift gate: every registered route
// must be documented in api/openapi.json and vice-versa. This turns drift like the
// near-pulse 404 (a client calling an endpoint the server never registered, or a
// removed endpoint a client still calls) into a build-time failure.
func TestRoutesMatchOpenAPISpec(t *testing.T) {
	routes := walkRoutes(t)
	spec := specRoutes(t)

	if missing := diff(routes, spec); len(missing) > 0 {
		t.Errorf("%d route(s) registered but MISSING from api/openapi.json — document them:\n  %s",
			len(missing), strings.Join(missing, "\n  "))
	}
	if extra := diff(spec, routes); len(extra) > 0 {
		t.Errorf("%d operation(s) in api/openapi.json with NO matching route — remove or fix:\n  %s",
			len(extra), strings.Join(extra, "\n  "))
	}
}
