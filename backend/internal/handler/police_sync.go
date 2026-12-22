package handler

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"

	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/livecontacts"
	"nammatn/backend/internal/policedata"
	"nammatn/backend/internal/store"
)

// Police units and officers come ONLY from what police.tn.gov.in shows the
// public: the blocks on its Contact Us pages (citizenportal/contact-us/dist,
// /su, /hq; livecontacts.PoliceSections). Each block is one unit and its rows
// are the unit's officers. Public contact lookups apply the keyed-hash
// withholding policy in livecontacts.

// runPoliceSync rebuilds the police units and officers from the public
// Contact Us pages, then folds IPS officers into the AIS roster, and returns
// a summary. On failure it returns (nil, httpStatus, message) instead of
// writing the response, so both SyncPolice and SyncAll can reuse it.
func (h *PoliceHandler) runPoliceSync(ctx context.Context) (map[string]any, int, string) {
	summary := map[string]any{}
	if h.public == nil {
		return nil, http.StatusInternalServerError, "the public Contact Us reader is not configured"
	}
	sections := livecontacts.PoliceSections()

	// 1) Read every block before writing anything.
	type read struct {
		officers []store.PoliceOfficerInput
		posts    []policedata.UnitPost
		ips      int
		ok       bool
	}
	reads := make([]read, len(sections))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 8)
	for i, sec := range sections {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int, sec livecontacts.PoliceSection) {
			defer wg.Done()
			defer func() { <-sem }()
			contacts, posts, ok := h.public.PoliceSectionPosts(ctx, sec)
			if !ok {
				return
			}
			officers, ips := publicRosterOfficers(contacts)
			reads[i] = read{officers: officers, posts: unitPosts(posts), ips: ips, ok: true}
		}(i, sec)
	}
	wg.Wait()
	totalOfficers, ipsTotal, readOK := 0, 0, 0
	for _, r := range reads {
		if r.ok {
			readOK++
			totalOfficers += len(r.officers)
			ipsTotal += r.ips
		}
	}
	// A page-format change would parse as "nobody listed" everywhere: never
	// write that over the directory.
	if readOK == 0 || totalOfficers == 0 {
		return nil, http.StatusBadGateway, "the police.tn.gov.in Contact Us pages returned no officers"
	}

	// 2) Units = the blocks. Existing units are adopted by name so their ids,
	// pages, station links and staff assignments carry over.
	distKeys, err := h.police.DistrictKeyMap(ctx)
	if err != nil {
		return nil, http.StatusInternalServerError, "could not load districts"
	}
	refs, err := h.police.UnitRefs(ctx)
	if err != nil {
		return nil, http.StatusInternalServerError, "could not load police units"
	}
	units, familyOf := planPublicUnits(sections, refs, distKeys)
	applied, err := h.police.ApplyPublicUnits(ctx, units, familyOf)
	if err != nil {
		return nil, http.StatusInternalServerError, "could not save police units"
	}
	summary["units"] = len(applied.IDs)
	summary["unitsCreated"] = applied.Created
	summary["unitsRemoved"] = applied.Removed
	if applied.Reassigned > 0 {
		summary["staffAssignmentsMoved"] = applied.Reassigned
	}
	if len(applied.Kept) > 0 {
		summary["unitsKeptForStaffAssignments"] = applied.Kept
	}

	// 3) Officers: each unit's block exactly. A block that could not be read
	// keeps the roster last read from it.
	failed, unavailable, posts := 0, 0, 0
	for i, sec := range sections {
		if !reads[i].ok {
			unavailable++
			continue
		}
		if _, err := h.police.ReplaceOfficers(ctx, applied.IDs[sec.Code], reads[i].officers); err != nil {
			failed++
		}
		if err := h.police.ReplaceUnitPosts(ctx, applied.IDs[sec.Code], reads[i].posts); err != nil {
			failed++
		}
		posts += len(reads[i].posts)
	}
	summary["posts"] = posts
	summary["officers"] = totalOfficers
	summary["ipsOfficers"] = ipsTotal
	summary["unitsFromPublicPages"] = readOK
	if unavailable > 0 {
		summary["unitsPublicPageUnavailable"] = unavailable
	}
	if failed > 0 {
		summary["failedUnits"] = failed
	}

	// 4) Fold IPS officers into the AIS roster, and drop IPS entries that only
	// an earlier police sync created and no roster lists any more.
	if res, err := h.police.ReconcilePoliceOfficers(ctx); err == nil {
		summary["aisOfficersAdded"] = res.OfficersAdded
		summary["aisLinked"] = res.Linked
		if res.Collisions > 0 {
			summary["aisNameCollisions"] = res.Collisions
		}
	}
	if n, err := h.police.PruneUnlistedPoliceIPSOfficers(ctx); err == nil && n > 0 {
		summary["aisOfficersRemoved"] = n
	}
	return summary, 0, ""
}

