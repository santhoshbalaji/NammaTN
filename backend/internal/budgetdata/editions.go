package budgetdata

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
	"sync"

	"nammatn/backend/internal/budgetyear"
)

// The yearly budget books are embedded one file per fiscal year, like the
// appropriation accounts (docs/budget-rollover-plan.md PR 3):
//
//	demand_books_<yyyy>_<yy>.json       net expenditure per demand (scripts/budget-demand-books/)
//	works_books_<yyyy>_<yy>.json        Publications 58/59/67 (scripts/works-books/)
//	central_estimates_<yyyy>_<yy>.json  Publication No. 60, Union transfers (scripts/central-funds/)
//
// Deploying a new year's file does not make it public: handlers only serve an
// edition whose year is published (budget_state), and default to the edition
// of the current budget year (package budgetyear).

//go:embed demand_books_*.json
var demandBookFiles embed.FS

//go:embed works_books_*.json
var worksBookFiles embed.FS

//go:embed central_estimates_*.json
var centralEstimateFiles embed.FS

const (
	demandBooksPattern      = "demand_books_*.json"
	worksBooksPattern       = "works_books_*.json"
	centralEstimatesPattern = "central_estimates_*.json"
)

type editionSet struct {
	demand    map[string]Book
	works     map[string]*WorksBooks
	estimates map[string]EstimatesFile
}

var (
	editionsMu  sync.Mutex
	editions    *editionSet
	editionsErr error
	// extraEditions are added by tests (AddEditionsForTest); nil in production.
	extraEditions fs.FS
)

// AddEditionsForTest loads the edition files in fsys (same file name patterns)
// beside the embedded ones until restore is called. Tests use it for the fake
// 2027-28 books in testdata/; production never calls it.
func AddEditionsForTest(fsys fs.FS) (restore func()) {
	editionsMu.Lock()
	prev := extraEditions
	extraEditions, editions, editionsErr = fsys, nil, nil
	editionsMu.Unlock()
	return func() {
		editionsMu.Lock()
		extraEditions, editions, editionsErr = prev, nil, nil
		editionsMu.Unlock()
	}
}

func loadedEditions() (*editionSet, error) {
	editionsMu.Lock()
	defer editionsMu.Unlock()
	if editions == nil && editionsErr == nil {
		editions, editionsErr = loadEditions()
	}
	return editions, editionsErr
}

// editionFiles reads every file matching pattern in the embedded set and, in
// tests, the extra set.
func editionFiles(embedded fs.FS, pattern string) (map[string][]byte, error) {
	out := map[string][]byte{}
	for _, fsys := range []fs.FS{embedded, extraEditions} {
		if fsys == nil {
			continue
		}
		names, err := fs.Glob(fsys, pattern)
		if err != nil {
			return nil, err
		}
		for _, n := range names {
			raw, err := fs.ReadFile(fsys, n)
			if err != nil {
				return nil, err
			}
			out[n] = raw
		}
	}
	return out, nil
}

// checkEditionYear rejects a file whose name and fiscal year disagree, and a
// year loaded twice.
func checkEditionYear(name, prefix, fy string, seen map[string]bool) error {
	if !budgetyear.Valid(fy) {
		return fmt.Errorf("%s: fiscal year %q", name, fy)
	}
	want := prefix + strings.ReplaceAll(fy, "-", "_") + ".json"
	if path.Base(name) != want {
		return fmt.Errorf("%s: holds %s, so it must be named %s", name, fy, want)
	}
	if seen[fy] {
		return fmt.Errorf("%s: a second edition for %s", name, fy)
	}
	seen[fy] = true
	return nil
}

