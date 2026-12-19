// Package budgetdata embeds figures extracted from the official Tamil Nadu
// Revised Budget Estimate (RBE) 2026-27 demand books published by the Finance
// Department (financedept.tn.gov.in). It is reference data: regenerate it with
// scripts/budget-demand-books/ when a new budget is published, never edit it by
// hand.
package budgetdata

import (
	_ "embed"
	"fmt"
	"math"
)

// Amounts is one gross revenue / capital / loan split of a demand (₹ crore).
type Amounts struct {
	Revenue float64 `json:"revenue"`
	Capital float64 `json:"capital"`
	Loan    float64 `json:"loan"`
	Total   float64 `json:"total"`
}

// NetTotals is a demand's net expenditure (after recoveries) in the columns
// its book prints (₹ crore). Values, keyed by FigureColumn.Key, is the
// year-agnostic form; the four named fields are the RBE 2026-27 book's columns
// and are kept for existing readers (filled only where the book has that
// column).
type NetTotals struct {
	Accounts2024_25 float64            `json:"accounts2024_25"`
	RE2025_26       float64            `json:"re2025_26"`
	IBE2026_27      float64            `json:"ibe2026_27"`
	RBE2026_27      float64            `json:"rbe2026_27"`
	Values          map[string]float64 `json:"values,omitempty"`
}

// Value returns the figure in the column with the key (0 when absent).
func (n NetTotals) Value(key string) float64 { return n.Values[key] }

// legacyDemandColumns are the columns of the RBE 2026-27 books, whose figures
// the embedded file carries as named fields.
var legacyDemandColumns = []FigureColumn{
	NewColumn(StageAccounts, "2024-25"), NewColumn(StageRE, "2025-26"),
	NewColumn(StageIBE, "2026-27"), NewColumn(StageRBE, "2026-27"),
}

// legacyNet maps the named fields to and from their column keys.
func legacyNet(n *NetTotals) map[string]*float64 {
	return map[string]*float64{
		"accounts_2024_25": &n.Accounts2024_25, "re_2025_26": &n.RE2025_26,
		"ibe_2026_27": &n.IBE2026_27, "rbe_2026_27": &n.RBE2026_27,
	}
}

// normalizeNet fills Values from the named fields (legacy file) or the named
// fields from Values (a file that carries columns).
func normalizeNet(n *NetTotals, legacy bool) {
	named := legacyNet(n)
	if legacy {
		n.Values = make(map[string]float64, len(named))
		for _, c := range legacyDemandColumns {
			n.Values[c.Key] = *named[c.Key]
		}
		return
	}
	for k, p := range named {
		if v, ok := n.Values[k]; ok {
			*p = v
		}
	}
}

// MajorHead is one row of the book's "Net Expenditure" table.
type MajorHead struct {
	Code string `json:"code"`
	Name string `json:"name"`
	NetTotals
}

// Unit is one head of department inside a demand, with its gross RBE amounts.
type Unit struct {
	Code    string   `json:"code"`
	Name    string   `json:"name"`
	Voted   *Amounts `json:"voted"`
	Charged *Amounts `json:"charged"`
	Pages   string   `json:"pages"`
}

// Total is the unit's voted + charged gross total.
func (u Unit) Total() float64 { return amountTotal(u.Voted) + amountTotal(u.Charged) }

// Demand is one demand for grants as printed in its RBE 2026-27 book.
type Demand struct {
	DemandNo   int         `json:"demandNo"`
	Title      string      `json:"title"`
	SourceURL  string      `json:"sourceUrl"`
	GrossPage  int         `json:"grossPage"`
	Voted      *Amounts    `json:"voted"`
	Charged    *Amounts    `json:"charged"`
	Net        NetTotals   `json:"net"`
	MajorHeads []MajorHead `json:"majorHeads"`
	Units      []Unit      `json:"units"`
}