// planPublicUnits turns the public blocks into unit inputs. A block adopts
// the existing unit already tied to it, else the unit whose name is that
// block's (preferring a visible office with officers). familyOf maps every
// other unit to the block that covers it (a CB-CID branch → CB CID), so its
// staff assignments can move there.
func planPublicUnits(sections []livecontacts.PoliceSection, refs []store.PoliceUnitRef, distKeys map[string]int) ([]store.PublicUnitInput, map[int]string) {
	better := func(a, b store.PoliceUnitRef) bool {
		if a.Hidden != b.Hidden {
			return !a.Hidden
		}
		if a.Officers != b.Officers {
			return a.Officers > b.Officers
		}
		return a.ID < b.ID
	}
	bySection := map[string]store.PoliceUnitRef{}
	tied := map[string]bool{}
	for _, r := range refs {
		code := r.Section
		if code == "" {
			if s, ok := livecontacts.PoliceOwnSectionFor(r.Name); ok {
				code = s.Code
			}
		}
		if code == "" || tied[code] {
			continue
		}
		if r.Section != "" {
			bySection[code], tied[code] = r, true
			continue
		}
		if cur, ok := bySection[code]; !ok || better(r, cur) {
			bySection[code] = r
		}
	}
	units := make([]store.PublicUnitInput, 0, len(sections))
	adopted := map[int]bool{}
	for i, sec := range sections {
		name := cleanPoliceName(sec.Name)
		old, hasOld := bySection[sec.Code]
		revID := distKeys[normalizeForDistrict(name)]
		if revID == 0 && hasOld {
			revID = old.RevenueDistrictID
		}
		cls := policedata.ClassifyWing(name, revID != 0)
		if cls.UnitType != "District" && cls.UnitType != "City" {
			revID = 0
		}
		zone := ""
		if cls.UnitType == "District" {
			if zone = policedata.ZoneForDistrict(name); zone == "" && hasOld {
				zone = old.Zone
			}
		}
		in := store.PublicUnitInput{
			PoliceUnitInput: store.PoliceUnitInput{
				Name: name, UnitType: cls.UnitType, Category: cls.Category, Abbreviation: cls.Abbr,
				DisplayName: cls.DisplayName, Zone: zone, RevenueDistrictID: revID,
				SortOrder: policedata.SortWeight(cls.UnitType)*10000 + i,
			},
			Section: sec.Code,
		}
		if hasOld {
			in.AdoptID = old.ID
			adopted[old.ID] = true
		}
		units = append(units, in)
	}
	familyOf := map[int]string{}
	for _, r := range refs {
		if adopted[r.ID] {
			continue
		}
		if s, ok := livecontacts.PoliceSectionFor(r.Name); ok {
			familyOf[r.ID] = s.Code
		}
	}
	return units, familyOf
}

// SyncPolice syncs units + officers and folds IPS into the AIS roster. Admin-only.
func (h *PoliceHandler) SyncPolice(w http.ResponseWriter, r *http.Request) {
	summary, status, msg := h.runPoliceSync(r.Context())
	if status != 0 {
		httputil.WriteError(w, status, msg)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, summary)
}

