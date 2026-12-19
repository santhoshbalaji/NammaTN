package industrydata

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
)

// The organisation of the two industry departments — Industries, Investment
// Promotion & Commerce (IIP&C) and MSME — and the agencies under each, as
// published in their 2026-27 Policy Notes. No officer names: the notes do not
// name the heads of the agencies.
//
//go:embed structure_2026_27.json
var structureJSON []byte

// StructureUnit is a sub-unit an agency publishes a count for (e.g. the 38
// District Industries Centres).
type StructureUnit struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
	Pages string `json:"pages"`
}

// StructureAgency is one body under a department.
type StructureAgency struct {
	Slug     string          `json:"slug"`
	Name     string          `json:"name"`
	Abbr     string          `json:"abbr,omitempty"`
	Kind     string          `json:"kind"`
	Function string          `json:"function"`
	URL      string          `json:"url,omitempty"`
	Pages    string          `json:"pages"`
	Units    []StructureUnit `json:"units,omitempty"`
}

// StructureDepartment is a Secretariat department and its agencies.
type StructureDepartment struct {
	Slug        string            `json:"slug"`
	Name        string            `json:"name"`
	Abbr        string            `json:"abbr,omitempty"`
	Function    string            `json:"function"`
	URL         string            `json:"url,omitempty"`
	SourceTitle string            `json:"sourceTitle"`
	SourceURL   string            `json:"sourceUrl"`
	SourcePage  string            `json:"sourcePage"`
	Agencies    []StructureAgency `json:"agencies"`
}

// Structure is the whole published structure.
type Structure struct {
	NoteYear       string                `json:"noteYear"`
	Retrieved      string                `json:"retrieved"`
	PageConvention string                `json:"pageConvention"`
	Departments    []StructureDepartment `json:"departments"`
}

type rawUnit struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
	Pages string `json:"pages"`
}

type rawAgency struct {
	Slug     string    `json:"slug"`
	Name     string    `json:"name"`
	Abbr     string    `json:"abbr"`
	Kind     string    `json:"kind"`
	Function string    `json:"function"`
	URL      string    `json:"url"`
	Pages    string    `json:"pages"`
	Units    []rawUnit `json:"units"`
}

type rawDepartment struct {
	Slug        string      `json:"slug"`
	Name        string      `json:"name"`
	Abbr        string      `json:"abbr"`
	Function    string      `json:"function"`
	URL         string      `json:"url"`
	SourceTitle string      `json:"source_title"`
	SourceURL   string      `json:"source_url"`
	SourcePage  string      `json:"source_page"`
	Agencies    []rawAgency `json:"agencies"`
}

type rawStructure struct {
	NoteYear       string          `json:"note_year"`
	Retrieved      string          `json:"retrieved"`
	PageConvention string          `json:"page_convention"`
	Departments    []rawDepartment `json:"departments"`
}

var (
	structureOnce sync.Once
	structureVal  Structure
	structureErr  error
)

// AgencyKinds are the agency kinds the structure uses.
var AgencyKinds = map[string]bool{
	"agency": true, "corporation": true, "undertaking": true,
	"directorate": true, "institute": true, "mission": true,
}

// LoadStructure returns the embedded, validated department structure.
func LoadStructure() (Structure, error) {
	structureOnce.Do(func() { structureVal, structureErr = parseStructure(structureJSON) })
	return structureVal, structureErr
}

func parseStructure(raw []byte) (Structure, error) {
	var in rawStructure
	if err := json.Unmarshal(raw, &in); err != nil {
		return Structure{}, fmt.Errorf("industry structure: %w", err)
	}
	out := Structure{NoteYear: in.NoteYear, Retrieved: in.Retrieved, PageConvention: in.PageConvention}
	seen := map[string]bool{}
	for _, d := range in.Departments {
		if d.Slug == "" || d.Name == "" || !strings.HasPrefix(d.SourceURL, "https://") || d.SourcePage == "" {
			return Structure{}, fmt.Errorf("industry structure: department %q needs slug, name, https source and page", d.Slug)
		}
		dep := StructureDepartment{Slug: d.Slug, Name: d.Name, Abbr: d.Abbr, Function: d.Function, URL: d.URL,
			SourceTitle: d.SourceTitle, SourceURL: d.SourceURL, SourcePage: d.SourcePage, Agencies: []StructureAgency{}}
		for _, a := range d.Agencies {
			if a.Slug == "" || a.Name == "" || a.Function == "" || a.Pages == "" || !AgencyKinds[a.Kind] {
				return Structure{}, fmt.Errorf("industry structure: agency %q is incomplete", a.Slug)
			}
			if seen[a.Slug] {
				return Structure{}, fmt.Errorf("industry structure: duplicate agency %q", a.Slug)
			}
			if a.URL != "" && !strings.HasPrefix(a.URL, "https://") {
				return Structure{}, fmt.Errorf("industry structure: agency %q url must be https", a.Slug)
			}
			seen[a.Slug] = true
			ag := StructureAgency{Slug: a.Slug, Name: a.Name, Abbr: a.Abbr, Kind: a.Kind, Function: a.Function, URL: a.URL, Pages: a.Pages}
			for _, u := range a.Units {
				ag.Units = append(ag.Units, StructureUnit(u))
			}
			dep.Agencies = append(dep.Agencies, ag)
		}
		out.Departments = append(out.Departments, dep)
	}
	if len(out.Departments) == 0 {
		return Structure{}, fmt.Errorf("industry structure: no departments")
	}
	return out, nil
}
