package budgetdata

import (
	"fmt"
	"io/fs"
	"strings"

	"nammatn/backend/internal/budgetyear"
)

// readYearFiles calls fn for every "<prefix><yyyy>_<yy>.json" file in the
// root of fsys, in name (so year) order, with the fiscal year ("2026-27")
// the name carries. A name that carries no fiscal year is an error.
func readYearFiles(fsys fs.FS, prefix string, fn func(name, year string, raw []byte) error) error {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return err
	}
	for _, e := range entries {
		year := strings.ReplaceAll(strings.TrimSuffix(strings.TrimPrefix(e.Name(), prefix), ".json"), "_", "-")
		if !budgetyear.Valid(year) {
			return fmt.Errorf("%s: file name does not carry a fiscal year", e.Name())
		}
		raw, err := fs.ReadFile(fsys, e.Name())
		if err != nil {
			return err
		}
		if err := fn(e.Name(), year, raw); err != nil {
			return err
		}
	}
	return nil
}
