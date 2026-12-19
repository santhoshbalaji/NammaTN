package store

import (
	"testing"
	"time"
)

func day(s string) *time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return &t
}

// Every source the page shows has a schedule, so none is silently "ok".
func TestEnergySchedulesCoverCatalog(t *testing.T) {
	for _, cat := range [][]EnergySourceInput{EnergySourceCatalog, EnergyPeerCatalog} {
		for _, src := range cat {
			sc, ok := energySchedules[src.Key]
			if !ok {
				t.Errorf("source %s has no health schedule", src.Key)
				continue
			}
			if sc.nextCheck == nil {
				t.Errorf("source %s has no next-check rule", src.Key)
			}
		}
	}
	if !IsAutomaticEnergySource(EnergySrcGridDaily) || !IsAutomaticEnergySource(EnergySrcCEACapacity) || IsAutomaticEnergySource(EnergySrcMNRE) {
		t.Error("only the Grid-India daily and CEA capacity feeds are automatic")
	}
}

func TestAssessEnergySource(t *testing.T) {
	now := time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC)
	attempt := now.Add(-2 * time.Hour)
	cases := []struct {
		name    string
		h       EnergySourceHealth
		lastErr string
		status  string
		kind    string
	}{
		{"daily fresh", EnergySourceHealth{Key: EnergySrcGridDaily, DataAsOf: day("2026-11-26"), Values: 400, LastAttemptAt: &attempt}, "", EnergyHealthOK, ""},
		{"daily behind", EnergySourceHealth{Key: EnergySrcGridDaily, DataAsOf: day("2026-11-20"), Values: 400}, "", EnergyHealthLate, ""},
		{"daily failing", EnergySourceHealth{Key: EnergySrcGridDaily, DataAsOf: day("2026-11-26"), Values: 400},
			`Post "https://webapi.grid-india.in/api/v1/file": context deadline exceeded (Client.Timeout exceeded while awaiting headers)`, EnergyHealthFailing, EnergyErrTimeout},
		// October is out by 25 November.
		{"capacity current", EnergySourceHealth{Key: EnergySrcCEACapacity, DataAsOf: day("2026-10-31"), Values: 90}, "", EnergyHealthOK, ""},
		{"capacity behind", EnergySourceHealth{Key: EnergySrcCEACapacity, DataAsOf: day("2026-09-30"), Values: 90}, "", EnergyHealthLate, ""},
		{"capacity not published", EnergySourceHealth{Key: EnergySrcCEACapacity, DataAsOf: day("2026-10-31"), Values: 90},
			"no CEA capacity table found for the last three months", EnergyHealthFailing, EnergyErrNotPublished},
		{"capacity layout", EnergySourceHealth{Key: EnergySrcCEACapacity, DataAsOf: day("2026-10-31"), Values: 90},
			"capacity for Nov 2026: Kerala missing from the CEA tables", EnergyHealthFailing, EnergyErrLayout},
		// Reviewed monthly: October in place; November due from 25 December.
		{"mnre current", EnergySourceHealth{Key: EnergySrcMNRE, DataAsOf: day("2026-10-31"), Values: 9}, "", EnergyHealthOK, ""},
		{"mnre due", EnergySourceHealth{Key: EnergySrcMNRE, DataAsOf: day("2026-09-30"), Values: 9}, "", EnergyHealthDue, ""},
		// Reviewed annual: 2023-24 figures → look for 2024-25 from 31 Mar 2026.
		{"annual due", EnergySourceHealth{Key: EnergySrcSupplyHours, DataAsOf: day("2024-03-31"), Values: 18}, "", EnergyHealthDue, ""},
		{"annual current", EnergySourceHealth{Key: EnergySrcPFC, DataAsOf: day("2025-03-31"), Values: 12}, "", EnergyHealthOK, ""},
		// The rating stores no dated rows; its year is fixed in the schedule.
		{"rating fallback", EnergySourceHealth{Key: EnergySrcRating}, "", EnergyHealthOK, ""},
		{"empty", EnergySourceHealth{Key: EnergySrcGridDaily}, "", EnergyHealthNoData, ""},
	}
	for _, c := range cases {
		h := c.h
		assessEnergySource(&h, c.lastErr, now)
		if h.Status != c.status || h.ErrorKind != c.kind {
			t.Errorf("%s: got %s/%q, want %s/%q", c.name, h.Status, h.ErrorKind, c.status, c.kind)
		}
	}

	// Dates shown to staff.
	h := EnergySourceHealth{Key: EnergySrcMNRE, DataAsOf: day("2026-10-31")}
	assessEnergySource(&h, "", now)
	if h.NextCheck == nil || h.NextCheck.Format("2006-01-02") != "2026-12-25" {
		t.Errorf("mnre next check = %v, want 2026-12-25", h.NextCheck)
	}
	d := EnergySourceHealth{Key: EnergySrcGridDaily, DataAsOf: day("2026-11-26"), LastAttemptAt: &attempt}
	assessEnergySource(&d, "", now)
	if d.NextRefreshAt == nil || !d.NextRefreshAt.Equal(attempt.Add(6*time.Hour)) {
		t.Errorf("daily next refresh = %v", d.NextRefreshAt)
	}
	before := EnergySourceHealth{Key: EnergySrcCEACapacity}
	assessEnergySource(&before, "", time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC))
	if before.ExpectedAsOf.Format("2006-01-02") != "2026-09-30" {
		t.Errorf("before the 25th the month before last is expected, got %v", before.ExpectedAsOf)
	}
}

func TestClassifyEnergySyncError(t *testing.T) {
	cases := map[string]string{
		"":                                    "",
		"https://npp.gov.in/x.pdf: not a PDF": EnergyErrNotReport,
		"https://npp.gov.in/x.pdf: 404 Not Found":                               EnergyErrNotPublished,
		"grid-india file list: 503 Service Unavailable":                         EnergyErrSiteError,
		`Get "https://npp.gov.in/x": dial tcp: lookup npp.gov.in: no such host`: EnergyErrUnreachable,
		"capacity for Oct 2026: All India total missing":                        EnergyErrLayout,
		"something new": EnergyErrOther,
	}
	for in, want := range cases {
		if got := ClassifyEnergySyncError(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

func TestSortEnergyHealth(t *testing.T) {
	rows := []EnergySourceHealth{
		{Name: "B", Status: EnergyHealthOK},
		{Name: "A", Status: EnergyHealthDue},
		{Name: "C", Status: EnergyHealthOK, Automatic: true},
		{Name: "D", Status: EnergyHealthFailing, Automatic: true},
	}
	sortEnergyHealth(rows)
	got := rows[0].Name + rows[1].Name + rows[2].Name + rows[3].Name
	if got != "DACB" {
		t.Errorf("order = %s, want DACB", got)
	}
}
