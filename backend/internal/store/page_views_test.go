package store

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestCountedPage(t *testing.T) {
	for in, want := range map[string]string{
		"/":                                 "/",
		"":                                  "/",
		"/dams/mettur-dam":                  "/dams/mettur-dam",
		"/dams/mettur-dam/?q=a#b":           "/dams/mettur-dam",
		"/issues?search=my+name":            "/issues",
		"/Issues/12":                        "/issues/12",
		"/profile/anything":                 "/profile",
		"/police/x@example.com":             "/police",
		"/police/%E0%AE%A4":                 "/police",
		"/police/a/b/c/d/e/f":               "/police",
		"/admin/visits":                     "",
		"/department-portal/issues/4":       "",
		"/embed/map":                        "",
		"/unknown":                          "",
		"https://example.com/dams":          "",
		"//dams":                            "",
		"/dams/" + strings.Repeat("a", 200): "/dams",
	} {
		if got := CountedPage(in); got != want {
			t.Errorf("%q = %q, want %q", in, got, want)
		}
	}
}

// Every section nginx knows must be counted or deliberately left out.
func TestEverySectionIsDecided(t *testing.T) {
	src, err := os.ReadFile("../../../nginx/nginx.conf")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`"~\^/\(\?:([a-z|-]+)\)`).FindSubmatch(src)
	if m == nil {
		t.Fatal("route list not found in nginx.conf")
	}
	for _, s := range strings.Split(string(m[1]), "|") {
		if publicSections[s] == uncountedSections[s] {
			t.Errorf("section %q must be in exactly one of publicSections and uncountedSections", s)
		}
	}
	for s := range sectionOnly {
		if !publicSections[s] {
			t.Errorf("section %q is not public", s)
		}
	}
}

func TestAutomated(t *testing.T) {
	const chrome = "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0 Mobile Safari/537.36"
	for ua, want := range map[string]bool{
		chrome: false,
		"Mozilla/5.0 (iPhone; CPU iPhone OS 18_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) GSA/300 Mobile/15E148 Safari/604.1": false,
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:140.0) Gecko/20100101 Firefox/140.0":                                                   false,
		"Mozilla/5.0 (Linux; Android 11; CUBOT X50 Build/RP1A) AppleWebKit/537.36 Chrome/140.0 Mobile Safari/537.36":                         false,
		"Mozilla/5.0 (compatible; ExaSearchBot/1.0; +https://crawler.exa.ai/)":                                                               true,
		"Mozilla/5.0 AppleWebKit/537.36 (KHTML, like Gecko); compatible; ShapBot/0.1.0":                                                      true,
		chrome + " (compatible; Googlebot/2.1; +http://www.google.com/bot.html)":                                                             true,
		chrome + " (compatible; Google-Read-Aloud; +https://support.google.com/webmasters/answer/1061943)":                                   true,
		chrome + " (compatible; meta-webindexer/1.1)":                                                                                        true,
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 HeadlessChrome/140.0 Safari/537.36":                              true,
		"curl/8.1": true,
		"":         true,
	} {
		if got := Automated(ua); got != want {
			t.Errorf("Automated(%q) = %v", ua, got)
		}
	}
}

func TestDeviceKind(t *testing.T) {
	for ua, want := range map[string]string{
		"Mozilla/5.0 (Linux; Android 10; K) Chrome/140 Mobile Safari/537.36": "phone",
		"Mozilla/5.0 (iPhone; CPU iPhone OS 18_1 like Mac OS X) Mobile/15E1": "phone",
		"Mozilla/5.0 (Linux; Android 10; K) Chrome/140 Safari/537.36":        "tablet",
		"Mozilla/5.0 (iPad; CPU OS 12_0 like Mac OS X) Mobile/15E148":        "tablet",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/140 Safari/537.36": "computer",
	} {
		if got := deviceKind(ua); got != want {
			t.Errorf("deviceKind(%q) = %q, want %q", ua, got, want)
		}
	}
}

func TestNetwork(t *testing.T) {
	if a, b := network("2401:4900:1:2:aaaa::1"), network("2401:4900:1:2:bbbb::9"); a != b {
		t.Errorf("one phone seen as two: %s, %s", a, b)
	}
	if got := network("203.0.113.7"); got != "203.0.113.7" {
		t.Errorf("IPv4 changed to %s", got)
	}
}
