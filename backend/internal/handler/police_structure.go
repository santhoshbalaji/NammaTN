package handler

import (
	"net/http"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/policedata"
	"nammatn/backend/internal/store"
)

// The official organisational structure of Tamil Nadu Police (Police Policy
// Note, Home Department), with live counts and — where the official portal
// data has a plausible holder — the current head of each node.

// PoliceStructureSource is where the structure comes from.
type PoliceStructureSource struct {
	URL            string `json:"url"`
	Title          string `json:"title"`
	NoteYear       string `json:"noteYear"`
	DataTo         string `json:"dataTo"`
	Retrieved      string `json:"retrieved"`
	PageConvention string `json:"pageConvention"`
	LiveSource     string `json:"liveSource"`
}

// PoliceStructure is the response of GET /police/structure.
type PoliceStructure struct {
	Source            PoliceStructureSource     `json:"source"`
	Strength          []policedata.RankStrength `json:"strength"`
	StrengthTotal     int                       `json:"strengthTotal"`
	StrengthPage      string                    `json:"strengthPage"`
	Stations          []policedata.StationCount `json:"stations"`
	StationsTotal     int                       `json:"stationsTotal"`
	StationsTotalNote string                    `json:"stationsTotalNote"`
	// StationsMapped is the number of distinct police stations on NammaTN
	// (police_stations rows) — not the official total above, and not a sum
	// over offices (offices sharing a revenue district would double count).
	StationsMapped int                   `json:"stationsMapped"`
	Counts         map[string]int        `json:"counts"`
	Groups         []policedata.OrgGroup `json:"groups"`
	Nodes          []store.OrgUnit       `json:"nodes"`
}

// PoliceStructureNode is the response of GET /police/structure/{slug}.
type PoliceStructureNode struct {
	store.OrgUnitDetail
	Source         PoliceStructureSource     `json:"source"`
	References     []policedata.OrgReference `json:"references,omitempty"`
	PostsReference *policedata.OrgReference  `json:"postsReference,omitempty"`
}

// structureCache keeps the assembled tree for a few minutes: it changes only
// at boot and on an admin police sync (which resets it).
type structureCache struct {
	mu  sync.Mutex
	at  time.Time
	val []store.OrgUnit
}

const structureCacheTTL = 5 * time.Minute

func (c *structureCache) reset() {
	c.mu.Lock()
	c.val, c.at = nil, time.Time{}
	c.mu.Unlock()
}

func (h *PoliceHandler) orgUnits(r *http.Request) ([]store.OrgUnit, error) {
	h.structureCache.mu.Lock()
	defer h.structureCache.mu.Unlock()
	if h.structureCache.val != nil && time.Since(h.structureCache.at) < structureCacheTTL {
		return h.structureCache.val, nil
	}
	units, err := h.police.ListOrgUnits(r.Context())
	if err != nil {
		return nil, err
	}
	if units == nil {
		units = []store.OrgUnit{}
	}
	h.structureCache.val, h.structureCache.at = units, time.Now()
	return units, nil
}

func structureSource(s policedata.OrgStructure) PoliceStructureSource {
	return PoliceStructureSource{
		URL: s.SourceURL, Title: s.SourceTitle, NoteYear: s.NoteYear, DataTo: s.DataTo,
		Retrieved: s.Retrieved, PageConvention: s.PageConvention, LiveSource: "https://www.police.tn.gov.in",
	}
}

// Structure returns the whole structure: source, rank strength, station
// counts, the published totals and every node (flat, parent slug, dataset
// order) with its counts and current head when known.
func (h *PoliceHandler) Structure(w http.ResponseWriter, r *http.Request) {
	s, err := policedata.Structure()
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "police structure unavailable")
		return
	}
	nodes, err := h.orgUnits(r)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load police structure")
		return
	}
	mapped, err := h.police.StationsOnRecord(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load police structure")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, PoliceStructure{
		Source: structureSource(s), Strength: s.Strength, StrengthTotal: s.StrengthTotal, StrengthPage: s.StrengthPage,
		Stations: s.Stations, StationsTotal: s.StationsTotal, StationsTotalNote: s.StationsTotalNote,
		StationsMapped: mapped, Counts: s.Counts, Groups: s.Groups, Nodes: nodes,
	})
}

// StructureNode returns one node with its chain of command, children, posts and
// mapped live offices.
func (h *PoliceHandler) StructureNode(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	s, err := policedata.Structure()
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "police structure unavailable")
		return
	}
	nodes, err := h.orgUnits(r)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load police structure")
		return
	}
	d, err := h.police.OrgUnitDetailFrom(r.Context(), nodes, slug)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load police structure")
		return
	}
	if d == nil {
		httputil.WriteError(w, http.StatusNotFound, "unit not found")
		return
	}
	response := PoliceStructureNode{OrgUnitDetail: *d, Source: structureSource(s)}
	for _, unit := range s.Units {
		if unit.Slug == slug {
			response.References = unit.References
			response.PostsReference = unit.PostsReference
			break
		}
	}
	httputil.WriteJSON(w, http.StatusOK, response)
}
