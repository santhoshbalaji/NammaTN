package config

import "testing"

func TestProductFeedbackDefaultsOffAndCanBeEnabled(t *testing.T) {
	t.Setenv("APP_FEATURE_FLAGS", "")
	if defaultFeatureFlags()["productFeedback"] {
		t.Fatal("productFeedback must fail closed by default")
	}
	t.Setenv("APP_FEATURE_FLAGS", `{"productFeedback":true}`)
	if !loadFeatureFlags()["productFeedback"] {
		t.Fatal("APP_FEATURE_FLAGS did not enable productFeedback")
	}
}
