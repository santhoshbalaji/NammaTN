package handler

import (
	"context"
	"html"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// The Directorate of Medical Education & Research publishes its government medical
// colleges and their teaching / general hospitals as bilingual HTML tables. This
// is the authoritative, government-scoped source for those facilities (unlike the
// private-skewed, mostly-empty data.gov.in directory), so we scrape it directly —
// mirroring the police / directory sync handlers.
const dmeDirectoryURL = "https://tnhealth.tn.gov.in/tngovin/dme/dme.php"

var (
	reHTMLTable  = regexp.MustCompile(`(?is)<table.*?</table>`)
	reHTMLRow    = regexp.MustCompile(`(?is)<tr[^>]*>(.*?)</tr>`)
	reHTMLCell   = regexp.MustCompile(`(?is)<t[dh][^>]*>(.*?)</t[dh]>`)
	reHTMLTag    = regexp.MustCompile(`(?s)<[^>]+>`)
	reHTMLNoise  = regexp.MustCompile(`(?is)<script.*?</script>|<style.*?</style>`)
	reWhitespace = regexp.MustCompile(`\s+`)
	reTamil      = regexp.MustCompile(`[\x{0B80}-\x{0BFF}]`) // Tamil Unicode block
)

// hospitalDistrictAlias maps a NormalizeName(scraped place) that store.NormalizeName
// does NOT already reconcile, to the NormalizeName(canonical district). The shared
// normalizer handles most Tamil↔English variants (Kanyakumari↔Kanniyakumari,
// Tiruvarur↔Thiruvarur, …); this covers the remainder the DME page uses plus a few
// sub-localities named instead of the district.
var hospitalDistrictAlias = map[string]string{
	"SIVAGANGAI":      "SIVAGANGA",
	"PUDUKOTTAI":      "PUDUKKOTTAI",
	"THIRUVANNAMALAI": "TIRUVANNAMALAI",
	"NAGERCOIL":       "KANNIYAKUMARI",
	"NAGARCOIL":       "KANNIYAKUMARI",
	"KOTTAR":          "KANNIYAKUMARI",
	"PALAYAMKOTTAI":   "TIRUNELVELI",
	"OMANDURAR":       "CHENNAI", // Multi-Super Speciality Hospital, Omandurar Estate
	"TAMBARAM":        "CHENGALPATTU",
	"TANJORE":         "THANJAVUR",
	"TANJAVUR":        "THANJAVUR",
}

// ImportDME scrapes the DME directory, normalizes each government medical college
// and teaching/general hospital onto the hospitals schema, resolves its district,
// and idempotently upserts it (by external_ref). Admin-only. (POST /hospitals/import)
func (h *HospitalHandler) ImportDME(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	doc, err := fetchHTMLPage(ctx, dmeDirectoryURL)
	if err != nil {
		httputil.WriteError(w, http.StatusBadGateway, "could not reach tnhealth.tn.gov.in (DME directory)")
		return
	}

	lookup, err := h.hospitals.DistrictLookup(ctx)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load districts for matching")
		return
	}

	records := buildDMERecords(doc, lookup)
	if len(records) == 0 {
		httputil.WriteError(w, http.StatusBadGateway, "no hospital rows parsed — the DME page layout may have changed")
		return
	}

	summary := store.ImportSummary{Source: "TN DME"}
	unmatched := []string{}
	for _, rec := range records {
		summary.Fetched++
		if rec.DistrictID != nil {
			summary.DistrictMatched++
		} else {
			unmatched = append(unmatched, rec.Name)
		}
		created, err := h.hospitals.UpsertImported(ctx, rec)
		if err != nil {
			summary.Skipped++
			continue
		}
		if created {
			summary.Created++
		} else {
			summary.Updated++
		}
	}
	summary.DistrictUnmatched = unmatched
	httputil.WriteJSON(w, http.StatusOK, summary)
}

