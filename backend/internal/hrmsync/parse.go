package hrmsync

import (
	"html"
	"regexp"
	"strconv"
	"strings"

	"nammatn/backend/internal/hrmdata"
)

// ---- generic HTML table helpers (regex-based, matching the rest of the
// codebase's tn.gov.in scrapers — see handler/directory_sync.go) ----

var (
	trRe  = regexp.MustCompile(`(?is)<tr[^>]*>(.*?)</tr>`)
	tdRe  = regexp.MustCompile(`(?is)<t[dh][^>]*>(.*?)</t[dh]>`)
	brRe  = regexp.MustCompile(`(?i)<br\s*/?>`)
	tagRe = regexp.MustCompile(`(?is)<[^>]+>`)
	wsRe  = regexp.MustCompile(`\s+`)

	yearRe       = regexp.MustCompile(`\b(19|20)\d{2}\b`)
	digitsOnlyRe = regexp.MustCompile(`^[0-9]+$`)
	// deptKeywordRe flags a cell fragment that looks like a department/office
	// NAME rather than a person's designation, used to decide whether the
	// leading clause of a "Department/Address" cell is a designation or is
	// actually the whole posting (see splitDesignationPosting).
	deptKeywordRe = regexp.MustCompile(`(?i)\b(department|directorate|commissionerate|corporation|board|office|authority|secretariat|college|university|institute|society|mission|agency|council|commission)\b`)
)

// cellLines splits one <td>/<th> inner-HTML fragment into its visually
// separate lines (a <br> is a real line break; everything else collapses to
// a single space), stripping tags and decoding entities. tn.gov.in-style
// tables routinely pack "1988<br>Punjab" or "ACS<br>Youth Welfare Dept" into
// one cell, and callers need the line boundary to split the two.
func cellLines(raw string) []string {
	s := brRe.ReplaceAllString(raw, "\n")
	s = tagRe.ReplaceAllString(s, " ")
	s = html.UnescapeString(s)
	var out []string
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(wsRe.ReplaceAllString(line, " "))
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}

// cellText joins a cell's lines back into one space-separated string.
func cellText(raw string) string {
	return strings.Join(cellLines(raw), " ")
}

// tableRows walks every <tr>...</tr> in the page and returns each row's cells
// as their RAW inner HTML (tags/entities intact), skipping rows with fewer
// than minCols cells. Raw is deliberate: some cells (e.g. "Year/Native/State")
// carry a meaningful <br> line boundary that a caller needs to see before
// deciding how to split the cell — cellText/cellLines are applied per field,
// not here (see parseYearNative vs the plain cellText calls below).
func tableRows(pageHTML string, minCols int) [][]string {
	var out [][]string
	for _, row := range trRe.FindAllStringSubmatch(pageHTML, -1) {
		cells := tdRe.FindAllStringSubmatch(row[1], -1)
		if len(cells) < minCols {
			continue
		}
		raw := make([]string, len(cells))
		for i, c := range cells {
			raw[i] = c[1]
		}
		out = append(out, raw)
	}
	return out
}

// ---- IAS/IPS/IFS "current postings" table ----
// Column layout (per docs/nrd-hrm-departmental-portals.md §3.2 / part C):
// Sl.No | Year/Native/State | Name | Department/Address | Phone/email | Date

// ParseCurrentPostings extracts officer rows from a "currentpostings.php"-
// style HTML table. service is the AIS service every row on this page belongs
// to (the source URL is per-service — IAS/IPS/IFS — so the table itself does
// not carry a service column). Each posting's department is resolved via
// ResolveDepartmentSlug; unresolved postings still come back with
// DepartmentSlug == "" (§7 — never guessed) so the caller can still upsert
// the officer record itself.
func ParseCurrentPostings(pageHTML, service string) []hrmdata.SeedOfficer {
	var out []hrmdata.SeedOfficer
	for _, cells := range tableRows(pageHTML, 4) {
		if !digitsOnlyRe.MatchString(cellText(cells[0])) {
			continue // header / non-data row (Sl.No column must be numeric)
		}
		name := cleanOfficerName(cellText(cells[2]))
		if name == "" {
			continue
		}
		batchYear, homeState := parseYearNative(cells[1])
		designation, posting := splitDesignationPosting(cellText(cells[3]))
		out = append(out, hrmdata.SeedOfficer{
			Name:           name,
			Service:        service,
			BatchYear:      batchYear,
			HomeState:      homeState,
			Designation:    designation,
			CurrentPosting: posting,
			DepartmentSlug: ResolveDepartmentSlug(posting),
		})
	}
	return out
}

