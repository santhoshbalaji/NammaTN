package budgetdata

import "strings"

// Figure-column stages. A budget book prints a few money columns, each a
// stage of one fiscal year: an election year's book (2026-27) prints
// Accounts 2024-25, RE 2025-26, IBE 2026-27 and RBE 2026-27; a normal year's
// prints Accounts, BE and RE of the previous year and BE of its own year.
// Describing columns by (stage, fiscal year) instead of by field name lets a
// new year's book load without a schema change (docs/budget-rollover-plan.md
// §2).
const (
	StageAccounts = "accounts" // audited accounts of a closed year
	StageRE       = "re"       // revised estimate
	StageBE       = "be"       // budget estimate
	StageIBE      = "ibe"      // interim budget estimate (election year)
	StageRBE      = "rbe"      // revised budget estimate (election year)
	// Works books also print two columns that are not one year's stage.
	StageEstimate    = "estimate"    // the work's total estimated cost
	StageSpentToDate = "spentToDate" // cumulative spend to the end of FiscalYear
)

// FigureColumn describes one money column of a book.
type FigureColumn struct {
	// Key identifies the column in every row's values map, e.g. "rbe_2026_27".
	Key string `json:"key"`
	// FiscalYear is the year the column belongs to ("" for a work's estimate).
	FiscalYear string `json:"fiscalYear"`
	Stage      string `json:"stage"`
	// Label is the English header, also the i18n key ("RBE 2026-27").
	Label string `json:"label"`
}

// NewColumn builds a column with its conventional key and label.
func NewColumn(stage, fy string) FigureColumn {
	return FigureColumn{Key: ColumnKey(stage, fy), FiscalYear: fy, Stage: stage, Label: ColumnLabel(stage, fy)}
}

// ColumnKey is the conventional key of a column: "<stage>_<yyyy>_<yy>"
// ("rbe_2026_27"), "estimate", or "spent_to_<yyyy>_<yy>".
func ColumnKey(stage, fy string) string {
	y := strings.ReplaceAll(fy, "-", "_")
	switch stage {
	case StageEstimate:
		return "estimate"
	case StageSpentToDate:
		return "spent_to_" + y
	}
	return stage + "_" + y
}

// ColumnLabel is the English header of a column.
func ColumnLabel(stage, fy string) string {
	switch stage {
	case StageAccounts:
		return "Accounts " + fy
	case StageRE:
		return "RE " + fy
	case StageBE:
		return "BE " + fy
	case StageIBE:
		return "IBE " + fy
	case StageRBE:
		return "RBE " + fy
	case StageEstimate:
		return "Estimate"
	case StageSpentToDate:
		return "Spent to end of " + fy
	}
	return strings.TrimSpace(stage + " " + fy)
}

// columnIndex returns the position of the first column with the stage, or -1.
func columnIndex(cols []FigureColumn, stage string) int {
	for i, c := range cols {
		if c.Stage == stage {
			return i
		}
	}
	return -1
}

// keyIndex returns the position of the column with the key, or -1.
func keyIndex(cols []FigureColumn, key string) int {
	for i, c := range cols {
		if c.Key == key {
			return i
		}
	}
	return -1
}

func cloneColumns(cols []FigureColumn) []FigureColumn {
	return append([]FigureColumn(nil), cols...)
}
