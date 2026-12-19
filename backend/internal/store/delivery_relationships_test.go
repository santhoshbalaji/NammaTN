package store

import (
	"strings"
	"testing"
)

func TestValidateDeliveryRelationshipInput(t *testing.T) {
	valid := DeliveryRecordRelationshipInput{
		FiscalYear: "2026-27", SourceType: "budget_announcement", SourceID: "A-006",
		TargetType: "scheme", TargetID: "providing-laptops-to-college-students", RelationshipType: "funds",
		Confidence: "high", MatchBasis: "Same target and amount",
		SourceURL: "https://financedept.tn.gov.in/budget.pdf", ReviewedBy: "NammaTN editorial review",
	}
	if err := ValidateDeliveryRelationshipInput(valid); err != nil {
		t.Fatalf("valid relationship rejected: %v", err)
	}

	tests := []struct {
		name   string
		mutate func(*DeliveryRecordRelationshipInput)
	}{
		{"missing year", func(in *DeliveryRecordRelationshipInput) { in.FiscalYear = "" }},
		{"invalid source type", func(in *DeliveryRecordRelationshipInput) { in.SourceType = "announcement" }},
		{"self relationship", func(in *DeliveryRecordRelationshipInput) { in.TargetType, in.TargetID = in.SourceType, in.SourceID }},
		{"invalid relationship", func(in *DeliveryRecordRelationshipInput) { in.RelationshipType = "duplicates" }},
		{"invalid confidence", func(in *DeliveryRecordRelationshipInput) { in.Confidence = "low" }},
		{"missing match basis", func(in *DeliveryRecordRelationshipInput) { in.MatchBasis = "" }},
		{"non-url source", func(in *DeliveryRecordRelationshipInput) { in.SourceURL = "Budget speech" }},
		{"missing reviewer", func(in *DeliveryRecordRelationshipInput) { in.ReviewedBy = "" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := valid
			tt.mutate(&in)
			if err := ValidateDeliveryRelationshipInput(in); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestNormalizeDeliveryRelationshipInput(t *testing.T) {
	in := NormalizeDeliveryRelationshipInput(DeliveryRecordRelationshipInput{
		FiscalYear: " 2026-27 ", SourceType: " BUDGET_ANNOUNCEMENT ", SourceID: " A-006 ",
		TargetType: " SCHEME ", TargetID: " laptop-scheme ", RelationshipType: " FUNDS ",
		Confidence: " HIGH ", MatchBasis: " Same programme ",
		SourceURL: " https://example.test/source ", ReviewedBy: " Editorial desk ",
	})
	if in.SourceType != "budget_announcement" || in.TargetType != "scheme" || in.RelationshipType != "funds" || in.Confidence != "high" {
		t.Fatalf("enum values were not normalized: %#v", in)
	}
	if in.SourceID != "A-006" || in.TargetID != "laptop-scheme" || in.ReviewedBy != "Editorial desk" {
		t.Fatalf("identifiers were not trimmed: %#v", in)
	}
}

func TestCuratedDeliveryRelationshipSeeds(t *testing.T) {
	if got, want := len(curatedDeliveryRelationshipSeeds), 21; got != want {
		t.Fatalf("curated relationship count = %d, want %d", got, want)
	}
	seen := map[string]bool{}
	officialSchemeSlugs := make(map[string]bool, len(citizenBudget2026SchemeAmounts))
	for name := range citizenBudget2026SchemeAmounts {
		officialSchemeSlugs[toKebabCase(name)] = true
	}
	funds := 0
	for _, raw := range curatedDeliveryRelationshipSeeds {
		in := NormalizeDeliveryRelationshipInput(raw)
		if err := ValidateDeliveryRelationshipInput(in); err != nil {
			t.Fatalf("invalid curated relationship %s/%s -> %s/%s: %v", in.SourceType, in.SourceID, in.TargetType, in.TargetID, err)
		}
		key := in.FiscalYear + "|" + in.SourceType + "|" + in.SourceID + "|" + in.TargetType + "|" + in.TargetID + "|" + in.RelationshipType
		if seen[key] {
			t.Fatalf("duplicate curated relationship: %s", key)
		}
		seen[key] = true
		if in.RelationshipType == "implements" {
			t.Fatalf("curated relationship overclaims implementation: %s", key)
		}
		for _, endpoint := range []struct{ recordType, recordID string }{{in.SourceType, in.SourceID}, {in.TargetType, in.TargetID}} {
			if endpoint.recordType == "scheme" && !officialSchemeSlugs[endpoint.recordID] {
				t.Fatalf("curated relationship references a scheme outside the official register: %s", endpoint.recordID)
			}
		}
		if in.RelationshipType == "funds" {
			funds++
			if !strings.Contains(strings.ToLower(in.Note), "not") {
				t.Fatalf("funding relationship must explain non-additivity: %s", key)
			}
		}
	}
	if funds != 7 {
		t.Fatalf("funding relationship count = %d, want 7", funds)
	}
}
