package cagmki

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path"
	"regexp"
	"strings"
	"time"
)

// ListingURL is CAG's Tamil Nadu state-accounts page filtered to the Monthly
// Key Indicators report type.
const ListingURL = "https://cag.gov.in/ae/tamil-nadu/en/state-accounts-report?defuat_account_report_type=360"

const maxPDFBytes = 8 << 20

var (
	linkRe = regexp.MustCompile(`href="(https://[^"]+?\.pdf)"`)
	// A re-uploaded file is sometimes listed as account-report-account-report-
	// <original>-<hash>-<n>.pdf while only <original>.pdf is served.
	reuploadRe = regexp.MustCompile(`^account-report-(account-report-.+)-[0-9a-f]{10,20}-\d+\.pdf$`)
)

// Fetcher downloads Monthly Key Indicator reports from CAG.
type Fetcher struct {
	Client *http.Client
}

// NewFetcher returns a fetcher with timeouts suited to CAG's slow listing page.
func NewFetcher() *Fetcher {
	return &Fetcher{Client: &http.Client{Timeout: 4 * time.Minute}}
}

// ListLinks returns the MKI PDF links on the listing page whose file name
// mentions one of the given years (so old years are not downloaded again).
func (f *Fetcher) ListLinks(ctx context.Context, years []string) ([]string, error) {
	body, err := f.get(ctx, ListingURL, 4<<20)
	if err != nil {
		return nil, err
	}
	return filterLinks(string(body), years), nil
}

// filterLinks picks the report PDFs on the listing page whose file name
// mentions one of the given years, in four- or two-digit form.
func filterLinks(page string, years []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, m := range linkRe.FindAllStringSubmatch(page, -1) {
		u := m[1]
		base := strings.ToUpper(path.Base(u))
		// The listing is the MKI series only, but CAG names files loosely
		// ("account-report-April-2025-…", "MKI-OCT-25-…", "MKI-August-26-…").
		if seen[u] || !(strings.Contains(base, "MKI") || strings.Contains(u, "/state_accounts_report/")) {
			continue
		}
		match := len(years) == 0
		for _, y := range years {
			if strings.Contains(base, y) || (len(y) == 4 && strings.Contains(base, "-"+y[2:]+"-")) {
				match = true
			}
		}
		if match {
			seen[u] = true
			out = append(out, u)
		}
	}
	return out
}

// Fetch downloads and parses one listed report, trying the known re-upload
// URL variant when the listed link is not served.
func (f *Fetcher) Fetch(ctx context.Context, listed string) (*Report, error) {
	var lastErr error
	for _, u := range candidateURLs(listed) {
		data, err := f.get(ctx, u, maxPDFBytes)
		if err != nil {
			lastErr = err
			continue
		}
		if !strings.HasPrefix(string(data[:min(len(data), 5)]), "%PDF") {
			lastErr = fmt.Errorf("%s: not a PDF", u)
			continue
		}
		rep, err := ParsePDF(data)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", u, err)
		}
		rep.SourceURL = u
		return rep, nil
	}
	if lastErr == nil {
		lastErr = errors.New("no candidate URL")
	}
	return nil, lastErr
}

var (
	supplementaryRe = regexp.MustCompile(`(?i)(^|-)(MARCH-S|S)-`)
	preliminaryRe   = regexp.MustCompile(`(?i)-P-`)
)

// Edition ranks a report file for the same month: CAG first publishes March
// as a preliminary ("-P-") report and later as a supplementary ("March-S")
// one, which supersedes it. Other months have a single edition.
func Edition(u string) int {
	base := path.Base(u)
	switch {
	case supplementaryRe.MatchString(base):
		return 2
	case preliminaryRe.MatchString(base):
		return 0
	}
	return 1
}

func candidateURLs(u string) []string {
	out := []string{u}
	dir, base := path.Dir(u), path.Base(u)
	if m := reuploadRe.FindStringSubmatch(base); m != nil {
		out = append(out, strings.Replace(dir, "https:/", "https://", 1)+"/"+m[1]+".pdf")
	}
	return out
}

func (f *Fetcher) get(ctx context.Context, u string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	// CAG rejects Go's default client identity.
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; NammaTN civic data fetcher)")
	resp, err := f.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: HTTP %d", u, resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, limit))
}
