package energysync

import (
	"bytes"
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/ledongthuc/pdf"
)

// pdfRows rebuilds the visual rows of every page of a text PDF, joining the
// cells of one row with " | " (the same reconstruction internal/cagmki uses).
func pdfRows(data []byte) ([]string, error) {
	r, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("open pdf: %w", err)
	}
	var out []string
	for i := 1; i <= r.NumPage(); i++ {
		out = append(out, pageRows(r.Page(i))...)
	}
	return out, nil
}

func pageRows(p pdf.Page) []string {
	if p.V.IsNull() {
		return nil
	}
	type run struct {
		x, y, xe float64
		s        string
	}
	var runs []run
	for _, t := range p.Content().Text {
		n := len(runs)
		if n > 0 && math.Abs(runs[n-1].y-t.Y) < 0.5 && t.X >= runs[n-1].x && t.X-runs[n-1].xe < t.FontSize*0.3 {
			runs[n-1].s += t.S
			runs[n-1].xe = t.X + t.W
			continue
		}
		runs = append(runs, run{t.X, t.Y, t.X + t.W, t.S})
	}
	sort.SliceStable(runs, func(a, b int) bool {
		if math.Abs(runs[a].y-runs[b].y) > 2 {
			return runs[a].y > runs[b].y
		}
		return runs[a].x < runs[b].x
	})
	var out, cells []string
	cy := math.Inf(1)
	for _, ru := range runs {
		if !math.IsInf(cy, 1) && math.Abs(ru.y-cy) > 2 {
			out = append(out, strings.Join(cells, " | "))
			cells = nil
		}
		cy = ru.y
		if s := strings.TrimSpace(ru.s); s != "" {
			cells = append(cells, s)
		}
	}
	if len(cells) > 0 {
		out = append(out, strings.Join(cells, " | "))
	}
	return out
}
