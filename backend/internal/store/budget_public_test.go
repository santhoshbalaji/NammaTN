package store

import "testing"

func TestPublicDepartmentBudgetHidesUnsourcedReviewerActuals(t *testing.T) {
	revised := 450.0
	asOf := "2026-06-30"
	d := DepartmentBudget{
		Allocated:               100,
		RevisedEstimate:         &revised,
		SpentToDate:             300,
		TotalIncome:             200,
		TotalBorrowed:           40,
		TotalRepaid:             10,
		OpeningDebt:             90,
		NetBorrowing:            30,
		ClosingDebt:             120,
		Utilisation:             300,
		AsOfDate:                &asOf,
		ActualsEvidenceStatus:   "evidence_missing",
		ActualsNote:             "reviewer draft",
		ActualsUpdatedByName:    "Reviewer",
		SourceLinkedSpentToDate: 0,
		SourceLinkedIncome:      0,
		SourceLinkedBorrowed:    0,
		SourceLinkedRepaid:      0,
		Quarters:                []QuarterEntry{{Quarter: 1, Income: 200, Expenditure: 300, DebtRaised: 40, DebtRepaid: 10, Note: "draft"}},
	}

	public := PublicDepartmentBudget(d)
	if public.SpentToDate != 0 || public.TotalIncome != 0 || public.TotalBorrowed != 0 || public.TotalRepaid != 0 || public.Utilisation != 0 {
		t.Fatalf("unsourced actuals leaked into public projection: %+v", public)
	}
	if public.OpeningDebt != 0 || public.NetBorrowing != 0 || public.ClosingDebt != 0 {
		t.Fatalf("unsourced debt balance leaked into public projection: %+v", public)
	}
	if public.RevisedEstimate != nil || public.AsOfDate != nil || public.ActualsNote != "" || public.ActualsUpdatedByName != "" {
		t.Fatalf("unsourced actuals metadata leaked into public projection: %+v", public)
	}
	if len(public.Quarters) != 0 || public.ActualsEvidenceStatus != "evidence_missing" {
		t.Fatalf("public projection should retain status but remove unsourced quarters: %+v", public)
	}
}

func TestPublicDepartmentBudgetPublishesOnlySourceLinkedValues(t *testing.T) {
	d := DepartmentBudget{
		Allocated:               200,
		SpentToDate:             180,
		TotalIncome:             80,
		TotalBorrowed:           50,
		TotalRepaid:             5,
		SourceLinkedSpentToDate: 60,
		SourceLinkedIncome:      40,
		SourceLinkedBorrowed:    20,
		SourceLinkedRepaid:      5,
		ActualsEvidenceStatus:   "mixed",
		Quarters: []QuarterEntry{
			{Quarter: 1, Expenditure: 60, DebtRaised: 20, DebtRepaid: 5, SourceURL: "https://example.gov.in/q1.pdf", OutstandingDebt: 115},
			{Quarter: 2, Expenditure: 120},
		},
	}

	public := PublicDepartmentBudget(d)
	if public.SpentToDate != 60 || public.TotalIncome != 40 || public.TotalBorrowed != 20 || public.TotalRepaid != 5 || public.NetBorrowing != 15 {
		t.Fatalf("public projection did not use source-linked values: %+v", public)
	}
	if public.Utilisation != 30 {
		t.Fatalf("public utilisation = %.1f, want 30", public.Utilisation)
	}
	if len(public.Quarters) != 1 || public.Quarters[0].Quarter != 1 || public.Quarters[0].OutstandingDebt != 0 {
		t.Fatalf("public quarters were not evidence-filtered: %+v", public.Quarters)
	}
}
