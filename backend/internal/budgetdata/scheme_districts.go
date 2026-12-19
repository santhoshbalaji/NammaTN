package budgetdata

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sync"
)

// District-wise money and delivery for two Union-funded schemes, as the Union
// ministries' own public MIS portals report it. Both files are dated
// snapshots: scripts/scheme-districts/{jjm,wdc}/build.py read the portals and
// refuse to write unless every reconciliation holds (the scripts' headers list
// them). The figures are entered by the State on the Union MIS and are not
// audited.
//
//go:embed scheme_districts_jjm.json
var schemeDistrictsJJMJSON []byte

//go:embed scheme_districts_wdc_pmksy.json
var schemeDistrictsWDCJSON []byte

// Scheme keys of GET /budget/scheme-districts/{scheme}.
const (
	SchemeJJM = "jjm"
	SchemeWDC = "wdc-pmksy"
)

// SchemeDistricts is one scheme's district snapshot. Exactly one of JJM and
// WDC is set, the one the Scheme names.
type SchemeDistricts struct {
	Scheme          string        `json:"scheme"`
	AsOf            string        `json:"asOf"`
	DepartmentSlugs []string      `json:"departmentSlugs"`
	JJM             *JJMDistricts `json:"jjm,omitempty"`
	WDC             *WDCDistricts `json:"wdc,omitempty"`
}

// ---- Jal Jeevan Mission -------------------------------------------------------

// JJMSource lists where each part was read.
type JJMSource struct {
	Coverage       string `json:"coverage"`
	CoverageReport string `json:"coverageReport"`
	DistrictSpend  string `json:"districtSpend"`
	StateFinance   string `json:"stateFinance"`
	CAG            string `json:"cag"`
}

// JJMState is rural tap-connection coverage for the whole State (households).
type JJMState struct {
	Households         int `json:"households"`
	WithTap            int `json:"withTap"`
	WithTapAtStart     int `json:"withTapAtStart"`
	HouseholdsApr2019  int `json:"householdsApr2019"`
	HouseholdsApr2020  int `json:"householdsApr2020"`
	DistrictsFull      int `json:"districtsFull"`
	DistrictsCertified int `json:"districtsCertified"`
	Villages           int `json:"villages"`
	VillagesFull       int `json:"villagesFull"`
	VillagesCertified  int `json:"villagesCertified"`
}

// JJMCumulative is the sum over the years on file (₹ crore).
type JJMCumulative struct {
	CentralReleaseCr float64 `json:"centralReleaseCr"`
	ExpTotalCr       float64 `json:"expTotalCr"`
}

// JJMYear is one financial year of the mission's State account (₹ crore),
// plus the spend tagged to a scheme in the district report (₹ lakh).
// StateReleaseCr is null before 2022-23, when the report printed no such column.
type JJMYear struct {
	FY               string   `json:"fy"`
	OpeningCr        float64  `json:"openingCr"`
	AllocationCr     float64  `json:"allocationCr"`
	CentralReleaseCr float64  `json:"centralReleaseCr"`
	StateReleaseCr   *float64 `json:"stateReleaseCr"`
	ExpCentralCr     float64  `json:"expCentralCr"`
	ExpStateCr       float64  `json:"expStateCr"`
	ExpTotalCr       float64  `json:"expTotalCr"`
	InterestCr       float64  `json:"interestCr"`
	OtherDepositsCr  float64  `json:"otherDepositsCr"`
	ClosingCr        float64  `json:"closingCr"`
	SchemeSpendLakh  float64  `json:"schemeSpendLakh"`
	Schemes          int      `json:"schemes"`
}

// JJMSpend is the spend booked to schemes in one district for one year (₹ lakh).
type JJMSpend struct {
	FY          string  `json:"fy"`
	Schemes     int     `json:"schemes"`
	CentralLakh float64 `json:"centralLakh"`
	StateLakh   float64 `json:"stateLakh"`
}