// SyncAll runs the full Tamil Nadu Police sync in order so Stations, Offices and
// Officers cohere: units + officers (public Contact Us pages) → stations (OSM, with jurisdiction
// resolution) → reconcile officers to their physical station. Admin-only.
func (h *PoliceHandler) SyncAll(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	summary, status, msg := h.runPoliceSync(ctx)
	if status != 0 {
		httputil.WriteError(w, status, msg)
		return
	}
	if res, err := h.police.SyncStations(ctx); err == nil {
		summary["stationsSource"] = res.Source
		summary["stations"] = res.Upserted
		summary["stationsResolved"] = res.Resolved
		summary["stationsFallbackResolved"] = res.FallbackResolved
		summary["stationsUnresolved"] = res.Unresolved
	}
	// Station → office links are re-resolved by district; keep them off hidden duplicates.
	if _, err := h.police.HideDuplicateUnits(ctx); err != nil {
		summary["duplicateUnitsError"] = "could not re-apply the duplicate-office rule"
	}
	if reconcile, err := h.police.ReconcileOfficerStations(ctx); err == nil {
		summary["officersLinkedToStations"] = reconcile.Linked
		summary["officersUnlinked"] = reconcile.Unmatched
		summary["reconcile"] = map[string]any{
			"linked":     reconcile.Linked,
			"byMethod":   reconcile.ByMethod,
			"unmatched":  reconcile.Unmatched,
			"collisions": 0, // IPS collisions are in aisNameCollisions above
		}
	}
	// Re-link offices and stations to the official structure (new units, new stations).
	if mapping, err := h.police.ApplyStructureMapping(ctx); err == nil {
		summary["structureMapping"] = mapping
		h.structureCache.reset()
	} else {
		log.Printf("police structure mapping: %v", err)
	}
	httputil.WriteJSON(w, http.StatusOK, summary)
}

// unitPosts maps a block's posts to structure rows.
func unitPosts(posts []livecontacts.PolicePost) []policedata.UnitPost {
	out := make([]policedata.UnitPost, 0, len(posts))
	for _, p := range posts {
		out = append(out, policedata.UnitPost{
			Post: p.Post, Place: p.Place, SubDivision: p.SubDivision, Holder: stripIPSSuffix(p.Holder),
			Station: p.Station, Vacant: p.Vacant,
		})
	}
	return out
}

// publicRosterOfficers maps public Contact Us rows to roster entries. RTI role
// rows (no officer named) are left out; each person appears once per post.
func publicRosterOfficers(contacts []livecontacts.Contact) ([]store.PoliceOfficerInput, int) {
	var out []store.PoliceOfficerInput
	seen := map[string]bool{}
	ips := 0
	for _, c := range contacts {
		if c.Name == "" || strings.EqualFold(c.Name, c.Designation) {
			continue
		}
		isIPS := strings.Contains(strings.ToUpper(strings.ReplaceAll(c.Name, ".", "")), "IPS")
		name := stripIPSSuffix(c.Name)
		designation := c.Designation
		k := livecontacts.ContactKey(name, designation) + "|" + livecontacts.NormalizeKey(c.Office)
		if name == "" || seen[k] {
			continue
		}
		seen[k] = true
		if isIPS {
			ips++
		}
		rank := policedata.RankOrder(designation)
		in := store.PoliceOfficerInput{
			Name: name, Designation: designation, RankOrder: rank,
			IsCommand: policedata.IsCommand(rank), IsIPS: isIPS,
			Station: c.Office, SortOrder: len(out),
		}
		switch {
		case designation == "Station House Officer":
			in.PoliceStation = c.Office
		case rank == 11 && c.Office != "":
			// A DSP's "district" cell is the sub-division: mark it so it is
			// never linked to the same-named police station.
			in.Station = c.Office + " SD"
		}
		out = append(out, in)
	}
	return out, ips
}

