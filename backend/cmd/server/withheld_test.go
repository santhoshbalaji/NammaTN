package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestProductionRejectsInvalidWithheldPhoneKey(t *testing.T) {
	const child = "NAMMATN_TEST_WITHHELD_STARTUP"
	if os.Getenv(child) == "1" {
		main()
		return
	}

	for _, tc := range []struct {
		name, key, message string
	}{
		{"missing", "", "withheld phones: key MISSING"},
		{"non-hex", strings.Repeat("zz", 32), "withheld phones: key must be 32 bytes encoded as hex"},
		{"wrong length", strings.Repeat("01", 31), "withheld phones: key must be 32 bytes encoded as hex"},
		{"canary mismatch", strings.Repeat("01", 32), "withheld phones: key canary mismatch"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(child, "1")
			t.Setenv("APP_ENV", " PrOd ")
			t.Setenv("JWT_SECRET", "test-jwt-secret-only-used-to-check-startup")
			t.Setenv("ADMIN_PASSWORD", "test-admin-password")
			t.Setenv("GOOGLE_CLIENT_ID", "test-client")
			t.Setenv("CORS_ORIGINS", "https://app.example.test")
			t.Setenv("WITHHELD_PHONE_KEY", tc.key)
			t.Setenv("DATABASE_URL", "")
			cmd := exec.Command(os.Args[0], "-test.run=^TestProductionRejectsInvalidWithheldPhoneKey$")
			output, err := cmd.CombinedOutput()
			exit, ok := err.(*exec.ExitError)
			logs := string(output)
			if !ok || exit.ExitCode() != 1 || strings.Count(logs, tc.message) != 1 || strings.Contains(logs, "DATABASE_URL is required") {
				t.Fatalf("expected startup to exit once with %q: %v", tc.message, err)
			}
		})
	}
}