// JJMDistrict is one rural district (Chennai is urban and not in the mission).
type JJMDistrict struct {
	LGDCode           int        `json:"lgdCode"`
	Name              string     `json:"name"`
	SourceName        string     `json:"sourceName"`
	SourceCode        string     `json:"sourceCode"`
	Households        int        `json:"households"`
	WithTap           int        `json:"withTap"`
	WithTapAtStart    int        `json:"withTapAtStart"`
	Villages          int        `json:"villages"`
	VillagesFull      int        `json:"villagesFull"`
	VillagesCertified int        `json:"villagesCertified"`
	ReportedFull      bool       `json:"reportedFull"`
	Certified         bool       `json:"certified"`
	Spend             []JJMSpend `json:"spend"`
}

// JJMDistricts is the Jal Jeevan Mission snapshot.
type JJMDistricts struct {
	Source     JJMSource     `json:"source"`
	State      JJMState      `json:"state"`
	Cumulative JJMCumulative `json:"cumulative"`
	Years      []JJMYear     `json:"years"`
	Districts  []JJMDistrict `json:"districts"`
}

// ---- WDC-PMKSY 2.0 ------------------------------------------------------------

// WDCReport is one report of the portal a figure was read from.
type WDCReport struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	URL   string `json:"url"`
}

// WDCSource lists the portal and its reports.
type WDCSource struct {
	Portal  string      `json:"portal"`
	Reports []WDCReport `json:"reports"`
}

// WDCOutput is a physical target and what was achieved (hectares or numbers).
type WDCOutput struct {
	Code     string  `json:"code"`
	Label    string  `json:"label"`
	Unit     string  `json:"unit"`
	Target   float64 `json:"target"`
	Achieved float64 `json:"achieved"`
}

// WDCState is the State total across projects (cost in ₹ lakh, spend in ₹).
type WDCState struct {
	Projects                int         `json:"projects"`
	AreaHa                  float64     `json:"areaHa"`
	CostLakh                float64     `json:"costLakh"`
	CentralLakh             float64     `json:"centralLakh"`
	StateLakh               float64     `json:"stateLakh"`
	ExpenditureRs           int64       `json:"expenditureRs"`
	StateLevelExpenditureRs int64       `json:"stateLevelExpenditureRs"`
	PersonDays              int64       `json:"personDays"`
	Farmers                 int64       `json:"farmers"`
	FarmersWomen            int64       `json:"farmersWomen"`
	Outputs                 []WDCOutput `json:"outputs"`
}

// WDCYear is one financial year (₹). Release orders come from the Union's
// list of sanction orders; the central/state receipts are what the State's
// treasury passed on to the nodal agency (kept in the data and CSV only — the
// portal's own split looks mislabelled for 2022-23). ExpenditureLakh is null
// for 2021-22, which the portal's yearly report does not cover.
type WDCYear struct {
	FY              string   `json:"fy"`
	GoIReleaseRs    int64    `json:"goiReleaseRs"`
	CentralToSlnaRs int64    `json:"centralToSlnaRs"`
	StateToSlnaRs   int64    `json:"stateToSlnaRs"`
	ExpenditureLakh *float64 `json:"expenditureLakh"`
}

// WDCRelease is one Union release order.
type WDCRelease struct {
	FY         string `json:"fy"`
	SanctionNo string `json:"sanctionNo"`
	Date       string `json:"date"`
	AmountRs   int64  `json:"amountRs"`
}

// WDCLevels is spending (₹) by the level of the paying office.
type WDCLevels struct {
	District int64 `json:"district"`
	Block    int64 `json:"block"`
	Gram     int64 `json:"gram"`
	Village  int64 `json:"village"`
}

