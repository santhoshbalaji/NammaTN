package policedata

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// The police.tn.gov.in DigiGov directory (/contactUs/getDistrict) lists a
// second organisation under the very same name for a few districts (ERODE,
// RAMANATHAPURAM, SIVAGANGAI, THENI, THE NILGIRIS — org IDs 70027258–70027262,
// seen 17 Nov 2026). Each carries at most one officer (a Deputy Superintendent
// with no posting) and no station list, while the original organisation carries
// the district's full roster and its stations. Citizens should see one office
// per real unit, so the second organisation is kept (its official org ID stays
// traceable) but hidden behind the main one.
//
// The rule is generic and re-applied after every sync and on boot, so the
// duplicate never comes back: offices with the same name (case and spacing
// folded) and the same unit type form a group; the one with the most officers
// (then most stations, then the oldest — lowest — org ID) is the office shown,
// and the rest point at it.

// UnitRef is the slice of a police_units row the duplicate rule needs.
type UnitRef struct {
	ID       int
	OrgID    string
	Name     string
	UnitType string
	Officers int
	Stations int
}

// DuplicateOf is one hidden office and the office it duplicates.
type DuplicateOf struct {
	ID        int
	PrimaryID int
	Reason    string
}

// DuplicateKey is the grouping key: folded name + unit type.
func DuplicateKey(name, unitType string) string {
	n := strings.Join(strings.Fields(strings.ToUpper(name)), " ")
	if n == "" {
		return ""
	}
	return n + "|" + strings.ToUpper(strings.TrimSpace(unitType))
}

// orgNum orders org IDs numerically when they are numeric (DigiGov IDs are).
func orgNum(id string) int64 {
	n, err := strconv.ParseInt(strings.TrimSpace(id), 10, 64)
	if err != nil {
		return 1<<62 - 1
	}
	return n
}

// DuplicateUnits returns the offices to hide (sorted by ID). Offices with a
// unique name + type are untouched.
func DuplicateUnits(units []UnitRef) []DuplicateOf {
	groups := map[string][]UnitRef{}
	for _, u := range units {
		if k := DuplicateKey(u.Name, u.UnitType); k != "" {
			groups[k] = append(groups[k], u)
		}
	}
	var out []DuplicateOf
	for _, g := range groups {
		if len(g) < 2 {
			continue
		}
		sort.SliceStable(g, func(a, b int) bool {
			if g[a].Officers != g[b].Officers {
				return g[a].Officers > g[b].Officers
			}
			if g[a].Stations != g[b].Stations {
				return g[a].Stations > g[b].Stations
			}
			if oa, ob := orgNum(g[a].OrgID), orgNum(g[b].OrgID); oa != ob {
				return oa < ob
			}
			return g[a].ID < g[b].ID
		})
		p := g[0]
		for _, d := range g[1:] {
			out = append(out, DuplicateOf{
				ID:        d.ID,
				PrimaryID: p.ID,
				Reason: fmt.Sprintf("police.tn.gov.in lists a second %s organisation (org %s, %d officer(s), %d station(s)) beside org %s (%d officers); shown as one office.",
					strings.ToUpper(strings.TrimSpace(d.Name)), d.OrgID, d.Officers, d.Stations, p.OrgID, p.Officers),
			})
		}
	}
	sort.Slice(out, func(a, b int) bool { return out[a].ID < out[b].ID })
	return out
}
