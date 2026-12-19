package handler

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// TestHomeModulesMirrorWebRegistry keeps the native home grid in step with the
// web civic-module registry: every web module route must be served to the apps,
// with a Tamil title, so a module the web ships never silently goes missing on
// iOS/Android again.
func TestHomeModulesMirrorWebRegistry(t *testing.T) {
	src, err := os.ReadFile("../../../src/app/core/modules/civic-modules.ts")
	if err != nil {
		t.Skipf("web registry not readable: %v", err)
	}
	webRoutes := regexp.MustCompile(`route:\s*'([^']+)'`).FindAllStringSubmatch(string(src), -1)
	if len(webRoutes) == 0 {
		t.Fatal("no routes parsed from the web registry")
	}
	served := map[string]bool{}
	keys := map[string]bool{}
	for _, m := range homeModules() {
		if keys[m.Key] {
			t.Errorf("duplicate module key %q", m.Key)
		}
		keys[m.Key] = true
		if !strings.HasPrefix(m.Route, "/") {
			t.Errorf("module %q route %q must be an absolute path", m.Key, m.Route)
		}
		if strings.TrimSpace(m.TitleLocal) == "" {
			t.Errorf("module %q has no Tamil title", m.Key)
		}
		served[m.Route] = true
	}
	for _, r := range webRoutes {
		if !served[r[1]] {
			t.Errorf("web module route %q is missing from homeModules()", r[1])
		}
	}
}
