package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/budgetdata"
	"nammatn/backend/internal/httputil"
)

// SchemeDistricts serves GET /budget/scheme-districts/{scheme} — one Union
// scheme's district-wise money and delivery as its ministry's public MIS
// reports it (scheme = "jjm" or "wdc-pmksy"; anything else is a 404). A dated
// snapshot, not audited: the State enters these figures on the Union portal.
func SchemeDistricts(w http.ResponseWriter, r *http.Request) {
	s, ok, err := budgetdata.SchemeDistrictsData(chi.URLParam(r, "scheme"))
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load scheme districts")
		return
	}
	if !ok {
		httputil.WriteError(w, http.StatusNotFound, "no such scheme")
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=600")
	httputil.WriteJSON(w, http.StatusOK, s)
}
