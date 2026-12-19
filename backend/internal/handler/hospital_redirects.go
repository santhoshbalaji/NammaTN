package handler

import (
	_ "embed"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"sync"

	"github.com/go-chi/chi/v5"
)

// Removed hospitals keep their search traffic. On 2026-11-25 the directory
// moved to official sources only (TNGIS health facilities), which deleted the
// 818 rows imported from Google Maps — and Google went on ranking their
// /hospitals/<id> pages, now an empty "not found" (Search Console: soft 404 /
// noindex). Each removed id answers a 301 to the official record of the same
// hospital (matched offline from the 2026-11-24 backup by name and location,
// type-compatible), or to its district's hospital list when none matched.

// hospitalRedirectsJSON rows are [old id, successor id (0 = none), district id].
//
//go:embed hospital_redirects.json
var hospitalRedirectsJSON []byte

type hospitalRedirect struct{ to, district int }

var hospitalRedirects = sync.OnceValue(func() map[int]hospitalRedirect {
	var rows [][3]int
	if err := json.Unmarshal(hospitalRedirectsJSON, &rows); err != nil {
		panic("hospital_redirects.json: " + err.Error())
	}
	m := make(map[int]hospitalRedirect, len(rows))
	for _, r := range rows {
		m[r[0]] = hospitalRedirect{to: r[1], district: r[2]}
	}
	return m
})

// HospitalMoved — GET/HEAD /hospitals/{id}, proxied by nginx before the app
// shell. A removed hospital answers 301 to the page that now covers it; a live
// or unknown id answers an empty 404 and nginx serves the app as usual.
func (h *HospitalHandler) HospitalMoved(w http.ResponseWriter, r *http.Request) {
	notMoved := func() {
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusNotFound)
	}
	id := seoID(chi.URLParam(r, "id"))
	red, ok := hospitalRedirects()[id]
	if id == 0 || !ok {
		notMoved()
		return
	}
	ids := []int{id}
	if red.to > 0 {
		ids = append(ids, red.to)
	}
	live, err := h.hospitals.HospitalsExist(r.Context(), ids...)
	if err != nil || live[id] { // a live hospital always wins
		notMoved()
		return
	}
	target := hospitalMovedTarget(red, live[red.to], r.URL.Query())
	w.Header().Set("Cache-Control", "public, max-age=86400")
	http.Redirect(w, r, target, http.StatusMovedPermanently)
}

// hospitalMovedTarget is the successor's page (keeping the query, e.g. the
// tab), or the district list (keeping only the language).
func hospitalMovedTarget(red hospitalRedirect, successorLive bool, q url.Values) string {
	if red.to > 0 && successorLive {
		t := "/hospitals/" + strconv.Itoa(red.to)
		if e := q.Encode(); e != "" {
			t += "?" + e
		}
		return t
	}
	v := url.Values{}
	if red.district > 0 {
		v.Set("district", strconv.Itoa(red.district))
	}
	if l := q.Get("lang"); l != "" {
		v.Set("lang", l)
	}
	if e := v.Encode(); e != "" {
		return "/hospitals?" + e
	}
	return "/hospitals"
}
