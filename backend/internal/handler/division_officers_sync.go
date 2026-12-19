package handler

import (
	"context"
	"net/http"
	"regexp"
	"strings"
	"sync"

	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/livecontacts"
	"nammatn/backend/internal/store"
)

// District NIC sites (S3WaaS) publish a revenue page with an officer table:
// Profile | Name | Designation | Email | Phone | Fax | Address — including the
// Sub-Collector / Revenue Divisional Officer of each division, with their name.
var (
	revTableRe   = regexp.MustCompile(`(?is)<table.*?</table>`)
	revRowRe     = regexp.MustCompile(`(?is)<tr.*?</tr>`)
	revCellRe    = regexp.MustCompile(`(?is)<t[dh][^>]*>(.*?)</t[dh]>`)
	subColRe     = regexp.MustCompile(`(?i)sub[ -]?collector|revenue divisional officer`)
	nonAlnumRe   = regexp.MustCompile(`[^a-z0-9]+`)
	divStripWord = regexp.MustCompile(`(?i)\b(revenue|divisional|division|sub|collector|officer|rdo|office|o/o|of|the)\b`)
)

// candidate revenue-page paths on a district NIC site (tried in order).
var revenuePaths = []string{
	"/divisions/revenue/",
	"/revenue/",
	"/revenue-administration/",
	"/department/revenue/",
}

