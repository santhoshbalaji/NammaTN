package handler

import (
	"context"
	"errors"
	"net/http"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/livecontacts"
	"nammatn/backend/internal/store"
)

// maxDirectoratesPerDepartment bounds how many HOD-directory detail pages one
// department lookup may fetch from tn.gov.in.
const maxDirectoratesPerDepartment = 6

// LiveContactsHandler serves official phone numbers / email addresses fetched
// on demand from the government source (cached in memory only). Nothing here
// reads or writes contact details in the database.
type LiveContactsHandler struct {
	refs *store.LiveContactRefStore
	live *livecontacts.Service
}

func NewLiveContactsHandler(refs *store.LiveContactRefStore, live *livecontacts.Service) *LiveContactsHandler {
	return &LiveContactsHandler{refs: refs, live: live}
}

func writeLive(w http.ResponseWriter, res livecontacts.Result) {
	// Shared caches may keep a fresh copy briefly; the server cache holds the
	// rest. A failure with nothing to show must not be cached anywhere — the
	// server retries the source after a minute.
	switch {
	case res.FetchedAt == nil:
		w.Header().Set("Cache-Control", "no-store")
	case res.Stale:
		w.Header().Set("Cache-Control", "public, max-age=60")
	default:
		w.Header().Set("Cache-Control", "public, max-age=300")
	}
	httputil.WriteJSON(w, http.StatusOK, res)
}

// departmentDeadline bounds one department lookup (secretaries + HOD index +
// directorate pages) so a slow source can't hold the request for ~30s.
const departmentDeadline = 10 * time.Second

func pathID(r *http.Request, name string) (int, bool) {
	id, err := strconv.Atoi(chi.URLParam(r, name))
	return id, err == nil && id > 0
}

// PoliceUnit — GET /contacts/police-units/{id}: the unit's contacts as the
// police portal publishes them on its public "Contact Us" pages.
func (h *LiveContactsHandler) PoliceUnit(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		httputil.WriteError(w, http.StatusBadRequest, "invalid police unit id")
		return
	}
	name, err := h.refs.PoliceUnitName(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		httputil.WriteError(w, http.StatusNotFound, "police unit not found")
		return
	}
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load police unit")
		return
	}
	writeLive(w, h.live.PoliceUnit(r.Context(), name))
}

// Collector — GET /contacts/collectors/{districtId}: the District Collector's
// office number from tn.gov.in.
func (h *LiveContactsHandler) Collector(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "districtId")
	if !ok {
		httputil.WriteError(w, http.StatusBadRequest, "invalid district id")
		return
	}
	name, err := h.refs.DistrictName(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		httputil.WriteError(w, http.StatusNotFound, "district not found")
		return
	}
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load district")
		return
	}
	res := h.live.Collectors(r.Context())
	key := store.NormalizeName(name)
	matched := []livecontacts.Contact{}
	for _, c := range res.Contacts {
		if store.NormalizeName(c.Office) == key {
			matched = append(matched, c)
		}
	}
	res.Contacts = matched
	writeLive(w, res)
}

// Department — GET /contacts/departments/{slug}: the department's Secretary
// (tn.gov.in Secretaries page) and its directorate officers (tn.gov.in HOD
// directory). Ministers are not listed there, so the client links out.
func (h *LiveContactsHandler) Department(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	refs, err := h.refs.DepartmentRefs(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load departments")
		return
	}
	self := -1
	for i, d := range refs {
		if d.Slug == slug {
			self = i
			break
		}
	}
	if self < 0 {
		httputil.WriteError(w, http.StatusNotFound, "department not found")
		return
	}
	dept := refs[self]
	ctx, cancel := context.WithTimeout(r.Context(), departmentDeadline)
	defer cancel()
	// The Secretaries page and the HOD index are independent: fetch together.
	var (
		sec      livecontacts.Result
		hodIndex []livecontacts.HODLink
		wg       sync.WaitGroup
	)
	wg.Add(2)
	go func() { defer wg.Done(); sec = h.live.Secretaries(ctx) }()
	go func() { defer wg.Done(); hodIndex = h.live.HODLinks(ctx) }()
	wg.Wait()
	out := livecontacts.Result{
		SourceName: sec.SourceName, SourceURL: sec.SourceURL,
		FetchedAt: sec.FetchedAt, Stale: sec.Stale, Contacts: []livecontacts.Contact{},
	}
	for _, c := range sec.Contacts {
		if store.MatchDepartmentIndex(c.Office, refs) == self {
			out.Contacts = append(out.Contacts, c)
		}
	}

	// The most relevant directorates first (stable for equal scores).
	type scored struct {
		link  livecontacts.HODLink
		score float64
	}
	var candidates []scored
	for _, l := range hodIndex {
		if sc := dept.DirectorateScore(l.Organisation); sc > 0 {
			candidates = append(candidates, scored{l, sc})
		}
	}
	sort.SliceStable(candidates, func(i, j int) bool { return candidates[i].score > candidates[j].score })
	var links []livecontacts.HODLink
	for _, c := range candidates {
		if len(links) == maxDirectoratesPerDepartment {
			break
		}
		links = append(links, c.link)
	}
	if len(links) > 0 {
		hods := h.live.HODDetails(ctx, links)
		out.Contacts = append(out.Contacts, hods.Contacts...)
		out.Stale = out.Stale || hods.Stale
		if out.FetchedAt == nil || (hods.FetchedAt != nil && hods.FetchedAt.Before(*out.FetchedAt)) {
			if hods.FetchedAt != nil {
				out.FetchedAt = hods.FetchedAt
			}
		}
	}
	writeLive(w, out)
}