// refreshRoster is the scheduled refresh's police part: units and officers
// from the public Contact Us pages, then the same follow-ups as the one-time
// rebuild (duplicate offices, officer↔station links, structure mapping).
// Stations (OpenStreetMap) are left to the manual full sync.
func (h *PoliceHandler) refreshRoster(ctx context.Context) (map[string]any, error) {
	summary, status, msg := h.runPoliceSync(ctx)
	if status != 0 {
		return nil, errors.New(msg)
	}
	if _, err := h.police.HideDuplicateUnits(ctx); err != nil {
		summary["duplicateUnitsError"] = "could not re-apply the duplicate-office rule"
	}
	if res, err := h.police.ReconcileOfficerStations(ctx); err == nil {
		summary["officersLinkedToStations"] = res.Linked
	}
	if _, err := h.police.ApplyStructureMapping(ctx); err == nil {
		h.structureCache.reset()
	} else {
		// The roster itself is saved; the mapping runs again on the next boot.
		log.Printf("police structure mapping: %v", err)
	}
	return summary, nil
}

// PublicRosterVersion records the one-time rebuild of the police units and
// officers from the public Contact Us pages only
// (RebuildRosterFromPublicPagesOnce). Bumped each time a DigiGov feed stopped
// being a source, so every deployment drops what it had taken from it, and on
// 2026-12-22 when the sync began to keep every post with its sub-division.
const PublicRosterVersion = "police-unit-posts-2026-12-22"

// RebuildRosterFromPublicPagesOnce re-syncs units and officers once, so a
// deployment's police directory comes from the public pages without waiting
// for an administrator to run the sync. It is recorded only when every block
// was read; otherwise it retries on the next boot.
func (h *PoliceHandler) RebuildRosterFromPublicPagesOnce(ctx context.Context) (map[string]any, error) {
	if h.public == nil {
		return nil, nil
	}
	done, err := h.police.DataRefreshApplied(ctx, PublicRosterVersion)
	if err != nil || done {
		return nil, err
	}
	summary, status, msg := h.runPoliceSync(ctx)
	if status != 0 {
		return nil, errors.New(msg)
	}
	if _, err := h.police.HideDuplicateUnits(ctx); err != nil {
		return summary, err
	}
	if res, err := h.police.ReconcileOfficerStations(ctx); err == nil {
		summary["officersLinkedToStations"] = res.Linked
	}
	if _, err := h.police.ApplyStructureMapping(ctx); err == nil {
		h.structureCache.reset()
	} else {
		// The roster itself is saved; the mapping runs again on the next boot.
		log.Printf("police structure mapping: %v", err)
	}
	if n, _ := summary["unitsFromPublicPages"].(int); n == 0 {
		return summary, errors.New("no unit was read from the public Contact Us pages")
	}
	if n, _ := summary["unitsPublicPageUnavailable"].(int); n > 0 {
		return summary, fmt.Errorf("%d units' public Contact Us blocks could not be read", n)
	}
	return summary, h.police.RecordDataRefresh(ctx, PublicRosterVersion, []string{
		livecontacts.PoliceContactPage, livecontacts.PoliceSpecialUnitContactPage, livecontacts.PoliceHQContactPage,
	})
}

// normalizeForDistrict strips police-specific suffixes before matching an org
// name to a revenue district via store.NormalizeName.
func normalizeForDistrict(name string) string {
	u := strings.ToUpper(strings.TrimSpace(name))
	for _, sfx := range []string{" CITY", " RURAL", " DISTRICT"} {
		u = strings.TrimSuffix(u, sfx)
	}
	u = strings.TrimSpace(u)
	// Portal-specific district aliases that the generic normaliser misses, so these
	// orgs classify as districts rather than landing in "Special units".
	switch u {
	case "TRICHY":
		u = "TIRUCHIRAPPALLI"
	case "SIVAGANGAI":
		u = "SIVAGANGA"
	}
	return store.NormalizeName(u)
}

// Shared with the live-contacts fetcher.
var (
	isVacantName    = livecontacts.IsVacantName
	cleanPoliceName = livecontacts.CleanPoliceName
	stripIPSSuffix  = livecontacts.StripIPSSuffix
)
