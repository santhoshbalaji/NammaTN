package store

import (
	"os"
	"strings"
	"testing"
)

func TestProgressSeedContainsNoIllustrativeDeliveryClaims(t *testing.T) {
	data, err := os.ReadFile("progress.go")
	if err != nil {
		t.Fatal(err)
	}
	seed := string(data)
	start := strings.Index(seed, "func (s *ProgressStore) Seed")
	if start < 0 {
		t.Fatal("Seed function not found")
	}
	active := seed[start:]
	if comment := strings.Index(active, "Legacy illustrative delivery data intentionally disabled."); comment >= 0 {
		active = active[:comment]
	}
	for _, unsupported := range []string{
		"500 Health & Wellness Centres inaugurated",
		"200-unit free electricity scheme activated statewide",
		"₹2,500 Madhippumigu Magalir Thittam first instalment paid",
	} {
		if strings.Contains(active, unsupported) {
			t.Fatalf("illustrative delivery claim remains active in seed: %s", unsupported)
		}
	}
}
