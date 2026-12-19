package store

// A petition's scope and topic.
//
// Scope: one district (district_id), statewide, or several districts. A
// petition across several districts is statewide = true with 2 to 10 rows in
// proposal_districts, so older clients still see "statewide", the statewide
// milestone ladder applies, and the duplicate checks treat it as statewide
// (and, for close titles, also compare it with each of its districts). Only an
// admin sets a district list.
//
// Topic: one of petitionTopics, or "" when not set. An admin or the daily
// review sets it; nothing infers it.

import (
	"context"
	"encoding/json"
	"slices"
)

// PetitionTopic is one of the fixed petition topics.
type PetitionTopic struct {
	Slug      string `json:"slug"`
	Name      string `json:"name"`
	NameLocal string `json:"nameLocal"`
}

// petitionTopics is the one list of topics, in display order.
var petitionTopics = []PetitionTopic{
	{"health", "Health", "சுகாதாரம்"},
	{"water", "Water", "நீர்"},
	{"roads-transport", "Roads and transport", "சாலைகள் மற்றும் போக்குவரத்து"},
	{"education", "Education", "கல்வி"},
	{"local-amenities", "Local amenities", "உள்ளூர் வசதிகள்"},
	{"safety", "Safety", "பாதுகாப்பு"},
	{"livelihood", "Livelihood", "வாழ்வாதாரம்"},
	{"other", "Other", "பிற"},
}

// PetitionTopics returns the topics, in display order.
func PetitionTopics() []PetitionTopic {
	return slices.Clone(petitionTopics)
}

func petitionTopic(slug string) (PetitionTopic, bool) {
	for _, t := range petitionTopics {
		if t.Slug == slug {
			return t, true
		}
	}
	return PetitionTopic{}, false
}

const (
	// minPetitionDistricts and maxPetitionDistricts bound a district list:
	// one district is district_id; more than ten is better called statewide.
	minPetitionDistricts = 2
	maxPetitionDistricts = 10
)

// PetitionDistrict is one district of a petition across several districts.
type PetitionDistrict struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	NameLocal string `json:"nameLocal,omitempty"`
}

// petitionDistrictsSQL is the JSON list of a petition's districts, by name;
// '[]' for every petition that is not across several districts.
const petitionDistrictsSQL = `COALESCE((SELECT json_agg(json_build_object('id', xd.id, 'name', xd.name,
		'nameLocal', COALESCE(xd.name_local, '')) ORDER BY xd.name, xd.id)
	FROM proposal_districts x JOIN districts xd ON xd.id = x.district_id WHERE x.proposal_id = p.id), '[]')`

func decodePetitionDistricts(raw []byte) ([]PetitionDistrict, error) {
	var out []PetitionDistrict
	if len(raw) == 0 {
		return nil, nil
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}

// petitionScope is where a petition applies, as stored.
type petitionScope struct {
	Statewide  bool  `json:"statewide"`
	DistrictID int   `json:"districtId"`  // 0 when none
	Districts  []int `json:"districtIds"` // sorted; empty unless across several districts
}

func (a petitionScope) equal(b petitionScope) bool {
	return a.Statewide == b.Statewide && a.DistrictID == b.DistrictID && slices.Equal(a.Districts, b.Districts)
}

type rowQuerier interface {
	rowsQuerier
	trigramDB
}

// readPetitionScope reads a petition's scope, signature count and milestone
// level; the caller holds the row lock.
func readPetitionScope(ctx context.Context, q rowQuerier, id int) (sc petitionScope, upvotes, level int, err error) {
	var district *int
	err = q.QueryRow(ctx, `SELECT statewide, district_id, upvotes, milestone_level,
		ARRAY(SELECT district_id FROM proposal_districts WHERE proposal_id = $1 ORDER BY district_id)
		FROM proposals WHERE id = $1`, id).Scan(&sc.Statewide, &district, &upvotes, &level, &sc.Districts)
	if district != nil {
		sc.DistrictID = *district
	}
	if len(sc.Districts) == 0 {
		sc.Districts = nil
	}
	return sc, upvotes, level, err
}

// normalizeDistrictList sorts and de-duplicates a district list and checks its
// length: empty (no list) or 2 to 10 districts.
func normalizeDistrictList(ids []int) ([]int, error) {
	out := []int{}
	for _, id := range ids {
		if id <= 0 || id > 1<<31-1 {
			return nil, PetitionInputError("invalid districtIds")
		}
		if !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	if len(out) == 0 {
		return nil, nil
	}
	if len(out) < minPetitionDistricts || len(out) > maxPetitionDistricts {
		return nil, PetitionInputError("districtIds takes 2 to 10 districts; use districtId for one district, or statewide")
	}
	return out, nil
}
