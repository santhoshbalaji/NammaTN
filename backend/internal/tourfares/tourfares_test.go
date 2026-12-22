package tourfares

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const tnstcPage = `<td>Package Tours</td><h3>Kumbakonam Navagraha Package</h3><!-- old Rs.999 --><td>05:00 Hrs 05:10 Hrs 05:20 Hrs</td><td>Rs.740</td><td>Rs.1274</td>
<a>Book Now</a><h3>Thirunangur 14 Divya Dhesam Special Package</h3><td>Rs.1274</td><a>Book Now</a>
<h3>MURUGAN THIRUTHALAM PACKAGE TRIP</h3><td>on request</td><a>Book Now</a>`

func TestFares(t *testing.T) {
	irctcDown := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/ttdc":
			_, _ = w.Write([]byte(`{"data":{"tourPackages":[{"tourCode":2,"price":9000},{"tourCode":6,"price":0},{"tourCode":999,"price":5}]}}`))
		case r.URL.Path == "/tnstc":
			_, _ = w.Write([]byte(tnstcPage))
		case irctcDown:
			http.Error(w, "down", http.StatusBadGateway)
		case strings.HasSuffix(r.URL.RawQuery, "SMR023"):
			_, _ = w.Write([]byte(`{"status":"SUCCESS","data":{"PACKAGE_DESC":[{"PCKG_FARE":10490}]}}`))
		case strings.HasSuffix(r.URL.RawQuery, "SMH18"):
			_, _ = w.Write([]byte(`{"status":"SUCCESS","data":{"PACKAGE_DESC":[]}}`))
		default:
			_, _ = w.Write([]byte(`{"status":"FAILURE"}`))
		}
	}))
	defer srv.Close()
	service := func() *Service {
		s := New()
		s.ttdcURL, s.tnstcURL, s.irctcURL = srv.URL+"/ttdc", srv.URL+"/tnstc", srv.URL+"/irctc?pckgCode="
		return s
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	got := service().Get(ctx)
	want := map[string]int{"ttdc-2": 9000, "irctc-SMR023": 10490, "tnstc-navagraha": 740, "tnstc-divya": 1274}
	if len(got.Fares) != len(want) || len(got.CheckedAt) != 3 {
		t.Errorf("fares %+v", got)
	}
	for id, fare := range want {
		if got.Fares[id] != fare {
			t.Errorf("%s: fare %d, want %d", id, got.Fares[id], fare)
		}
	}
	gone := strings.Join(got.Gone, " ") + " "
	for id, wantGone := range map[string]bool{
		"ttdc-1": true, "irctc-SMH18": true, "tnstc-navakailayam": true, // the operator answered without them
		"ttdc-6": false, "irctc-SMR007": false, "tnstc-murugan": false, // listed without a fare, or not read
	} {
		if strings.Contains(gone, id+" ") != wantGone {
			t.Errorf("%s: gone is not %v in %q", id, wantGone, gone)
		}
	}

	irctcDown = true
	got = service().Get(ctx)
	if _, ok := got.CheckedAt["irctc"]; ok || strings.Contains(strings.Join(got.Gone, " "), "irctc") || got.Fares["ttdc-2"] != 9000 {
		t.Errorf("one operator down: %+v", got)
	}
	if _, err := parseTNSTC("<html>maintenance</html>"); err == nil {
		t.Error("an unknown page counted as an answer")
	}
}
