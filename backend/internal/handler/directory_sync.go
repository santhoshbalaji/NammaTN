package handler

import (
	"context"
	"io"
	"net/http"
	"regexp"
	"sync"
	"time"

	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/livecontacts"
	"nammatn/backend/internal/store"
)

const (
	collectorsURL = livecontacts.CollectorsURL
	headsURL      = "https://www.tn.gov.in/governor.php"
	hodListURL    = livecontacts.HODListURL
)

var headRe = regexp.MustCompile(`(?s)Honorable\s+(Governor|Chief Minister|Chief Justice)\s*</p>(.*?)<p class="h3[^"]*">(.*?)</p>\s*<p>(.*?)</p>`)

// DirectoryHandler serves and syncs the tn.gov.in contact-directory datasets:
// district collectors, constitutional heads, and heads of department.
type DirectoryHandler struct {
	departments *store.DepartmentStore
	directory   *store.DirectoryStore
	ais         *store.AISOfficerStore
}

func NewDirectoryHandler(departments *store.DepartmentStore, directory *store.DirectoryStore, ais *store.AISOfficerStore) *DirectoryHandler {
	return &DirectoryHandler{departments: departments, directory: directory, ais: ais}
}

// reconcileAIS folds freshly-synced post-holders into the AIS roster + mappings.
// Best-effort: a reconcile failure must not fail the surrounding sync.
func (h *DirectoryHandler) reconcileAIS(ctx context.Context, summary map[string]any) {
	if h.ais == nil {
		return
	}
	if res, err := h.ais.ReconcileFromPosts(ctx); err == nil {
		summary["aisOfficersAdded"] = res.OfficersAdded
		summary["aisLinked"] = res.Linked
	}
}

func (h *DirectoryHandler) ListCollectors(w http.ResponseWriter, r *http.Request) {
	items, err := h.directory.ListCollectors(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load collectors")
		return
	}
	if items == nil {
		items = []store.DistrictCollector{}
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

func (h *DirectoryHandler) ListHeads(w http.ResponseWriter, r *http.Request) {
	items, err := h.directory.ListHeads(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load heads")
		return
	}
	if items == nil {
		items = []store.ConstitutionalHead{}
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

// SyncAll refreshes every integrated tn.gov.in directory dataset in one call.
// Each step is best-effort: a failure in one source does not abort the others.
func (h *DirectoryHandler) SyncAll(w http.ResponseWriter, r *http.Request) {
	summary := h.runDirectorySync(r.Context())
	if len(summary) == 0 {
		httputil.WriteError(w, http.StatusBadGateway, "could not fetch any data from tn.gov.in")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, summary)
}

// runDirectorySync re-reads secretaries, collectors, constitutional heads,
// heads of department and department officers from tn.gov.in. Each part keeps
// what it had when its page cannot be read or parses empty. The summary is
// empty when nothing could be read.
func (h *DirectoryHandler) runDirectorySync(ctx context.Context) map[string]any {
	summary := map[string]any{}

	if secs, err := fetchSecretaries(ctx); err == nil && len(secs) > 0 {
		if m, _, e := h.departments.SyncSecretaries(ctx, secs); e == nil {
			summary["secretaries"] = m
		}
	}
	if cols, err := h.fetchCollectors(ctx); err == nil && len(cols) > 0 {
		if n, e := h.directory.ReplaceCollectors(ctx, cols); e == nil {
			summary["collectors"] = n
		}
	}
	if heads, err := h.fetchHeads(ctx); err == nil && len(heads) > 0 {
		if n, e := h.directory.ReplaceHeads(ctx, heads); e == nil {
			summary["heads"] = n
		}
	}
	if hods, err := h.fetchHODs(ctx); err == nil && len(hods) > 0 {
		if m, _, e := h.directory.SyncHODs(ctx, hods); e == nil {
			summary["hods"] = m
		}
	}
	if officers, err := h.fetchDepartmentOfficers(ctx); err == nil && len(officers) > 0 {
		if m, e := h.departments.SyncOfficers(ctx, officers); e == nil {
			summary["officers"] = m
		}
	}

	if len(summary) == 0 {
		return summary
	}
	// Fold the freshly-synced officers into the AIS roster + post mappings.
	h.reconcileAIS(ctx, summary)
	return summary
}

// ---- fetch + parse ----

func fetchPage(ctx context.Context, url string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", livecontacts.UserAgent)
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func (h *DirectoryHandler) fetchCollectors(ctx context.Context) ([]store.CollectorInput, error) {
	page, err := fetchPage(ctx, collectorsURL)
	if err != nil {
		return nil, err
	}
	// Phones are not carried into the store — they are fetched live.
	var out []store.CollectorInput
	for _, c := range livecontacts.ParseCollectors(page) {
		out = append(out, store.CollectorInput{District: c.District, Name: c.Name})
	}
	return out, nil
}

func (h *DirectoryHandler) fetchHeads(ctx context.Context) ([]store.HeadInput, error) {
	page, err := fetchPage(ctx, headsURL)
	if err != nil {
		return nil, err
	}
	var out []store.HeadInput
	for _, m := range headRe.FindAllStringSubmatch(page, -1) {
		office := cleanText(m[1])
		name := cleanText(m[3])
		title := cleanText(m[4])
		if office == "" || name == "" {
			continue
		}
		out = append(out, store.HeadInput{Office: office, Name: name, Title: title})
	}
	return out, nil
}

func (h *DirectoryHandler) fetchHODs(ctx context.Context) ([]store.HODInput, error) {
	page, err := fetchPage(ctx, hodListURL)
	if err != nil {
		return nil, err
	}
	orgs, urls := hodOrgLinks(page)
	if len(orgs) == 0 {
		return nil, nil
	}

	// Only crawl the detail pages for organisations that match a department.
	idxs, err := h.directory.MatchingOrgIndices(ctx, orgs)
	if err != nil {
		return nil, err
	}

	out := make([]store.HODInput, 0, len(idxs))
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 8)
	for _, i := range idxs {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int) {
			defer wg.Done()
			defer func() { <-sem }()
			desig, name := h.fetchHODDetail(ctx, urls[i])
			if name == "" {
				return
			}
			mu.Lock()
			out = append(out, store.HODInput{Organisation: orgs[i], Name: name, Designation: desig})
			mu.Unlock()
		}(i)
	}
	wg.Wait()
	return out, nil
}

// hodOrgLinks splits the HOD list page into parallel org-name / detail-URL slices.
func hodOrgLinks(page string) ([]string, []string) {
	var orgs, urls []string
	for _, l := range livecontacts.ParseHODLinks(page) {
		orgs = append(orgs, l.Organisation)
		urls = append(urls, l.URL)
	}
	return orgs, urls
}

// fetchHODDetail returns the (designation, name) of the first officer listed.
func (h *DirectoryHandler) fetchHODDetail(ctx context.Context, url string) (string, string) {
	page, err := fetchPage(ctx, url)
	if err != nil {
		return "", ""
	}
	// Use the first officer row whose name is a real name (skip placeholder/blank rows).
	for _, row := range livecontacts.ParseHODDetail(page) {
		if len(row.Name) < 2 || row.Name == "-" {
			continue
		}
		return row.Designation, row.Name
	}
	return "", ""
}
