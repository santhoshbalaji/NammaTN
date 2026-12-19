package config

import "testing"

func TestLoadNormalizesAppEnvironment(t *testing.T) {
	for _, tc := range []struct {
		name, appEnv, want string
		production         bool
	}{
		{"production", "production", "production", true},
		{"production with whitespace and mixed case", " \tProDucTion\n", "production", true},
		{"production alias", " PrOd ", "production", true},
		{"development", " Development ", "development", false},
		{"custom", " STAGING ", "staging", false},
		{"default", "", "development", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("APP_ENV", tc.appEnv)
			t.Setenv("COOKIE_SECURE", "")
			t.Setenv("COOKIE_SAMESITE", "lax")
			cfg := Load()
			if cfg.Environment != tc.want || cfg.IsProduction() != tc.production || cfg.CookieSecure != tc.production {
				t.Fatalf("environment=%q production=%v secure cookie=%v", cfg.Environment, cfg.IsProduction(), cfg.CookieSecure)
			}
		})
	}
}

func TestStorageProvisioning(t *testing.T) {
	for _, tc := range []struct {
		name, buckets, replace   string
		wantBuckets, wantReplace bool
	}{
		{"defaults", "", "", false, false},
		{"enable provisioning", "true", "false", true, false},
		{"allow replacement", "true", "true", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("STORAGE_PROVISION_BUCKETS", tc.buckets)
			t.Setenv("STORAGE_PROVISION_REPLACE_POLICY", tc.replace)
			cfg := Load().Storage
			if cfg.ProvisionBuckets != tc.wantBuckets || cfg.ProvisionReplacePolicy != tc.wantReplace {
				t.Errorf("provision buckets = %t, replace policy = %t; want %t, %t",
					cfg.ProvisionBuckets, cfg.ProvisionReplacePolicy, tc.wantBuckets, tc.wantReplace)
			}
		})
	}
}
