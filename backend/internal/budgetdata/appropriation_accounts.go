package budgetdata

import (
	"embed"
	"encoding/json"
	"fmt"
	"sort"
	"sync"

	"nammatn/backend/internal/cagappropriation"
)

// appropriation_accounts_<year>.json are CAG's audited Appropriation Accounts
// for Tamil Nadu, one file per edition, produced by
// cmd/cag-appropriation-snapshot from the official PDF. Every grant was
// cross-checked against CAG's summary and the summary against its printed
// Grand Total when the file was generated. Amounts are ₹ thousand, as printed.
//
//go:embed appropriation_accounts_*.json
var appropriationFS embed.FS

// AppropriationSnapshot is one edition.
type AppropriationSnapshot struct {
	Year        string `json:"year"`
	SourceURL   string `json:"sourceUrl"`
	ListingURL  string `json:"listingUrl"`
	Unit        string `json:"unit"`
	GeneratedAt string `json:"generatedAt"`
	// ReadByOCR marks an edition CAG published only as scanned pages; its
	// text came from OCR plus image-checked corrections
	// (scripts/cag-appropriation-ocr) and passed the same cross-checks.
	ReadByOCR bool `json:"readByOcr,omitempty"`
	// Transcribed marks a scanned edition too poor for OCR (2014-15 is a
	// 72-ppi scan): its figures were typed from the page images and pass
	// the same cross-checks.
	Transcribed bool `json:"transcribed,omitempty"`
	cagappropriation.Accounts
}

var (
	appropriationOnce sync.Once
	appropriation     map[string]AppropriationSnapshot
	appropriationErr  error
)

func loadAppropriation() {
	appropriation = map[string]AppropriationSnapshot{}
	files, err := appropriationFS.ReadDir(".")
	if err != nil {
		appropriationErr = err
		return
	}
	for _, f := range files {
		raw, err := appropriationFS.ReadFile(f.Name())
		if err != nil {
			appropriationErr = err
			return
		}
		var s AppropriationSnapshot
		if err := json.Unmarshal(raw, &s); err != nil {
			appropriationErr = fmt.Errorf("decode %s: %w", f.Name(), err)
			return
		}
		if s.Year == "" || len(s.Grants) == 0 || s.Unit != "INR thousand" {
			appropriationErr = fmt.Errorf("%s: incomplete snapshot", f.Name())
			return
		}
		appropriation[s.Year] = s
	}
}

// AppropriationYears lists the editions on file, newest first.
func AppropriationYears() ([]string, error) {
	appropriationOnce.Do(loadAppropriation)
	if appropriationErr != nil {
		return nil, appropriationErr
	}
	years := make([]string, 0, len(appropriation))
	for y := range appropriation {
		years = append(years, y)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(years)))
	return years, nil
}

// Appropriation returns one edition (ok=false when it is not on file).
func Appropriation(year string) (AppropriationSnapshot, bool, error) {
	appropriationOnce.Do(loadAppropriation)
	if appropriationErr != nil {
		return AppropriationSnapshot{}, false, appropriationErr
	}
	s, ok := appropriation[year]
	return s, ok, nil
}

// Grant returns one grant of the edition by key ("1"–"55",
// cagappropriation.KeyDebtCharges, cagappropriation.KeyDebtRepayment).
func (s AppropriationSnapshot) Grant(key string) (cagappropriation.Grant, bool) {
	for _, g := range s.Grants {
		if g.Key == key {
			return g, true
		}
	}
	return cagappropriation.Grant{}, false
}
