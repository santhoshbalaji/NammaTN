package budgetdata

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"strings"

	"nammatn/backend/internal/budgetyear"
)

// budget_announcement_candidates_<yyyy>_<yy>.json hold announcements drafted
// from a year's budget speech, one file per budget year (the year in the file
// name is every row's fiscalYear). They are candidates only: the server
// imports them as pending and a staff member checks each against the speech
// page before it becomes a public budget announcement.
//
// The 2026-27 file stays empty: that year's announcements are Go seeds.
//
//go:embed budget_announcement_candidates_*.json
var announcementCandidateFS embed.FS

// SeededAnnouncementYear is the budget year whose announcements are seeded in
// code (store.Seed); the candidate queue never writes to it.
const SeededAnnouncementYear = "2026-27"

// Units an amount may be stated in. The public register is in ₹ crore.
const (
	UnitINRCrore = "INR crore"
	UnitINRLakh  = "INR lakh"
)

// AnnouncementAmount is a figure with the unit the speech states it in.
type AnnouncementAmount struct {
	Value float64 `json:"value"`
	Unit  string  `json:"unit"`
}

// Crore is the amount in ₹ crore, or nil when there is none.
func (a *AnnouncementAmount) Crore() *float64 {
	if a == nil {
		return nil
	}
	v := a.Value
	if a.Unit == UnitINRLakh {
		v /= 100
	}
	return &v
}

// AnnouncementCandidate is one announcement drafted from a budget speech.
type AnnouncementCandidate struct {
	FiscalYear string `json:"fiscalYear"`
	// RegistryID identifies the announcement within its year ("A-001"); it
	// must not change once the candidate has been committed.
	RegistryID       string `json:"registryId"`
	DepartmentSlug   string `json:"departmentSlug"`
	DepartmentGroup  string `json:"departmentGroup"`
	DemandNo         int    `json:"demandNo"`
	Title            string `json:"title"`
	AnnouncementType string `json:"announcementType"`
	TargetScope      string `json:"targetScope"`
	Geography        string `json:"geography"`
	// DistrictSlugs are the districts the speech names; no amount is split
	// between them.
	DistrictSlugs        []string `json:"districtSlugs"`
	DistrictMappingBasis string   `json:"districtMappingBasis"`
	DistrictMappingNote  string   `json:"districtMappingNote"`
	// CurrentYearAmount is State money the speech provides in this budget
	// year; TotalProjectCost is a whole-project or multi-year figure. Either
	// is null when the speech states none.
	CurrentYearAmount *AnnouncementAmount `json:"currentYearAmount"`
	TotalProjectCost  *AnnouncementAmount `json:"totalProjectCost"`
	// NonAdditive marks a total that repeats money counted elsewhere.
	NonAdditive bool `json:"nonAdditive"`
	// ReconciliationNote says why an amount differs from the demand book.
	ReconciliationNote string `json:"reconciliationNote"`
	SpeechReference    string `json:"speechReference"`
	SourceURL          string `json:"sourceUrl"`
	// Page is the PDF page of SourceURL the announcement is on.
	Page int `json:"page"`
	// SourceText is the speech text it was drafted from (for the reviewer).
	SourceText string `json:"sourceText"`
}

var registryIDRe = regexp.MustCompile(`^A-\d{3}(-[A-Z])?$`)

var districtMappingBases = map[string]bool{
	"explicit_all_districts": true, "explicit_districts": true, "named_route_endpoints": true, "named_city": true,
	"named_place": true, "named_places": true, "resolved_named_place": true, "resolved_named_places": true,
}

// Validate rejects a malformed candidate before it reaches the queue.
func (c AnnouncementCandidate) Validate() error {
	id := c.FiscalYear + " " + c.RegistryID
	switch {
	case !budgetyear.Valid(c.FiscalYear):
		return fmt.Errorf("%s: fiscalYear is not a fiscal year", id)
	case c.FiscalYear == SeededAnnouncementYear:
		return fmt.Errorf("%s: %s announcements are seeded in code", id, SeededAnnouncementYear)
	case !registryIDRe.MatchString(c.RegistryID):
		return fmt.Errorf("%s: registryId must look like A-001", id)
	case strings.TrimSpace(c.Title) == "" || c.DepartmentSlug == "":
		return fmt.Errorf("%s: title and departmentSlug are required", id)
	case !officialTNURL(c.SourceURL):
		return fmt.Errorf("%s: sourceUrl %q is not an official tn.gov.in https URL", id, c.SourceURL)
	case c.Page < 1:
		return fmt.Errorf("%s: page is required", id)
	case c.DemandNo < 0:
		return fmt.Errorf("%s: bad demandNo", id)
	}
	for _, a := range []*AnnouncementAmount{c.CurrentYearAmount, c.TotalProjectCost} {
		if err := a.validate(); err != nil {
			return fmt.Errorf("%s: %w", id, err)
		}
	}
	if len(c.DistrictSlugs) > 0 && (!districtMappingBases[c.DistrictMappingBasis] || c.DistrictMappingNote == "") {
		return fmt.Errorf("%s: named districts need a known districtMappingBasis and a districtMappingNote", id)
	}
	return nil
}

func (a *AnnouncementAmount) validate() error {
	switch {
	case a == nil:
		return nil
	case a.Unit != UnitINRCrore && a.Unit != UnitINRLakh:
		return fmt.Errorf("an amount needs its unit (%q or %q)", UnitINRCrore, UnitINRLakh)
	case a.Value <= 0:
		return errors.New("an amount must be above zero")
	}
	return nil
}

// Hash covers everything a reviewer checks; a change sends it back to pending.
func (c AnnouncementCandidate) Hash() string {
	if len(c.DistrictSlugs) == 0 {
		c.DistrictSlugs = nil // [] and null are the same content
	}
	c.SourceText = "" // a reviewing aid, never published
	b, _ := json.Marshal(c)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// AnnouncementCandidates returns the embedded candidates of every year.
func AnnouncementCandidates() ([]AnnouncementCandidate, error) {
	return ReadAnnouncementCandidates(announcementCandidateFS)
}

// ReadAnnouncementCandidates reads and validates every candidate file in the
// root of fsys (the embedded files, or a test's fixtures).
func ReadAnnouncementCandidates(fsys fs.FS) ([]AnnouncementCandidate, error) {
	all := []AnnouncementCandidate{}
	seen := map[string]bool{}
	err := readYearFiles(fsys, "budget_announcement_candidates_", func(name, year string, raw []byte) error {
		var cs []AnnouncementCandidate
		if err := json.Unmarshal(raw, &cs); err != nil {
			return fmt.Errorf("decode %s: %w", name, err)
		}
		for _, c := range cs {
			if c.FiscalYear != year {
				return fmt.Errorf("%s: %s has fiscalYear %q, want %q", name, c.RegistryID, c.FiscalYear, year)
			}
			if err := c.Validate(); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			if k := year + " " + c.RegistryID; seen[k] {
				return fmt.Errorf("%s: duplicate registryId %s", name, c.RegistryID)
			} else {
				seen[k] = true
			}
			all = append(all, c)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return all, nil
}