func (h *DirectoryHandler) ListDivisionOfficers(w http.ResponseWriter, r *http.Request) {
	items, err := h.directory.ListDivisionOfficers(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load division officers")
		return
	}
	if items == nil {
		items = []store.DivisionOfficer{}
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

// SyncRevenueOfficials refreshes District Collectors and best-effort scrapes
// Sub-Collectors / RDOs per division from district NIC sites.
func (h *DirectoryHandler) SyncRevenueOfficials(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	summary := map[string]any{}

	if cols, err := h.fetchCollectors(ctx); err == nil && len(cols) > 0 {
		if n, e := h.directory.ReplaceCollectors(ctx, cols); e == nil {
			summary["collectors"] = n
		}
	}

	officers := h.fetchDivisionOfficers(ctx)
	if n, err := h.directory.ReplaceDivisionOfficers(ctx, officers); err == nil {
		summary["divisionOfficers"] = n
	} else {
		httputil.WriteError(w, http.StatusInternalServerError, "could not store division officers")
		return
	}

	if len(summary) == 0 {
		httputil.WriteError(w, http.StatusBadGateway, "could not fetch revenue officials")
		return
	}
	// Fold the freshly-synced collectors / RDOs into the AIS roster + post mappings.
	h.reconcileAIS(ctx, summary)
	httputil.WriteJSON(w, http.StatusOK, summary)
}

func (h *DirectoryHandler) fetchDivisionOfficers(ctx context.Context) []store.DivisionOfficerInput {
	divisions, err := h.directory.DivisionsForSync(ctx)
	if err != nil || len(divisions) == 0 {
		return nil
	}
	// Group divisions by district.
	type dist struct {
		name      string
		divisions []store.DivisionForSync
	}
	byDistrict := map[int]*dist{}
	var order []int
	for _, d := range divisions {
		if byDistrict[d.DistrictID] == nil {
			byDistrict[d.DistrictID] = &dist{name: d.DistrictName}
			order = append(order, d.DistrictID)
		}
		byDistrict[d.DistrictID].divisions = append(byDistrict[d.DistrictID].divisions, d)
	}

	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 8)
	out := make([]store.DivisionOfficerInput, 0)

	for _, id := range order {
		d := byDistrict[id]
		wg.Add(1)
		sem <- struct{}{}
		go func(d *dist) {
			defer wg.Done()
			defer func() { <-sem }()
			page, url := h.fetchDistrictRevenuePage(ctx, d.name)
			if page == "" {
				return
			}
			found := parseDivisionOfficers(page, d.divisions, url)
			if len(found) > 0 {
				mu.Lock()
				out = append(out, found...)
				mu.Unlock()
			}
		}(d)
	}
	wg.Wait()
	return out
}

// fetchDistrictRevenuePage tries candidate revenue URLs on the district's NIC site,
// returning the first page that contains an officer table (and its URL).
func (h *DirectoryHandler) fetchDistrictRevenuePage(ctx context.Context, districtName string) (string, string) {
	slug := districtSlug(districtName)
	if slug == "" {
		return "", ""
	}
	base := "https://" + slug + ".nic.in"
	for _, p := range revenuePaths {
		url := base + p
		page, err := fetchPage(ctx, url)
		if err != nil || page == "" {
			continue
		}
		if strings.Contains(strings.ToLower(page), "designation") && subColRe.MatchString(page) {
			return page, url
		}
	}
	return "", ""
}

func districtSlug(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	s = strings.TrimPrefix(s, "the ")
	s = nonAlnumRe.ReplaceAllString(s, "")
	return s
}

// parseDivisionOfficers extracts Sub-Collector/RDO rows and matches each to one of
// the district's divisions.
func parseDivisionOfficers(page string, divisions []store.DivisionForSync, source string) []store.DivisionOfficerInput {
	// Pick the officer table: contains a "Designation" header.
	var table string
	for _, t := range revTableRe.FindAllString(page, -1) {
		if strings.Contains(strings.ToLower(t), "designation") {
			table = t
			break
		}
	}
	if table == "" {
		return nil
	}

	rows := revRowRe.FindAllString(table, -1)
	if len(rows) < 2 {
		return nil
	}

	// Map header columns to indices.
	header := cellTexts(rows[0])
	nameIdx, desigIdx := -1, -1
	for i, h := range header {
		l := strings.ToLower(h)
		switch {
		case nameIdx < 0 && strings.Contains(l, "name"):
			nameIdx = i
		case desigIdx < 0 && strings.Contains(l, "designation"):
			desigIdx = i
		}
	}
	if nameIdx < 0 || desigIdx < 0 {
		return nil
	}

	usedDiv := map[int]bool{}
	var out []store.DivisionOfficerInput
	for _, row := range rows[1:] {
		cells := cellTexts(row)
		if desigIdx >= len(cells) || nameIdx >= len(cells) {
			continue
		}
		designation := cells[desigIdx]
		if !subColRe.MatchString(designation) {
			continue
		}
		name := cells[nameIdx]
		// Some district tables put the office title in the Name column (no person).
		if len(name) < 2 || subColRe.MatchString(name) {
			continue
		}
		divName := divisionFromDesignation(designation)
		divID := matchDivision(divName, divisions, usedDiv)
		if divID == 0 {
			continue
		}
		usedDiv[divID] = true
		// Phone/email are not stored — the officer's official page (Source) is
		// linked instead.
		out = append(out, store.DivisionOfficerInput{
			DivisionID:  divID,
			Name:        name,
			Designation: cleanDesignation(designation),
			Source:      source,
		})
	}
	return out
}

func cellTexts(row string) []string {
	var out []string
	for _, m := range revCellRe.FindAllStringSubmatch(row, -1) {
		out = append(out, cleanText(m[1]))
	}
	return out
}

// divisionFromDesignation strips role words, leaving the division name.
func divisionFromDesignation(designation string) string {
	s := divStripWord.ReplaceAllString(designation, " ")
	s = strings.ReplaceAll(s, ",", " ")
	return livecontacts.CollapseSpace(s)
}

// cleanDesignation normalises the role label for display.
func cleanDesignation(d string) string {
	low := strings.ToLower(d)
	if strings.Contains(low, "sub") && strings.Contains(low, "collector") {
		return "Sub-Collector"
	}
	return "Revenue Divisional Officer"
}

func revKey(s string) string {
	return nonAlnumRe.ReplaceAllString(strings.ToLower(s), "")
}

// matchDivision matches an extracted division name to one of the district's divisions.
func matchDivision(extracted string, divisions []store.DivisionForSync, used map[int]bool) int {
	ek := revKey(extracted)
	if ek == "" {
		return 0
	}
	for _, d := range divisions {
		if used[d.DivisionID] {
			continue
		}
		dk := revKey(d.DivisionName)
		if dk == "" {
			continue
		}
		if dk == ek || strings.Contains(ek, dk) || strings.Contains(dk, ek) {
			return d.DivisionID
		}
	}
	return 0
}