// parseYearNative splits the combined "Year / Native State" cell (raw HTML,
// e.g. "1988<br>Punjab") into a 4-digit batch year and the remaining
// home-state text, using the <br> as the field boundary — cellLines
// preserves it as a separate line, unlike cellText (which would collapse
// "1988<br>Punjab" into the single string "1988 Punjab" and lose the split
// point).
func parseYearNative(raw string) (int, string) {
	year := 0
	var rest []string
	for _, line := range cellLines(raw) {
		if year == 0 {
			if m := yearRe.FindString(line); m != "" {
				if y, err := strconv.Atoi(m); err == nil {
					year = y
					remainder := strings.Trim(strings.TrimSpace(yearRe.ReplaceAllString(line, "")), "-, /")
					if remainder != "" {
						rest = append(rest, remainder)
					}
					continue
				}
			}
		}
		rest = append(rest, line)
	}
	homeState := strings.Trim(strings.Join(rest, " "), "-, /")
	return year, homeState
}

var honorificRe = regexp.MustCompile(`(?i)^\s*(?:dr|thiru|thirumathi|tmt|selvi|kumari|mr|mrs|ms|shri|smt)\.?\s+`)

// cleanOfficerName trims a scraped name cell and rejects vacancy placeholders.
func cleanOfficerName(raw string) string {
	name := strings.TrimSpace(raw)
	for {
		stripped := honorificRe.ReplaceAllString(name, "")
		if stripped == name {
			break
		}
		name = stripped
	}
	name = strings.Trim(name, " ,.")
	low := strings.ToLower(name)
	if len(name) < 2 || low == "nil" || low == "vacant" || low == "-" || low == "n/a" {
		return ""
	}
	return name
}

// splitDesignationPosting separates a combined "Department/Address" cell into
// (designation, currentPosting) where possible. The source table has no
// dedicated designation column, so this is a best-effort heuristic: if the
// text up to its first comma reads like a person's designation (short, and
// free of department/office-name keywords such as "Department" or
// "Corporation"), it is treated as the designation and the remainder as the
// posting; otherwise the whole cell is the posting and designation is left
// blank rather than guessed (§7).
func splitDesignationPosting(cell string) (designation, posting string) {
	idx := strings.Index(cell, ",")
	if idx <= 0 || idx == len(cell)-1 {
		return "", cell
	}
	lead := strings.TrimSpace(cell[:idx])
	rest := strings.TrimSpace(cell[idx+1:])
	if rest == "" || len(lead) > 60 || deptKeywordRe.MatchString(lead) {
		return "", cell
	}
	return lead, rest
}

// ---- Departmental staff-strength table ----
// Column layout (per docs/nrd-hrm-departmental-portals.md §3.2 / part C):
// Sl.No | Post | Sanctioned | In position | Vacant | Service

// ParseStaffStrength extracts cadre-strength rows from a forest-department-
// style staff-strength HTML table for one department. cadre_type is derived
// per row from the trailing "Service" column text (e.g. "Subordinate
// Service" / "State Service" / "Indian Forest Service"); Vacant is not
// stored (Sanctioned - Filled already conveys it, and storing a
// separately-scraped figure that can drift out of arithmetic sync with the
// other two would be worse than omitting it).
func ParseStaffStrength(pageHTML, departmentSlug string) []hrmdata.SeedCadreRow {
	var out []hrmdata.SeedCadreRow
	for _, cells := range tableRows(pageHTML, 6) {
		if !digitsOnlyRe.MatchString(cellText(cells[0])) {
			continue // header / non-data row
		}
		service := cellText(cells[1])
		sanctioned, sOK := parseCount(cellText(cells[2]))
		filled, fOK := parseCount(cellText(cells[3]))
		if service == "" || !sOK || !fOK {
			continue
		}
		out = append(out, hrmdata.SeedCadreRow{
			DepartmentSlug: departmentSlug,
			CadreType:      classifyCadreType(cellText(cells[5])),
			Service:        service,
			Sanctioned:     sanctioned,
			Filled:         filled,
		})
	}
	return out
}

// parseCount extracts a non-negative integer from a scraped numeric cell
// (stripping thousands separators the source sometimes includes).
func parseCount(cell string) (int, bool) {
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, cell)
	if digits == "" {
		return 0, false
	}
	n, err := strconv.Atoi(digits)
	if err != nil {
		return 0, false
	}
	return n, true
}

// classifyCadreType maps the table's free-text "Service" tier column onto the
// department_cadre_strength.cadre_type enum ('ais' | 'state' | 'subordinate').
// Defaults to 'state' when the text names neither an All-India Service nor
// explicitly says "subordinate" — the common case for a generic state-service
// cadre line.
func classifyCadreType(tier string) string {
	low := strings.ToLower(tier)
	switch {
	case strings.Contains(low, "subordinate"):
		return "subordinate"
	case strings.Contains(low, "indian") && (strings.Contains(low, "service") || strings.Contains(low, "ifs") || strings.Contains(low, "ias") || strings.Contains(low, "ips")):
		return "ais"
	case strings.Contains(low, "all india"):
		return "ais"
	default:
		return "state"
	}
}