func loadEditions() (*editionSet, error) {
	set := &editionSet{demand: map[string]Book{}, works: map[string]*WorksBooks{}, estimates: map[string]EstimatesFile{}}

	files, err := editionFiles(demandBookFiles, demandBooksPattern)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for name, raw := range files {
		var b Book
		if err := json.Unmarshal(raw, &b); err != nil {
			return nil, fmt.Errorf("decode %s: %w", name, err)
		}
		if err := checkEditionYear(name, "demand_books_", b.FiscalYear, seen); err != nil {
			return nil, err
		}
		if err := b.normalize(); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if err := validate(b); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		set.demand[b.FiscalYear] = b
	}

	if files, err = editionFiles(worksBookFiles, worksBooksPattern); err != nil {
		return nil, err
	}
	seen = map[string]bool{}
	for name, raw := range files {
		var w WorksBooks
		if err := json.Unmarshal(raw, &w); err != nil {
			return nil, fmt.Errorf("decode %s: %w", name, err)
		}
		if err := checkEditionYear(name, "works_books_", w.FiscalYear, seen); err != nil {
			return nil, err
		}
		if w.Unit != "thousand" || len(w.Works) == 0 || len(w.Publications) == 0 {
			return nil, fmt.Errorf("%s: incomplete dataset", name)
		}
		if err := w.normalize(); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		set.works[w.FiscalYear] = &w
	}

	if files, err = editionFiles(centralEstimateFiles, centralEstimatesPattern); err != nil {
		return nil, err
	}
	seen = map[string]bool{}
	for name, raw := range files {
		var f EstimatesFile
		if err := json.Unmarshal(raw, &f); err != nil {
			return nil, fmt.Errorf("decode %s: %w", name, err)
		}
		if err := checkEditionYear(name, "central_estimates_", f.Years.Budget, seen); err != nil {
			return nil, err
		}
		if len(f.Grants) == 0 || len(f.TaxShare) == 0 {
			return nil, fmt.Errorf("%s: empty extract", name)
		}
		if err := f.normalize(); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		set.estimates[f.Years.Budget] = f
	}
	if len(set.demand) == 0 || len(set.works) == 0 || len(set.estimates) == 0 {
		return nil, fmt.Errorf("budget books: no embedded edition")
	}
	return set, nil
}

// yearsOf lists a registry's years, newest first.
func yearsOf[T any](m map[string]T) []string {
	out := make([]string, 0, len(m))
	for fy := range m {
		out = append(out, fy)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(out)))
	return out
}

// DemandBookYears lists the demand-book editions on file, newest first.
func DemandBookYears() ([]string, error) {
	set, err := loadedEditions()
	if err != nil {
		return nil, err
	}
	return yearsOf(set.demand), nil
}

// DemandBooksFor returns one year's demand books.
func DemandBooksFor(fy string) (Book, bool, error) {
	set, err := loadedEditions()
	if err != nil {
		return Book{}, false, err
	}
	b, ok := set.demand[fy]
	return b, ok, nil
}

// WorksYears lists the works-book editions on file, newest first.
func WorksYears() ([]string, error) {
	set, err := loadedEditions()
	if err != nil {
		return nil, err
	}
	return yearsOf(set.works), nil
}

// WorksFor returns one year's works books (nil, false when none is on file).
func WorksFor(fy string) (*WorksBooks, bool, error) {
	set, err := loadedEditions()
	if err != nil {
		return nil, false, err
	}
	w, ok := set.works[fy]
	return w, ok, nil
}

// CentralEstimateYears lists the Publication No. 60 editions on file (by the
// budget year they estimate), newest first.
func CentralEstimateYears() ([]string, error) {
	set, err := loadedEditions()
	if err != nil {
		return nil, err
	}
	return yearsOf(set.estimates), nil
}

func estimatesFor(fy string) (EstimatesFile, bool, error) {
	set, err := loadedEditions()
	if err != nil {
		return EstimatesFile{}, false, err
	}
	f, ok := set.estimates[fy]
	return f, ok, nil
}

// ClosestEdition picks the edition to show for a year from years (any order):
// the year itself, else the newest older one, else the oldest newer one; ""
// when years is empty.
func ClosestEdition(years []string, fy string) string {
	best, oldest := "", ""
	for _, y := range years {
		if y == fy {
			return y
		}
		if y < fy && y > best {
			best = y
		}
		if oldest == "" || y < oldest {
			oldest = y
		}
	}
	if best != "" {
		return best
	}
	return oldest
}

func latest(years []string, err error) (string, error) {
	if err != nil {
		return "", err
	}
	if len(years) == 0 {
		return "", fmt.Errorf("budget books: no edition")
	}
	return years[0], nil
}
