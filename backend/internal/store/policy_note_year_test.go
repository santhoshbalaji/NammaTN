package store

import (
	"strings"
	"testing"
)

func TestPolicyNotesForYear(t *testing.T) {
	table := func(dept, code, year, title string) PolicyNoteTable {
		return PolicyNoteTable{PolicyNoteCandidate: PolicyNoteCandidate{
			DepartmentSlug: dept, NoteYear: year, Title: title,
			NoteURL: "https://cms.tn.gov.in/cms_migrated/document/docfiles/" + code + "_e_pn_" + strings.ReplaceAll(year, "-", "_") + ".pdf",
		}}
	}
	all := []PolicyNoteTable{
		table("adi-dravidar", "adtw", "2025-26", "tribal-25"), // not tabled again in 2026-27
		table("adi-dravidar", "sj", "2026-27", "social-26"),
		table("police", "police", "2025-26", "police-25"),
		table("police", "police", "2026-27", "police-26"),
		table("police", "police", "2027-28", "police-27"),
	}
	for fy, want := range map[string]string{
		"2025-26": "tribal-25 police-25",
		"2026-27": "tribal-25 social-26 police-26",
		"2027-28": "social-26 police-27", // two-year-old notes drop out
		"2029-30": "",
		"junk":    "",
	} {
		var got []string
		for _, p := range policyNotesForYear(all, fy) {
			got = append(got, p.Title)
		}
		if strings.Join(got, " ") != want {
			t.Errorf("%s: got %q, want %q", fy, strings.Join(got, " "), want)
		}
	}
}
