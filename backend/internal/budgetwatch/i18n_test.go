package budgetwatch

import (
	"errors"
	"io/fs"
	"os"
	"strings"
	"testing"
)

// The admin page translates the next-action sentences by their English text, so
// a reworded sentence here must be reworded in the web dictionary too.
func TestNextActionsHaveTamil(t *testing.T) {
	var dict strings.Builder
	for _, p := range []string{"../../../src/app/pages/admin/admin.i18n.ts"} {
		b, err := os.ReadFile(p)
		if errors.Is(err, fs.ErrNotExist) {
			t.Skip("web sources are not checked out beside the backend")
		}
		if err != nil {
			t.Fatal(err)
		}
		dict.Write(b)
	}
	actions := []string{actionWait, actionSecond, actionFailed, actionArriving, actionChanged}
	for _, a := range detectedActions {
		actions = append(actions, a)
	}
	for _, a := range actions {
		if !strings.Contains(dict.String(), "'"+a+"'") {
			t.Errorf("no Tamil entry for %q", a)
		}
	}
}
