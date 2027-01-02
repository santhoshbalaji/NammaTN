package handler

import (
	"net/http"
	"strings"
	"testing"
)

func TestSEOHospitalBody(t *testing.T) {
	h, _ := newTestSEO()
	_, body := seoBodyGet(t, h, "/hospitals/1280")
	for _, want := range []string{
		"<h1>Rajiv Gandhi Government General Hospital</h1>", `<a href="/hospitals">Hospitals</a>`, "<span>Medical College</span><span>Emergency</span>",
		"hospitalId=1280", "category=public-health", "<dt>Total Beds</dt><dd>3000</dd>", "<dt>Emergency</dt><dd>Yes</dd>",
		`<link rel="preload" as="fetch" href="/api/v1/hospitals/1280" crossorigin="use-credentials">`, "No issues reported about this hospital yet.",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q in\n%s", want, body)
		}
	}
	// Recorded facts only: no "not published" note beside them, and nothing
	// about the 24 hours nobody has confirmed.
	if strings.Contains(body, "not published") || strings.Contains(body, "24 Hours") {
		t.Errorf("a fact that is not recorded is shown:\n%s", body)
	}

	_, body = seoBodyGet(t, h, "/hospitals/1281")
	for _, want := range []string{"PHC Rasanayakanpatti", "Pudukkottai", "<b>Beds, timings and emergency services are not published for this hospital</b>", "call 108"} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q in\n%s", want, body)
		}
	}
	if strings.Contains(body, "sr-tiles") || strings.Contains(body, "lat=") {
		t.Errorf("empty tiles or a made-up place:\n%s", body)
	}
	_, ta := seoBodyGet(t, h, "/hospitals/1281?lang=ta")
	for _, want := range []string{`<a href="/hospitals?lang=ta">மருத்துவமனைகள்</a>`, "ஆரம்ப சுகாதார நிலையம்", "108 ஐ அழையுங்கள்", "lang=ta"} {
		if !strings.Contains(ta, want) {
			t.Errorf("Tamil: missing %q", want)
		}
	}
	for _, uri := range []string{"/hospitals/999999", "/hospitals/1280/manage", "/hospitals?type=PHC"} {
		if code, body := seoBodyGet(t, h, uri); code != http.StatusNoContent || body != "" {
			t.Errorf("%s: want empty 204, got %d %q", uri, code, body)
		}
	}
}

func TestSEOHospitalHubBody(t *testing.T) {
	h, src := newTestSEO()
	_, body := seoBodyGet(t, h, "/hospitals")
	for _, want := range []string{"<h1>Hospitals</h1>", "அரசு மருத்துவமனைகள்", "<dt>Hospitals</dt><dd>2,621</dd>", "<dt>PHCs</dt><dd>1,852</dd>", `href="/open-data#reference-sources"`} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q in\n%s", want, body)
		}
	}
	if strings.Contains(body, "sr-crumbs") || strings.Contains(body, "sr-badges") {
		t.Errorf("empty breadcrumb or badges:\n%s", body)
	}
	// Without the counts, the rest still shows.
	h, src = newTestSEO()
	src.err = http.ErrHandlerTimeout
	if _, body := seoBodyGet(t, h, "/hospitals"); !strings.Contains(body, "<h1>Hospitals</h1>") || strings.Contains(body, "sr-tiles") {
		t.Errorf("counts unavailable:\n%s", body)
	}
}
