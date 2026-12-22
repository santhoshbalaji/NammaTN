package damdata

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/ledongthuc/pdf"
)

// URL is the report of one day.
func URL(day time.Time) string {
	return "https://beta-tnsmart.rimes.int/DATA/Rainfall/daily_reservoir/reservoir_" + day.Format("02-01-2006") + ".pdf"
}

// Reading is one dam on one day.
type Reading struct {
	Dam          string // slug
	LevelFt      float64
	FullFt       float64 // 0 when the report's figure is wrong
	StorageMcft  float64
	CapacityMcft float64
}

// minRows is the fewest dams a report must hold. One day in December 2025
// listed 69 of the 89, so a short report is possible, but a handful of rows
// means the layout changed.
const minRows = 60

// Columns by where their text starts, in points. The five figures follow the
// name in a fixed order.
const (
	colNumber   = 65.0 // a long basin name starts left of its column, but right of this
	colBasin    = 100.0
	colDistrict = 148.0
	colName     = 208.0
	colFigures  = 266.0
)

var (
	dateRe = regexp.MustCompile(`\d{2}-\d{2}-\d{4}`)
	numRe  = regexp.MustCompile(`^\d+(\.\d+)?$`)
)

type row struct {
	district, name string
	figures        []string
}

// Parse reads one day's report. Rows it cannot place, or whose figures make no
// sense, are left out.
func Parse(raw []byte) (day time.Time, out []Reading, err error) {
	// The PDF library panics on some damaged files.
	defer func() {
		if p := recover(); p != nil {
			out, err = nil, fmt.Errorf("dam report: %v", p)
		}
	}()
	r, err := pdf.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return day, nil, fmt.Errorf("dam report: %w", err)
	}
	var cur *row
	var title strings.Builder
	flush := func() {
		if cur != nil {
			if d, ok := cur.reading(); ok {
				out = append(out, d)
			}
		}
		cur = nil
	}
	for p := 1; p <= r.NumPage(); p++ {
		for _, c := range cells(r.Page(p).Content().Text) {
			text := strings.TrimSpace(c.text)
			switch {
			case text == "":
			case c.x < colBasin && numRe.MatchString(text) && !strings.Contains(text, "."):
				flush()
				cur = &row{}
			case c.x < colNumber || text == "Total" && c.x > colName:
				// The heading of a page, or the total of a basin.
				flush()
				if p == 1 {
					title.WriteString(text + " ")
				}
			case cur == nil:
				if p == 1 {
					title.WriteString(text + " ")
				}
			case c.x < colDistrict: // the basin: known from the dam
			case c.x < colName:
				cur.district += strings.ReplaceAll(text, " ", "")
			case c.x < colFigures:
				cur.name += strings.ReplaceAll(text, " ", "")
			default:
				cur.figures = append(cur.figures, text)
			}
		}
	}
	flush()
	if day, err = time.Parse("02-01-2006", dateRe.FindString(title.String())); err != nil {
		return day, nil, errors.New("dam report: no date in the heading")
	}
	if len(out) < minRows {
		return day, nil, fmt.Errorf("dam report: only %d dams read", len(out))
	}
	return day, out, nil
}

func (r *row) reading() (Reading, bool) {
	e := match(r.district, r.name)
	if e == nil || len(r.figures) != 5 {
		return Reading{}, false
	}
	var n [5]float64
	for i, f := range r.figures {
		v, err := strconv.ParseFloat(f, 64)
		if err != nil {
			return Reading{}, false
		}
		n[i] = v
	}
	d := Reading{Dam: e.Slug, FullFt: n[0], CapacityMcft: n[1], LevelFt: n[2], StorageMcft: n[3]}
	if e.Slug == "veeranam-lake" {
		// The report gives 8.5 ft as the full depth of a lake it reads at 14 ft.
		d.FullFt = 0
	}
	// A flood can lift a dam a little over its full mark; more than that is a
	// typing error in the report.
	if d.CapacityMcft <= 0 || d.FullFt > 0 && d.LevelFt > d.FullFt*1.1 || d.StorageMcft > d.CapacityMcft*1.15 {
		return Reading{}, false
	}
	// The report's own percentage must agree, or a column has moved.
	if math.Abs(n[4]-100*d.StorageMcft/d.CapacityMcft) > 1.5 {
		return Reading{}, false
	}
	return d, true
}

type cell struct {
	x, y float64
	text string
}

// cells joins the single letters of the PDF into the lines they were written as.
func cells(ts []pdf.Text) []cell {
	var out []cell
	for _, t := range ts {
		if n := len(out); n > 0 && t.S != "\n" && out[n-1].x == t.X && out[n-1].y == t.Y {
			out[n-1].text += t.S
			continue
		}
		if t.S != "\n" {
			out = append(out, cell{t.X, t.Y, t.S})
		}
	}
	return out
}
