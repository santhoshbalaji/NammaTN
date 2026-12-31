package handler

import (
	"context"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/livecontacts"
	"nammatn/backend/internal/store"
)

// PoliceOfficeMoved — GET /police/offices/{id}, proxied by nginx before the
// app shell. A removed office answers 301 to the page that now covers it; any
// other id answers an empty 404 and nginx serves the app as usual.
func (h *PoliceHandler) PoliceOfficeMoved(w http.ResponseWriter, r *http.Request) {
	id := seoID(chi.URLParam(r, "id"))
	if id == 0 {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	target, err := h.police.PoliceOfficeRedirect(r.Context(), id)
	if err != nil || target == "" {
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if r.URL.RawQuery != "" {
		target += "?" + r.URL.RawQuery
	}
	w.Header().Set("Cache-Control", "public, max-age=86400")
	http.Redirect(w, r, target, http.StatusMovedPermanently)
}

// PoliceStationMoved — GET /police/stations/{id}, the same for a station whose
// second entry was merged into the one that stays.
func (h *PoliceHandler) PoliceStationMoved(w http.ResponseWriter, r *http.Request) {
	id := seoID(chi.URLParam(r, "id"))
	to := 0
	if id > 0 {
		to, _ = h.police.StationMergedInto(r.Context(), id)
	}
	if to == 0 {
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusNotFound)
		return
	}
	target := "/police/stations/" + strconv.Itoa(to)
	if r.URL.RawQuery != "" {
		target += "?" + r.URL.RawQuery
	}
	w.Header().Set("Cache-Control", "public, max-age=86400")
	http.Redirect(w, r, target, http.StatusMovedPermanently)
}

// legacyPoliceOffice is an office removed by the 2026-11-25 rebuild (units =
// the public Contact Us blocks), with the page that now covers it: the office
// of a public block, or the wing's page in the official structure when no
// block covers it. Old ids and names are from the 2026-11-24 backup.
type legacyPoliceOffice struct {
	id        int
	name      string
	block     string // public Contact Us block name; "" → structure
	structure string // /police/structure/<slug>
}

var legacyPoliceOffices = []legacyPoliceOffice{
	// Second portal entries for the same district (were hidden duplicates).
	{70, "SIVAGANGAI", "SIVAGANGAI", ""},
	{72, "RAMANATHAPURAM", "RAMANATHAPURAM", ""},
	{78, "THE NILGIRIS", "NILGIRIS", ""},
	{79, "THENI", "THENI", ""},
	{45, "ERODE", "ERODE", ""},
	// Branches and sub-offices folded into the office that covers them.
	{2, "AVADI CITY CCB", "AVADI CITY", ""},
	{53, "IS AVADI CITY", "AVADI CITY", ""},
	{47, "IS TAMBARAM CITY", "TAMBARAM CITY", ""},
	{21, "CHENNAI", "CHENNAI CITY", ""},
	{20, "CCD I", "CHENNAI CITY", ""},
	{22, "CCD II", "CHENNAI CITY", ""},
	{25, "CCD III", "CHENNAI CITY", ""},
	{39, "DSP - KALLAKURICHI", "KALLAKURICHI", ""},
	{41, "DSP - THANJAVUR", "THANJAVUR", ""},
	{42, "DSP - TIRUPATTUR", "TIRUPATHUR", ""},
	{1, "CBCID - CENTRAL", "CB CID", ""},
	{8, "CBCID - COORDINATION & ADMIN", "CB CID", ""},
	{13, "CBCID - WEST & CYBER CRIME CELL", "CB CID", ""},
	{15, "CBCID NORTH", "CB CID", ""},
	{16, "CBCID - METRO", "CB CID", ""},
	{18, "CBCID SOUTH", "CB CID", ""},
	{71, "SBCID SP 1", "Security Branch CID", ""},
	{23, "CHENNAI PEW SOUTH", "Prohibition Enforcement", ""},
	{24, "CHENNAI PEW EAST", "Prohibition Enforcement", ""},
	{27, "CHENNAI PEW WEST", "Prohibition Enforcement", ""},
	{28, "CSCID - CHENNAI", "Civil Supplies CID", ""},
	{29, "CSCID - TRICHY", "Civil Supplies CID", ""},
	{30, "CSCID - MADURAI", "Civil Supplies CID", ""},
	{32, "CSCID - COIMBATORE", "Civil Supplies CID", ""},
	{35, "CSGCID - NAGAPATTINAM", "Coastal Security Group", ""},
	{36, "CSGCID - RAMNAD", "Coastal Security Group", ""},
	{38, "CWC", "Crime against Women and Children", ""},
	{46, "EOW", "Economic Offences Wing", ""},
	{31, "COIMBATORE SJHR", "Social Justice and Human Rights", ""},
	{357, "SP SCRB", "State Crime Records Bureau", ""},
	{37, "DSP - CHENNAI HQRS", "Police Headquarters", ""},
	// Wings with no public block of their own: the structure page.
	{77, "SP OCIU", "", "ociu"},
	{69, "Q-BRANCH CID", "", "q-branch-cid"},
	{3, "ANTI TERRORISM SQUAD - II", "", "ats"},
	{5, "ANTI TERRORISM SQUAD - III", "", "ats"},
	{6, "ANTI TERRORISM SQUAD - I", "", "ats"},
	{64, "NIB - CID", "", "nib-cid"},
	{48, "IPREC", "", "iprec"},
	{355, "SP FPB", "", "fpb"},
	{51, "IS - II", "", "intelligence"},
	{52, "IS - I", "", "intelligence"},
}

// legacyPoliceOfficeRedirects resolves the table above to seed entries. A
// block name that no longer matches a public block is skipped.
func legacyPoliceOfficeRedirects() []store.LegacyPoliceOfficeRedirect {
	out := make([]store.LegacyPoliceOfficeRedirect, 0, len(legacyPoliceOffices))
	for _, l := range legacyPoliceOffices {
		e := store.LegacyPoliceOfficeRedirect{OldID: l.id, OldName: l.name}
		if l.block != "" {
			s, ok := livecontacts.PoliceOwnSectionFor(l.block)
			if !ok {
				continue
			}
			e.Section = s.Code
		} else {
			e.Path = "/police/structure/" + l.structure
		}
		out = append(out, e)
	}
	return out
}

// SeedLegacyOfficeRedirects records the redirects above (boot; idempotent).
func (h *PoliceHandler) SeedLegacyOfficeRedirects(ctx context.Context) (int, error) {
	return h.police.SeedLegacyPoliceOfficeRedirects(ctx, legacyPoliceOfficeRedirects())
}
