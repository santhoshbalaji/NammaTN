// Package policedata holds classification helpers for Tamil Nadu Police data
// synced from the official citizen portal (police.tn.gov.in). It maps free-text
// designations to a seniority order and classifies organisation names into
// office types — no database or network dependencies, so it is easily testable.
package policedata

import "strings"

// RankOrder returns a seniority rank for a designation (1 = most senior).
// Used to sort officers command-first and to decide is_command / is_ips.
func RankOrder(designation string) int {
	if a, ok := shortRank(designation); ok {
		return a.order
	}
	d := strings.ToUpper(designation)
	switch {
	case strings.Contains(d, "ASSISTANT INSPECTOR GENERAL"):
		return 7 // AIG: an SP-rank post
	case strings.Contains(d, "DIRECTOR GENERAL") && strings.Contains(d, "ADDITIONAL"):
		return 2 // ADGP
	case strings.Contains(d, "DIRECTOR GENERAL"):
		return 1 // DGP
	case strings.Contains(d, "DEPUTY INSPECTOR GENERAL"):
		return 4 // DIG (before IGP: "DEPUTY INSPECTOR GENERAL" contains "INSPECTOR GENERAL")
	case strings.Contains(d, "INSPECTOR GENERAL"):
		return 3 // IGP
	case strings.Contains(d, "COMMISSIONER") && strings.Contains(d, "ADDITIONAL"):
		return 6 // Addl Commissioner
	case strings.Contains(d, "COMMISSIONER") && !strings.Contains(d, "ASSISTANT") && !strings.Contains(d, "DEPUTY"):
		return 5 // Commissioner of Police
	case strings.Contains(d, "SUPERINTENDENT") && strings.Contains(d, "ADDITIONAL"):
		return 8 // Addl SP
	case strings.Contains(d, "SUPERINTENDENT") && strings.Contains(d, "ASSISTANT"):
		return 9 // ASP (IPS probationer)
	case strings.Contains(d, "SUPERINTENDENT") && strings.Contains(d, "DEPUTY"):
		return 11 // DSP
	case strings.Contains(d, "SUPERINTENDENT"):
		return 7 // SP
	case strings.Contains(d, "DEPUTY COMMISSIONER"):
		return 10 // DCP
	case strings.Contains(d, "ASSISTANT COMMISSIONER"):
		return 12 // ACP
	case strings.Contains(d, "CIRCLE INSPECTOR"):
		return 13
	case strings.Contains(d, "INSPECTOR"):
		return 14
	case strings.Contains(d, "SUB INSPECTOR") && strings.Contains(d, "SPECIAL"):
		return 16 // SSI
	case strings.Contains(d, "SUB INSPECTOR"):
		return 15 // SI
	case strings.Contains(d, "HEAD CONSTABLE"):
		return 17
	case strings.Contains(d, "CONSTABLE"):
		return 18
	default:
		return 99
	}
}

type rank struct {
	abbr  string
	order int
}

// shortRanks are the abbreviations the public Contact Us pages of wings and
// Police Headquarters open a post with ("ADGP Operations", "DIGP Vellore",
// "SP NIB", "Commandant, V Battalion"). AIG and Commandant are SP-rank posts.
var shortRanks = map[string]rank{
	"DGP": {"DGP", 1}, "ADGP": {"ADGP", 2}, "IGP": {"IGP", 3}, "DIG": {"DIG", 4}, "DIGP": {"DIG", 4},
	"COP": {"CP", 5}, "AIG": {"AIG", 7}, "AIGP": {"AIG", 7}, "SP": {"SP", 7}, "COMMANDANT": {"Commandant", 7},
	"ADSP": {"Addl. SP", 8}, "DCP": {"DCP", 10}, "DC": {"DCP", 10}, "DSP": {"DSP", 11}, "ACP": {"ACP", 12},
}

// shortRank reads the rank from a designation worded with an abbreviation.
// "SIC" (Special Investigation Cell) may precede it, and "Addl"/"Assistant"
// qualify it. ok is false for designations written out in full.
func shortRank(designation string) (rank, bool) {
	f := strings.FieldsFunc(strings.ToUpper(designation), func(r rune) bool { return r < 'A' || r > 'Z' })
	if len(f) > 1 && f[0] == "SIC" {
		f = f[1:]
	}
	if len(f) == 0 {
		return rank{}, false
	}
	if len(f) > 1 {
		switch f[0] + " " + f[1] {
		case "ADDL COP":
			return rank{"Addl. CP", 6}, true
		case "ADDL SP":
			return shortRanks["ADSP"], true
		case "ASSISTANT IGP":
			return shortRanks["AIG"], true
		}
	}
	r, ok := shortRanks[f[0]]
	return r, ok
}

// IsCommand reports whether a rank holds jurisdictional charge (DSP/ACP and
// above) — these are the "officers in charge" a citizen looks for.
func IsCommand(rankOrder int) bool { return rankOrder <= 12 }

// ClassifyUnit returns "City", "District", or "Special Unit" for an organisation.
// The authoritative signal is matchedRevenueDistrict — whether the org name
// resolves to one of TN's revenue districts. A name containing "CITY" is a city
// commissionerate; a name that maps to a revenue district is a police district;
// everything else (CB-CID, GRP, squads, wings, DSP sub-offices, …) is a special
// unit. Defaulting the unknown case to "Special Unit" avoids mislabelling the
// many functional units as districts.
func ClassifyUnit(name string, matchedRevenueDistrict bool) string {
	u := strings.ToUpper(strings.TrimSpace(name))
	if strings.HasSuffix(u, " CITY") || strings.Contains(u, " CITY ") || strings.HasSuffix(u, " CITY POLICE") {
		return "City"
	}
	if matchedRevenueDistrict {
		return "District"
	}
	return "Special Unit"
}

// ParsePincode pulls the trailing 6-digit PIN code from an address, or "".
func ParsePincode(address string) string {
	digits := []rune{}
	// scan from the end for a run of 6 digits
	run := []rune{}
	for _, r := range address {
		if r >= '0' && r <= '9' {
			run = append(run, r)
			if len(run) > 6 {
				run = run[1:]
			}
		} else {
			if len(run) == 6 {
				digits = append([]rune{}, run...)
			}
			run = run[:0]
		}
	}
	if len(run) == 6 {
		digits = run
	}
	return string(digits)
}

// SortWeight orders unit types for display: districts first, then cities,
// then special units.
func SortWeight(unitType string) int {
	switch unitType {
	case "District":
		return 0
	case "City":
		return 1
	default:
		return 2
	}
}
