package budgetdata

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"sync"
)

// central_funds.json holds what the Union government gave Tamil Nadu in the
// last audited year, from CAG's Finance Accounts: the share of Union taxes and
// the grant groups booked in the State's accounts (Vol I, Statements 2 and 3)
// and the Government of India release for each scheme as CAG prints it from
// PFMS (Vol II, Appendix V(A)). Produced by
// scripts/central-funds/parse_appendix_va.py, which checks the releases
// against the printed section and grand totals and the grant groups against
// Statement 2.
//
//go:embed central_funds.json
var centralFundsJSON []byte

// CentralFundsScheme is one Appendix V(A) row as read (₹ lakh).
type CentralFundsScheme struct {
	Section         string  `json:"section"`
	Sl              int     `json:"sl"`
	Name            string  `json:"name"`
	ShortName       string  `json:"shortName"`
	DepartmentSlug  string  `json:"departmentSlug"`
	PDFPage         int     `json:"pdfPage"`
	ReleaseLakh     float64 `json:"releaseLakh"`
	ReleasePrevLakh float64 `json:"releasePrevLakh"`
	NotInPFMS       bool    `json:"notInPfms"`
}

// CentralFundsFile is the embedded file. Receipts are ₹ crore as
// [year, previous year].
type CentralFundsFile struct {
	Year                 string                `json:"year"`
	PrevYear             string                `json:"prevYear"`
	ReleasesURL          string                `json:"releasesUrl"`
	ReceiptsURL          string                `json:"receiptsUrl"`
	Statement2Page       int                   `json:"statement2Page"`
	Statement3Page       int                   `json:"statement3Page"`
	Receipts             map[string][2]float64 `json:"receipts"`
	ReleaseTotalLakh     float64               `json:"releaseTotalLakh"`
	ReleasePrevTotalLakh float64               `json:"releasePrevTotalLakh"`
	Schemes              []CentralFundsScheme  `json:"schemes"`
}

// CentralAmount is one figure for the year and the year before (₹ crore).
type CentralAmount struct {
	Year float64 `json:"year"`
	Prev float64 `json:"prev"`
}

// CentralReceipts is what the State's audited accounts booked from the Union
// (₹ crore). Grants = CSS + FinanceCommission + OtherTransfers;
// GSTCompensation is part of OtherTransfers.
type CentralReceipts struct {
	TaxShare          CentralAmount `json:"taxShare"`
	Grants            CentralAmount `json:"grants"`
	CSS               CentralAmount `json:"css"`
	FinanceCommission CentralAmount `json:"financeCommission"`
	OtherTransfers    CentralAmount `json:"otherTransfers"`
	GSTCompensation   CentralAmount `json:"gstCompensation"`
}

// CentralScheme is one Government of India scheme's release (₹ crore).
type CentralScheme struct {
	// Group is css (centrally sponsored schemes and central assistance),
	// financeCommission or otherTransfers.
	Group string `json:"group"`
	Name  string `json:"name"`
	// ShortName is a hand-written label for charts.
	ShortName      string  `json:"shortName"`
	DepartmentSlug string  `json:"departmentSlug"`
	Release        float64 `json:"release"`
	ReleasePrev    float64 `json:"releasePrev"`
	// NotInPFMS marks a release CAG footnotes as not reflected in PFMS.
	NotInPFMS bool   `json:"notInPfms"`
	PageURL   string `json:"pageUrl"`
}

// CentralFunds is the statewide picture, as served.
type CentralFunds struct {
	Year     string          `json:"year"`
	PrevYear string          `json:"prevYear"`
	Receipts CentralReceipts `json:"receipts"`
	// ReceiptsURL / GrantsURL open Statement 2 / Statement 3 of Volume I.
	ReceiptsURL string `json:"receiptsUrl"`
	GrantsURL   string `json:"grantsUrl"`
	// ReleasesURL opens Appendix V(A) of Volume II.
	ReleasesURL      string          `json:"releasesUrl"`
	ReleaseTotal     float64         `json:"releaseTotal"`
	ReleasePrevTotal float64         `json:"releasePrevTotal"`
	Schemes          []CentralScheme `json:"schemes"`
	// Estimates is what the current budget expects from the Union
	// (Finance Department, Publication No. 60) — estimates, not audited.
	Estimates CentralEstimates `json:"estimates"`
	// Direct is Union money paid straight to agencies, outside the State
	// budget (CAG Finance Accounts Vol II, Appendix VI; unaudited, per CAG).
	Direct DirectTransfers `json:"direct"`
}

// DepartmentCentralFunds is the schemes a department runs with Union money.
type DepartmentCentralFunds struct {
	Year             string          `json:"year"`
	PrevYear         string          `json:"prevYear"`
	ReleasesURL      string          `json:"releasesUrl"`
	Release          float64         `json:"release"`
	ReleasePrev      float64         `json:"releasePrev"`
	StateRelease     float64         `json:"stateRelease"`
	StateReleasePrev float64         `json:"stateReleasePrev"`
	Schemes          []CentralScheme `json:"schemes"`
	// Estimates is what the 2026-27 budget expects from the Union for the
	// department's schemes (Finance Department, Publication No. 60; estimates).
	Estimates DepartmentEstimates `json:"estimates"`
	// Direct is what the Union paid straight to agencies in the department's
	// field in the last accounts year, outside the State budget (CAG Finance
	// Accounts Vol II, Appendix VI; unaudited). A different measure from the
	// two above: never add them together.
	Direct DepartmentDirect `json:"direct"`
}