// fetchHTMLPage GETs a page and returns its body as a string (same client shape as
// the police/directory syncs: short timeout, capped read, identifying UA).
func fetchHTMLPage(ctx context.Context, url string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; NammaTN/1.0)")
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// buildDMERecords parses the DME page and returns normalized, de-duplicated
// hospital records. Two table shapes are harvested: the bilingual (English +
// Tamil) teaching/general-hospital list, and the English-only medical-college
// list. De-dup is by external_ref, so a repeated source row (the page lists
// e.g. Coimbatore twice) collapses to one record.
func buildDMERecords(doc string, lookup map[string]store.DistrictRef) []store.ImportedHospital {
	tables := parseHTMLTables(doc)

	byRef := map[string]store.ImportedHospital{}
	order := []string{}

	add := func(nameEN, nameTA string) {
		if isExcludedRow(nameEN) {
			return
		}
		clean, place := splitTrailingPlace(nameEN)
		if clean == "" {
			return
		}
		d, _ := resolveDistrict(place, clean, lookup)

		ref := "dme:" + store.NormalizeName(clean)
		districtName := ""
		var districtID *int
		if d.ID != 0 {
			id := d.ID
			districtID = &id
			districtName = d.Name
			ref += ":" + store.NormalizeName(d.Name)
		}

		rec := store.ImportedHospital{
			ExternalRef:  ref,
			Name:         clean,
			NameLocal:    strings.TrimSpace(nameTA),
			HospitalType: "Medical College", // all DME-administered colleges & teaching hospitals
			DistrictID:   districtID,
			DistrictName: districtName,
			Website:      dmeDirectoryURL,
			Source:       "TN DME",
		}
		if _, seen := byRef[ref]; !seen {
			order = append(order, ref)
		}
		byRef[ref] = rec
	}

	// Bilingual teaching/general hospitals: [Sno, English, Tamil, stats…].
	// Require a Tamil cell so headers (English-only) and stray rows are skipped;
	// the table itself was already chosen by content signature.
	for _, row := range pickBilingualHospitalTable(tables) {
		if len(row) >= 3 && reTamil.MatchString(row[2]) {
			add(row[1], row[2])
		}
	}
	// Government medical colleges: [Sno, "Govt … Medical College, City"].
	for _, row := range pickMedicalCollegeTable(tables) {
		if len(row) >= 2 {
			add(row[1], "")
		}
	}

	out := make([]store.ImportedHospital, 0, len(order))
	for _, ref := range order {
		out = append(out, byRef[ref])
	}
	return out
}

// ---- HTML table parsing (regex; the repo has no DOM-parser dependency) -------

func parseHTMLTables(doc string) [][][]string {
	doc = reHTMLNoise.ReplaceAllString(doc, "")
	var tables [][][]string
	for _, tbl := range reHTMLTable.FindAllString(doc, -1) {
		var rows [][]string
		for _, rm := range reHTMLRow.FindAllStringSubmatch(tbl, -1) {
			var cells []string
			nonEmpty := false
			for _, cm := range reHTMLCell.FindAllStringSubmatch(rm[1], -1) {
				c := cellText(cm[1])
				if c != "" {
					nonEmpty = true
				}
				cells = append(cells, c)
			}
			if nonEmpty {
				rows = append(rows, cells)
			}
		}
		if len(rows) > 0 {
			tables = append(tables, rows)
		}
	}
	return tables
}

