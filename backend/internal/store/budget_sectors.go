package store

const revisedBudget2026Source = "https://financedept.tn.gov.in/en/my-documents/2020/07/CITIZEN-BUDGET-2026-27-ENGLISH.pdf"

// SectorAllocation is an official major-sector total published in the annual
// Citizen's Guide. It is deliberately separate from department Demands for
// Grants: a sector may span several departments and the guide does not publish
// the department split.
type SectorAllocation struct {
	Sector     string  `json:"sector"`
	Allocation float64 `json:"allocation"`
	SourceURL  string  `json:"sourceUrl"`
}

// officialSectorAllocations returns the major-sector figures published in the
// Revised Budget 2026-27. The values include revenue expenditure, capital
// expenditure and loan disbursals, exactly as defined by the source.
func officialSectorAllocations(fy string) []SectorAllocation {
	if fy != "2026-27" {
		return []SectorAllocation{}
	}
	rows := []struct {
		sector string
		value  float64
	}{
		{"Education", 52920},
		{"Rural Development", 39609},
		{"Urban Development", 38715},
		{"Health", 23357},
		{"Food & Co-operation", 22859},
		{"Highways", 21524},
		{"Energy", 15828},
		{"Police", 14552},
		{"Transport", 13561},
		{"Social Welfare", 9819},
		{"Water Resources", 9264},
		{"Industries and MSME", 6556},
		{"Social Justice", 3938},
	}
	out := make([]SectorAllocation, 0, len(rows))
	for _, r := range rows {
		out = append(out, SectorAllocation{Sector: r.sector, Allocation: r.value, SourceURL: revisedBudget2026Source})
	}
	return out
}

// departmentSector maps a department slug to the TN budget sector it belongs
// to. Sectors follow the presentation used in the TN Demands for Grants /
// budget statement. Any slug that cannot be confidently placed falls back to
// "General & Fiscal Services".
func departmentSector(slug string) string {
	switch slug {
	// Education
	case "school-education", "higher-education", "tamil-development":
		return "Education"

	// Health & Family Welfare
	case "health":
		return "Health & Family Welfare"

	// Social Welfare & Nutrition
	case "social-welfare", "differently-abled", "social-justice", "social-reforms":
		return "Social Welfare & Nutrition"

	// Welfare of SC/ST/BC & Minorities
	case "adi-dravidar", "bc-mbc":
		return "Welfare of SC/ST/BC & Minorities"

	// Agriculture & Allied
	case "agriculture", "animal-husbandry", "fisheries":
		return "Agriculture & Allied"

	// Environment & Forests
	case "environment-forests", "natural-resources":
		return "Environment & Forests"

	// Rural Development
	case "rural-development":
		return "Rural Development"

	// Urban Development & Housing
	case "municipal-admin", "housing-urban":
		return "Urban Development & Housing"

	// Energy
	case "energy":
		return "Energy"

	// Transport
	case "transport":
		return "Transport"

	// Roads & Highways
	case "highways":
		return "Roads & Highways"

	// Irrigation & Water Resources
	case "water-resources", "public-works":
		return "Irrigation & Water Resources"

	// Industries & Commerce
	case "industries", "msme", "handlooms", "it":
		return "Industries & Commerce"

	// Food & Public Distribution
	case "cooperation-food":
		return "Food & Public Distribution"

	// Labour & Welfare
	case "labour":
		return "Labour & Welfare"

	// Home & Public Order
	case "home", "law":
		return "Home & Public Order"

	// Art, Culture & Tourism
	case "tourism-culture", "hr-ce":
		return "Art, Culture & Tourism"

	// Youth & Sports
	case "youth-sports":
		return "Youth & Sports"

	// General & Fiscal Services (finance, revenue, planning, legislative, etc.)
	case "finance", "revenue-disaster-management", "planning", "commercial-taxes",
		"legislative-assembly", "special-programme", "mudhalvarin-mugavari",
		"hr-management", "public":
		return "General & Fiscal Services"

	default:
		return "General & Fiscal Services"
	}
}