var (
	centralOnce sync.Once
	centralFile CentralFundsFile
	centralErr  error
)

// CentralFundsData returns the embedded file.
func CentralFundsData() (CentralFundsFile, error) {
	centralOnce.Do(func() {
		if err := json.Unmarshal(centralFundsJSON, &centralFile); err != nil {
			centralErr = fmt.Errorf("decode central funds: %w", err)
			return
		}
		if len(centralFile.Schemes) == 0 {
			centralErr = fmt.Errorf("central funds: no schemes")
		}
	})
	return centralFile, centralErr
}

// lakhToCrore converts and rounds to the paisa-of-a-crore the PDF prints.
func lakhToCrore(v float64) float64 { return math.Round(v) / 100 }

func pageURL(base string, page int) string { return base + "#page=" + strconv.Itoa(page) }

func centralGroup(section string) string {
	switch section {
	case "II":
		return "financeCommission"
	case "III":
		return "otherTransfers"
	}
	return "css"
}

func centralSchemes(f CentralFundsFile, keep func(CentralFundsScheme) bool) []CentralScheme {
	out := []CentralScheme{}
	for _, s := range f.Schemes {
		if !keep(s) {
			continue
		}
		out = append(out, CentralScheme{
			Group: centralGroup(s.Section), Name: s.Name, ShortName: s.ShortName, DepartmentSlug: s.DepartmentSlug,
			Release: lakhToCrore(s.ReleaseLakh), ReleasePrev: lakhToCrore(s.ReleasePrevLakh),
			NotInPFMS: s.NotInPFMS, PageURL: pageURL(f.ReleasesURL, s.PDFPage),
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Release != out[j].Release {
			return out[i].Release > out[j].Release
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func amount(f CentralFundsFile, key string) CentralAmount {
	v := f.Receipts[key]
	return CentralAmount{Year: v[0], Prev: v[1]}
}

// CentralFundsState returns the statewide picture, schemes by release, with
// the newest Publication No. 60 edition's estimates.
func CentralFundsState() (CentralFunds, error) {
	return CentralFundsStateFor("")
}

// CentralFundsStateFor is CentralFundsState with the estimates of one budget
// year's edition ("" for the newest; an error when none is on file).
func CentralFundsStateFor(estimatesYear string) (CentralFunds, error) {
	f, err := CentralFundsData()
	if err != nil {
		return CentralFunds{}, err
	}
	est, ok, err := CentralEstimatesStateFor(estimatesYear)
	if err != nil {
		return CentralFunds{}, err
	}
	if !ok {
		return CentralFunds{}, fmt.Errorf("central estimates: no edition for %s", estimatesYear)
	}
	direct, err := DirectTransfersState()
	if err != nil {
		return CentralFunds{}, err
	}
	return CentralFunds{
		Estimates: est, Direct: direct,
		Year: f.Year, PrevYear: f.PrevYear,
		Receipts: CentralReceipts{
			TaxShare: amount(f, "taxShare"), Grants: amount(f, "grants"), CSS: amount(f, "css"),
			FinanceCommission: amount(f, "financeCommission"), OtherTransfers: amount(f, "otherTransfers"),
			GSTCompensation: amount(f, "gstCompensation"),
		},
		ReceiptsURL:  pageURL(f.ReceiptsURL, f.Statement2Page),
		GrantsURL:    pageURL(f.ReceiptsURL, f.Statement3Page),
		ReleasesURL:  pageURL(f.ReleasesURL, f.Schemes[0].PDFPage),
		ReleaseTotal: lakhToCrore(f.ReleaseTotalLakh), ReleasePrevTotal: lakhToCrore(f.ReleasePrevTotalLakh),
		Schemes: centralSchemes(f, func(CentralFundsScheme) bool { return true }),
	}, nil
}

// CentralFundsFor returns the schemes mapped to a department (Schemes is
// empty when it runs none), with the newest estimates edition.
func CentralFundsFor(slug string) (DepartmentCentralFunds, error) {
	return CentralFundsForYear("", slug)
}

// CentralFundsForYear is CentralFundsFor with the estimates of one budget
// year's edition ("" for the newest).
func CentralFundsForYear(estimatesYear, slug string) (DepartmentCentralFunds, error) {
	f, err := CentralFundsData()
	if err != nil {
		return DepartmentCentralFunds{}, err
	}
	out := DepartmentCentralFunds{
		Year: f.Year, PrevYear: f.PrevYear, ReleasesURL: pageURL(f.ReleasesURL, f.Schemes[0].PDFPage),
		StateRelease: lakhToCrore(f.ReleaseTotalLakh), StateReleasePrev: lakhToCrore(f.ReleasePrevTotalLakh),
		Schemes: centralSchemes(f, func(s CentralFundsScheme) bool { return slug != "" && s.DepartmentSlug == slug }),
	}
	var rel, prev float64
	for _, s := range f.Schemes {
		if slug != "" && s.DepartmentSlug == slug {
			rel += s.ReleaseLakh
			prev += s.ReleasePrevLakh
		}
	}
	out.Release, out.ReleasePrev = lakhToCrore(rel), lakhToCrore(prev)
	if out.Estimates, out.Direct, err = DepartmentTransfersFor(estimatesYear, slug); err != nil {
		return DepartmentCentralFunds{}, err
	}
	return out, nil
}
