package handler

import (
	"net/url"
	"testing"
)

func TestHospitalRedirectsTable(t *testing.T) {
	m := hospitalRedirects()
	if len(m) != 818 {
		t.Fatalf("want the 818 removed Google Maps rows, got %d", len(m))
	}
	for id, r := range m {
		if r.to == id {
			t.Errorf("hospital %d redirects to itself", id)
		}
		if r.district < 1 || r.district > 38 {
			t.Errorf("hospital %d: district %d out of range", id, r.district)
		}
	}
}

func TestHospitalMovedTarget(t *testing.T) {
	q := url.Values{"tab": {"facilities"}, "lang": {"ta"}}
	cases := []struct {
		red  hospitalRedirect
		live bool
		want string
	}{
		{hospitalRedirect{to: 3094, district: 25}, true, "/hospitals/3094?lang=ta&tab=facilities"},
		{hospitalRedirect{to: 3094, district: 25}, false, "/hospitals?district=25&lang=ta"},
		{hospitalRedirect{to: 0, district: 4}, false, "/hospitals?district=4&lang=ta"},
		{hospitalRedirect{}, false, "/hospitals?lang=ta"},
	}
	for _, c := range cases {
		if got := hospitalMovedTarget(c.red, c.live, q); got != c.want {
			t.Errorf("%+v live=%v: got %q, want %q", c.red, c.live, got, c.want)
		}
	}
	if got := hospitalMovedTarget(hospitalRedirect{to: 0, district: 4}, false, url.Values{}); got != "/hospitals?district=4" {
		t.Errorf("no query: got %q", got)
	}
}
