package handler

import (
	"context"
	"net/http"
	"sync"

	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/livecontacts"
	"nammatn/backend/internal/store"
)

// The tn.gov.in HOD directory exposes, per directorate / organisation, a detail page
// listing its officers as rows of: Designation | Name | Direct phone | Residence.
// store.SyncOfficers puts each into the org-tree post whose exact organisation and
// title the reviewed table (store/department_posts.go) names.

// SyncOfficers fetches IAS/IPS officers from the tn.gov.in HOD directory and fills the
// department org-tree posts (HOD / Senior level) with their incumbents.
func (h *DirectoryHandler) SyncOfficers(w http.ResponseWriter, r *http.Request) {
	officers, err := h.fetchDepartmentOfficers(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusBadGateway, "could not fetch officers from tn.gov.in")
		return
	}
	if len(officers) == 0 {
		httputil.WriteError(w, http.StatusBadGateway, "no officers could be parsed from tn.gov.in")
		return
	}
	filled, err := h.departments.SyncOfficers(r.Context(), officers)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not update officers")
		return
	}
	summary := map[string]any{
		"officers": filled,
		"scraped":  len(officers),
	}
	// Fold the freshly-synced officers into the AIS roster + post mappings.
	h.reconcileAIS(r.Context(), summary)
	httputil.WriteJSON(w, http.StatusOK, summary)
}

// fetchDepartmentOfficers crawls the directorate detail pages relevant to our org
// posts and returns every officer row with a real incumbent name.
func (h *DirectoryHandler) fetchDepartmentOfficers(ctx context.Context) ([]store.OfficerInput, error) {
	page, err := fetchPage(ctx, hodListURL)
	if err != nil {
		return nil, err
	}
	orgs, urls := hodOrgLinks(page)
	if len(orgs) == 0 {
		return nil, nil
	}

	// Only read the pages the reviewed post table names.
	wanted, err := store.OfficerOrganisations()
	if err != nil {
		return nil, err
	}
	var idxs []int
	for i, org := range orgs {
		if wanted[store.NormalizeName(org)] {
			idxs = append(idxs, i)
		}
	}

	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 12)
	out := make([]store.OfficerInput, 0)
	for _, i := range idxs {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int) {
			defer wg.Done()
			defer func() { <-sem }()
			rows := h.fetchOfficerRows(ctx, orgs[i], urls[i])
			if len(rows) == 0 {
				return
			}
			mu.Lock()
			out = append(out, rows...)
			mu.Unlock()
		}(i)
	}
	wg.Wait()
	return out, nil
}

// fetchOfficerRows parses every officer row from one directorate detail page.
func (h *DirectoryHandler) fetchOfficerRows(ctx context.Context, org, url string) []store.OfficerInput {
	page, err := fetchPage(ctx, url)
	if err != nil {
		return nil
	}
	// Phones are not carried into the store — they are fetched live.
	var out []store.OfficerInput
	for _, row := range livecontacts.ParseHODDetail(page) {
		name := livecontacts.CleanOfficerName(row.Name)
		if name == "" || row.Designation == "" {
			continue
		}
		out = append(out, store.OfficerInput{
			SourceOrg:   org,
			Designation: row.Designation,
			Name:        name,
			Source:      url,
		})
	}
	return out
}