// WDCProject is one sanctioned watershed project, named as the portal names it.
type WDCProject struct {
	Name        string  `json:"name"`
	FY          string  `json:"fy"`
	Sanctioned  string  `json:"sanctioned"`
	AreaHa      float64 `json:"areaHa"`
	CostLakh    float64 `json:"costLakh"`
	CentralLakh float64 `json:"centralLakh"`
	StateLakh   float64 `json:"stateLakh"`
}

// WDCDistrict is one district with sanctioned projects.
type WDCDistrict struct {
	LGDCode            int          `json:"lgdCode"`
	Name               string       `json:"name"`
	SourceName         string       `json:"sourceName"`
	Projects           int          `json:"projects"`
	AreaHa             float64      `json:"areaHa"`
	CostLakh           float64      `json:"costLakh"`
	CentralLakh        float64      `json:"centralLakh"`
	StateLakh          float64      `json:"stateLakh"`
	ExpenditureRs      int64        `json:"expenditureRs"`
	ExpenditureByLevel WDCLevels    `json:"expenditureByLevel"`
	PersonDays         int64        `json:"personDays"`
	Farmers            int64        `json:"farmers"`
	FarmersWomen       int64        `json:"farmersWomen"`
	ProjectList        []WDCProject `json:"projectList"`
	Outputs            []WDCOutput  `json:"outputs"`
}

// WDCDistricts is the WDC-PMKSY 2.0 snapshot.
type WDCDistricts struct {
	Source      WDCSource     `json:"source"`
	State       WDCState      `json:"state"`
	Years       []WDCYear     `json:"years"`
	GoIReleases []WDCRelease  `json:"goiReleases"`
	Districts   []WDCDistrict `json:"districts"`
}

var (
	schemeOnce  sync.Once
	schemeFiles map[string]SchemeDistricts
	schemeErr   error
)

func loadSchemeDistricts() {
	schemeFiles = map[string]SchemeDistricts{}
	for _, f := range []struct {
		key  string
		data []byte
	}{{SchemeJJM, schemeDistrictsJJMJSON}, {SchemeWDC, schemeDistrictsWDCJSON}} {
		var head SchemeDistricts
		if err := json.Unmarshal(f.data, &head); err != nil {
			schemeErr = fmt.Errorf("decode %s district snapshot: %w", f.key, err)
			return
		}
		if head.Scheme != f.key || head.AsOf == "" || len(head.DepartmentSlugs) == 0 {
			schemeErr = fmt.Errorf("%s district snapshot: bad header %q", f.key, head.Scheme)
			return
		}
		switch f.key {
		case SchemeJJM:
			var body JJMDistricts
			if err := json.Unmarshal(f.data, &body); err != nil {
				schemeErr = fmt.Errorf("decode jjm snapshot: %w", err)
				return
			}
			head.JJM = &body
		case SchemeWDC:
			var body WDCDistricts
			if err := json.Unmarshal(f.data, &body); err != nil {
				schemeErr = fmt.Errorf("decode wdc snapshot: %w", err)
				return
			}
			head.WDC = &body
		}
		schemeFiles[f.key] = head
	}
}

// SchemeDistrictsData returns one scheme's snapshot; ok is false for an
// unknown scheme key.
func SchemeDistrictsData(scheme string) (SchemeDistricts, bool, error) {
	schemeOnce.Do(loadSchemeDistricts)
	if schemeErr != nil {
		return SchemeDistricts{}, false, schemeErr
	}
	s, ok := schemeFiles[scheme]
	return s, ok, nil
}

// SchemeDistrictsFor returns the snapshots a department's Budget tab shows
// (never nil).
func SchemeDistrictsFor(slug string) ([]SchemeDistricts, error) {
	out := []SchemeDistricts{}
	for _, key := range []string{SchemeJJM, SchemeWDC} {
		s, _, err := SchemeDistrictsData(key)
		if err != nil {
			return nil, err
		}
		for _, d := range s.DepartmentSlugs {
			if d == slug {
				out = append(out, s)
				break
			}
		}
	}
	return out, nil
}
