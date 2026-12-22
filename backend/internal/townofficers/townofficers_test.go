package townofficers

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"nammatn/backend/internal/warddata"
)

func TestName(t *testing.T) {
	row := func(d, town, post, name string) string {
		return fmt.Sprintf("<tr>\n<td  align=\"center\">1</td><td>%s</td><td> %s </td><td>%s</td><td>%s</td><td>x[at]gmail.com</td></tr>", d, town, post, name)
	}
	var page strings.Builder
	page.WriteString("<table><tr><th>Sl. No.</th></tr>" + row("Ariyalur", "Udayarpalayam", "Executive Officer", "G.KANNAN") +
		row("Ariyalur", "Udayarpalayam", "Town Panchayat Bill Collector", "Thilagam") + row("Ariyalur", "Empty", "Executive Officer", "Admin"))
	for i := range minOfficers {
		page.WriteString(row("D", fmt.Sprint("T", i), "Executive Officer", "A Name"))
	}
	body := page.String()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(body)) }))
	defer srv.Close()
	s := New()
	s.url = srv.URL
	if name, at, ok := s.Name(context.Background(), "Ariyalur|Udayarpalayam"); name != "G Kannan" || !ok || at.IsZero() {
		t.Errorf("officer: %q %v", name, ok)
	}
	if name, _, ok := s.Name(context.Background(), "Ariyalur|Empty"); name != "" || !ok {
		t.Errorf("empty post: %q %v", name, ok)
	}

	body = "<html>maintenance</html>"
	down := New()
	down.url = srv.URL
	if _, _, ok := down.Name(context.Background(), "Ariyalur|Udayarpalayam"); ok {
		t.Error("a page without the list must not count as read")
	}
}

func TestEveryTownPanchayatHasAKey(t *testing.T) {
	for _, b := range warddata.Bodies() {
		if (b.Kind == warddata.TownPanchayat) != (strings.Count(b.Source, "|") == 1) {
			t.Errorf("%s: source %q", b.Slug, b.Source)
		}
	}
}