// Gross is the voted + charged gross RBE split.
func (d Demand) Gross() Amounts {
	var a Amounts
	for _, p := range []*Amounts{d.Voted, d.Charged} {
		if p == nil {
			continue
		}
		a.Revenue += p.Revenue
		a.Capital += p.Capital
		a.Loan += p.Loan
		a.Total += p.Total
	}
	return a
}

// NetSplit splits one net column into revenue (major heads 2xxx/3xxx), capital
// (4xxx/5xxx) and loans (6xxx/7xxx) by the government accounting code ranges.
func (d Demand) NetSplit(col func(NetTotals) float64) Amounts {
	var a Amounts
	for _, h := range d.MajorHeads {
		v := col(h.NetTotals)
		if len(h.Code) == 0 {
			continue
		}
		switch h.Code[0] {
		case '2', '3':
			a.Revenue += v
		case '4', '5':
			a.Capital += v
		case '6', '7':
			a.Loan += v
		}
		a.Total += v
	}
	return a
}

// Book is the whole embedded dataset.
type Book struct {
	FiscalYear string `json:"fiscalYear"`
	Version    string `json:"version"`
	UnitNote   string `json:"unitNote"`
	// Columns are the net-expenditure columns the books print, in order. A
	// file without them is an RBE 2026-27 file (legacyDemandColumns).
	Columns []FigureColumn `json:"columns,omitempty"`
	Demands []Demand       `json:"demands"`
}

// HeadlineColumn is the book's own budget column (its last one, e.g.
// "RBE 2026-27" or "BE 2027-28").
func (b Book) HeadlineColumn() FigureColumn {
	if len(b.Columns) == 0 {
		return FigureColumn{}
	}
	return b.Columns[len(b.Columns)-1]
}

// normalize derives the column metadata and keyed values for a legacy file,
// and the named fields for a file that carries columns.
func (b *Book) normalize() error {
	legacy := len(b.Columns) == 0
	if legacy {
		b.Columns = cloneColumns(legacyDemandColumns)
	}
	for i := range b.Demands {
		d := &b.Demands[i]
		nets := []*NetTotals{&d.Net}
		for j := range d.MajorHeads {
			nets = append(nets, &d.MajorHeads[j].NetTotals)
		}
		for _, n := range nets {
			normalizeNet(n, legacy)
			for k := range n.Values {
				if keyIndex(b.Columns, k) < 0 {
					return fmt.Errorf("demand %d: value for unknown column %q", d.DemandNo, k)
				}
			}
		}
	}
	return nil
}

// DemandBooks returns the newest demand-book edition on file (see
// DemandBooksFor for one year's). Every edition is validated on load: every
// head-of-department breakdown must reconcile to its demand's gross total,
// and every gross split must add up.
func DemandBooks() (Book, error) {
	fy, err := latest(DemandBookYears())
	if err != nil {
		return Book{}, err
	}
	b, _, err := DemandBooksFor(fy)
	return b, err
}

func validate(b Book) error {
	if len(b.Demands) == 0 {
		return fmt.Errorf("demand books: empty dataset")
	}
	for _, d := range b.Demands {
		g := d.Gross()
		if math.Abs(g.Revenue+g.Capital+g.Loan-g.Total) > 0.001 {
			return fmt.Errorf("demand %d: gross split does not add up", d.DemandNo)
		}
		if len(d.Units) > 0 {
			var ut float64
			for _, u := range d.Units {
				ut += u.Total()
			}
			if math.Abs(ut-g.Total) > 0.01 {
				return fmt.Errorf("demand %d: units %.4f != gross %.4f", d.DemandNo, ut, g.Total)
			}
		}
	}
	return nil
}

func amountTotal(a *Amounts) float64 {
	if a == nil {
		return 0
	}
	return a.Total
}

//go:embed cag_mki_snapshot.json
var cagMKISnapshot []byte

// CAGMonthlySnapshot returns the embedded CAG Monthly Key Indicator reports
// (regenerate with `go run ./cmd/cag-mki-snapshot 2026`). The server also
// refreshes them from CAG at runtime; this snapshot makes a fresh database
// correct without network access.
func CAGMonthlySnapshot() []byte { return cagMKISnapshot }
