// Package hrmdata holds the committed, curated HRM seed datasets (real AIS
// (IAS/IPS/IFS) officer postings + real departmental staff-strength figures)
// as embedded JSON, per docs/nrd-hrm-departmental-portals.md §3.2/§7: every
// figure here is sourced and dated, never fabricated or estimated. This is a
// leaf package — it has no dependency on internal/store or internal/handler —
// so both may import it without an import cycle.
package hrmdata

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed ais_officers.json
var aisOfficersRaw []byte

//go:embed staff_strength.json
var staffStrengthRaw []byte

// SeedOfficer is one AIS (IAS/IPS/IFS) officer's current posting, as published
// by the source portal. DepartmentSlug is the already-resolved owning
// department (see hrmsync.ResolveDepartmentSlug for how it was derived from
// CurrentPosting) — left "" where the posting is on a PSU/GoI deputation or
// otherwise outside the 43 secretariat departments, per §7 (never guess).
type SeedOfficer struct {
	Name           string `json:"name"`
	Service        string `json:"service"` // IAS | IPS | IFS
	BatchYear      int    `json:"batchYear,omitempty"`
	HomeState      string `json:"homeState,omitempty"`
	Designation    string `json:"designation,omitempty"`
	CurrentPosting string `json:"currentPosting,omitempty"`
	DepartmentSlug string `json:"departmentSlug,omitempty"`
}

type aisOfficersFile struct {
	Source   string        `json:"source"`
	AsOf     string        `json:"asOf"`
	Officers []SeedOfficer `json:"officers"`
}

// SeedCadreRow is one department's per-service sanctioned/filled cadre-
// strength figure, as published by the source document (docs/nrd-hrm-
// departmental-portals.md §3.2/§10.2 — CAG "Sanctioned Strength & Men in
// Position" statements, department strength returns).
type SeedCadreRow struct {
	DepartmentSlug string `json:"departmentSlug"`
	CadreType      string `json:"cadreType"` // 'ais' | 'state' | 'subordinate'
	Service        string `json:"service"`
	Sanctioned     int    `json:"sanctioned"`
	Filled         int    `json:"filled"`
}

type staffStrengthFile struct {
	Source string         `json:"source"`
	AsOf   string         `json:"asOf"`
	Rows   []SeedCadreRow `json:"rows"`
}

var (
	aisOfficersData   aisOfficersFile
	staffStrengthData staffStrengthFile
)

func init() {
	if err := json.Unmarshal(aisOfficersRaw, &aisOfficersData); err != nil {
		panic(fmt.Sprintf("hrmdata: invalid ais_officers.json: %v", err))
	}
	if err := json.Unmarshal(staffStrengthRaw, &staffStrengthData); err != nil {
		panic(fmt.Sprintf("hrmdata: invalid staff_strength.json: %v", err))
	}
}

// IASOfficers returns the committed roster of real AIS officer postings
// (currently all IAS; the field name mirrors the seed file's dominant
// service, but every row's own Service field is authoritative).
func IASOfficers() []SeedOfficer { return aisOfficersData.Officers }

// AISOfficersSource / AISOfficersAsOf cite the ais_officers.json dataset.
func AISOfficersSource() string { return aisOfficersData.Source }
func AISOfficersAsOf() string   { return aisOfficersData.AsOf }

// StaffStrength returns the committed roster of real departmental cadre-
// strength rows (sanctioned/filled, per department/cadre-type/service).
func StaffStrength() []SeedCadreRow { return staffStrengthData.Rows }

// StaffStrengthSource / StaffStrengthAsOf cite the staff_strength.json dataset.
func StaffStrengthSource() string { return staffStrengthData.Source }
func StaffStrengthAsOf() string   { return staffStrengthData.AsOf }