func cellText(raw string) string {
	s := reHTMLTag.ReplaceAllString(raw, " ")
	s = html.UnescapeString(s)
	s = reWhitespace.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

// pickBilingualHospitalTable returns the table with the most rows that carry both
// a Tamil cell and a hospital/college name — i.e. the bilingual facilities table.
// Selecting by content (not a fixed index) keeps the scraper resilient to the page
// adding or reordering tables; a real layout change drops the score to 0.
func pickBilingualHospitalTable(tables [][][]string) [][]string {
	best, bestScore := [][]string(nil), 4 // require a clear winner
	for _, rows := range tables {
		score := 0
		for _, cells := range rows {
			if len(cells) >= 3 && rowHasTamil(cells) && isHealthName(strings.Join(cells, " ")) {
				score++
			}
		}
		if score > bestScore {
			best, bestScore = rows, score
		}
	}
	return best
}

func pickMedicalCollegeTable(tables [][][]string) [][]string {
	best, bestScore := [][]string(nil), 4
	for _, rows := range tables {
		score := 0
		for _, cells := range rows {
			if len(cells) == 2 && !rowHasTamil(cells) &&
				strings.Contains(strings.ToLower(cells[1]), "medical college") {
				score++
			}
		}
		if score > bestScore {
			best, bestScore = rows, score
		}
	}
	return best
}

func rowHasTamil(cells []string) bool {
	for _, c := range cells {
		if reTamil.MatchString(c) {
			return true
		}
	}
	return false
}

// ---- Normalization helpers ---------------------------------------------------

func isHealthName(s string) bool {
	l := strings.ToLower(s)
	return strings.Contains(l, "hospital") || strings.Contains(l, "medical college")
}

// isExcludedRow rejects totals, headers, dispensaries and obvious non-facility
// rows. It is intentionally permissive on the facility name itself: the DME page
// abbreviates heavily ("Hl" for Hospital, "Medl" for Medical), and the row's table
// was already chosen by content signature, so a hospital-keyword filter here would
// wrongly drop real rows like "Govt. Raja Mirasdar Hl".
func isExcludedRow(name string) bool {
	l := strings.ToLower(strings.TrimSpace(name))
	if l == "" || l == "total" || strings.HasPrefix(l, "name of") {
		return true
	}
	if strings.Contains(l, "dispensar") { // dispensaries are not hospitals
		return true
	}
	// must contain at least one letter and be more than a stray token
	if len(l) < 5 || !strings.ContainsFunc(l, func(r rune) bool { return r >= 'a' && r <= 'z' }) {
		return true
	}
	return false
}

// splitTrailingPlace separates a trailing city/place token from a facility name:
//
//	"Govt Madras Medical College - Chennai"   -> ("Govt Madras Medical College", "Chennai")
//	"Rajiv Gandhi Govt General Hospital, …"   -> (…, "Chennai")
//	"Govt. Chengalpattu Medical College Hosp" -> (same, "")  // no trailing place
func splitTrailingPlace(name string) (clean, place string) {
	parts := strings.FieldsFunc(name, func(r rune) bool { return r == ',' || r == '-' })
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	if len(parts) >= 2 {
		place = parts[len(parts)-1]
		clean = strings.Join(parts[:len(parts)-1], ", ")
		return strings.TrimSpace(clean), place
	}
	return strings.TrimSpace(name), ""
}

// resolveDistrict matches a scraped place (then, failing that, the whole facility
// name) to a districts row, reusing store.NormalizeName + the alias table.
func resolveDistrict(place, fullName string, lookup map[string]store.DistrictRef) (store.DistrictRef, string) {
	if place != "" {
		k := store.NormalizeName(place)
		if d, ok := lookup[k]; ok {
			return d, "matched"
		}
		if canon, ok := hospitalDistrictAlias[k]; ok {
			if d, ok := lookup[canon]; ok {
				return d, "alias"
			}
		}
	}
	// Fall back to scanning the whole name for any district token (handles names
	// like "Govt. Chengalpattu Medical College Hospital" with no trailing place).
	full := store.NormalizeName(fullName)
	for k, d := range lookup {
		if len(k) >= 4 && containsWord(full, k) {
			return d, "name-scan"
		}
	}
	for alias, canon := range hospitalDistrictAlias {
		if len(alias) >= 4 && containsWord(full, alias) {
			if d, ok := lookup[canon]; ok {
				return d, "alias-scan"
			}
		}
	}
	return store.DistrictRef{}, "unmatched"
}

// containsWord reports whether word appears as a whole space-delimited token in
// haystack. Both are expected to be NormalizeName output (upper-case, punctuation
// stripped, space-separated).
func containsWord(haystack, word string) bool {
	return strings.Contains(" "+haystack+" ", " "+word+" ")
}
