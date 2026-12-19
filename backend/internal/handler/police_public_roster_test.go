package handler

import (
	"testing"

	"nammatn/backend/internal/livecontacts"
	"nammatn/backend/internal/policedata"
	"nammatn/backend/internal/store"
)

func TestPublicRosterOfficers(t *testing.T) {
	in := []livecontacts.Contact{
		{Name: "N. Devanathan", Designation: "SUPERINTENDENT OF POLICE", Office: "Madurai"},
		{Name: "Venugopal", Designation: "ADDITIONAL SUPERINTENDENT OF POLICE", Office: "Madurai"},
		{Name: "Public Information Officer", Designation: "Public Information Officer", Office: "ADSP - Hqrs"},
		{Name: "Aswini, IPS", Designation: "DEPUTY SUPERINTENDENT OF POLICE", Office: "Peraiyur"},
		{Name: "Shanthi", Designation: "Station House Officer", Office: "Appanthirupathy"},
		// A namesake at another station is a different post, so it stays.
		{Name: "Shanthi", Designation: "Station House Officer", Office: "PEW-Thirumangalam"},
		// A repeated row (same person, post and office) is dropped.
		{Name: "Shanthi", Designation: "Station House Officer", Office: "Appanthirupathy"},
	}
	got, ips := publicRosterOfficers(in)
	if ips != 1 {
		t.Fatalf("ips = %d, want 1", ips)
	}
	if len(got) != 5 {
		t.Fatalf("officers = %d (%+v), want 5", len(got), got)
	}
	sp, dsp, sho := got[0], got[2], got[3]
	if sp.Name != "N. Devanathan" || sp.RankOrder != 7 || !sp.IsCommand || sp.Station != "Madurai" {
		t.Errorf("SP = %+v", sp)
	}
	if dsp.Name != "Aswini" || !dsp.IsIPS || dsp.Station != "Peraiyur SD" || dsp.PoliceStation != "" {
		t.Errorf("DSP = %+v (sub-division spelled as the feed does, never a station)", dsp)
	}
	if sho.Station != "Appanthirupathy" || sho.PoliceStation != "Appanthirupathy" || sho.IsCommand {
		t.Errorf("SHO = %+v", sho)
	}
	for _, o := range got {
		if o.Name == "Public Information Officer" {
			t.Errorf("RTI role row kept as an officer: %+v", o)
		}
	}
}

func TestPoliceSyncNeedsPublicPages(t *testing.T) {
	if _, status, _ := (&PoliceHandler{}).runPoliceSync(t.Context()); status == 0 {
		t.Fatal("sync ran without the public Contact Us reader")
	}
}

// The units are the public Contact Us blocks. Existing units are adopted by
// name (the visible office with officers wins over its hidden duplicate);
// a unit with no block of its own is not kept, but a branch (or a hidden
// duplicate) is pointed at the block that covers it so staff assignments can
// move there.
func TestPlanPublicUnits(t *testing.T) {
	refs := []store.PoliceUnitRef{
		{ID: 10, Name: "MADURAI", Officers: 57, RevenueDistrictID: 3, Zone: "South"},
		{ID: 11, Name: "MADURAI", Hidden: true, Officers: 1},
		{ID: 20, Name: "GRP CHENNAI", Officers: 0},
		{ID: 30, Name: "CBCID - CENTRAL", Officers: 12},
		{ID: 31, Name: "Q-BRANCH CID", Officers: 9},
		{ID: 40, Name: "THE NILGIRIS", Officers: 40, RevenueDistrictID: 7, Zone: "West"},
	}
	sections := livecontacts.PoliceSections()
	units, familyOf := planPublicUnits(sections, refs, map[string]int{})
	if len(units) != len(sections) {
		t.Fatalf("%d units for %d blocks", len(units), len(sections))
	}
	by := map[string]store.PublicUnitInput{}
	for _, u := range units {
		by[u.Name] = u
		if u.Name == "GRP CHENNAI" || u.Name == "GRP TRICHY" {
			t.Errorf("empty placeholder block became a unit: %+v", u)
		}
	}
	if u := by["MADURAI"]; u.AdoptID != 10 || u.UnitType != "District" || u.RevenueDistrictID != 3 || u.Zone == "" {
		t.Errorf("MADURAI = %+v; want the visible office 10, a district", u)
	}
	if u := by["Chennai Railways"]; u.AdoptID != 20 || u.Category != "railway" {
		t.Errorf("Chennai Railways = %+v; want GRP CHENNAI (20), railway", u)
	}
	if u := by["NILGIRIS"]; u.AdoptID != 40 || u.UnitType != "District" || u.Zone != "West" {
		t.Errorf("NILGIRIS = %+v; want THE NILGIRIS (40), West zone", u)
	}
	if u := by["CB CID"]; u.AdoptID != 0 || u.Category != "crime_branch" {
		t.Errorf("CB CID = %+v; want a new crime_branch unit", u)
	}
	cb, _ := livecontacts.PoliceSectionFor("CB CID")
	if familyOf[30] != cb.Code {
		t.Errorf("CB-CID branch family = %q, want %q", familyOf[30], cb.Code)
	}
	if _, ok := familyOf[31]; ok {
		t.Error("Q-Branch has no public block, but got a family")
	}
	// The hidden duplicate is removed; its staff move to the main office.
	mdu, _ := livecontacts.PoliceSectionFor("MADURAI")
	if familyOf[11] != mdu.Code {
		t.Errorf("hidden MADURAI duplicate family = %q, want %q", familyOf[11], mdu.Code)
	}
}

// Every structure wing linked to a public block names a block that exists.
func TestStructurePublicSectionsExist(t *testing.T) {
	names := map[string]bool{}
	for _, s := range livecontacts.PoliceSections() {
		names[cleanPoliceName(s.Name)] = true
	}
	for slug, name := range policedata.StructurePublicSections() {
		if !names[name] {
			t.Errorf("%s → %q: no such public Contact Us block", slug, name)
		}
	}
}
