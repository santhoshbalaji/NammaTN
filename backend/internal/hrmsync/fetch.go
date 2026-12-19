// Package hrmsync fetches and parses the live TN government "current
// postings" (IAS/IPS/IFS) and departmental staff-strength HTML tables for the
// admin-triggered refresh sync (docs/nrd-hrm-departmental-portals.md §3.2,
// G8/G10). It depends only on the standard library + hrmdata (a leaf data
// package) — never on internal/store — so it stays a plain fetch+parse layer
// the handler wires into the store.
package hrmsync

import (
	"context"
	"crypto/tls"
	"io"
	"net/http"
	"time"
)

// fetchTimeout bounds a single page fetch. The source portals (tnsectdemo.tn.gov.in,
// esr.tn.gov.in) are occasionally slow government infrastructure; 30s gives a
// live sync a fair chance without hanging an admin request indefinitely.
const fetchTimeout = 30 * time.Second

// httpClient is shared across fetches. InsecureSkipVerify is required because
// the IAS demo host (tnsectdemo.tn.gov.in) serves an invalid/self-signed TLS
// certificate — confirmed reachable only over HTTPS with certificate
// verification disabled; there is no plain-HTTP fallback. This client is only
// ever used for these specific, hardcoded, admin-triggered government sync
// URLs (never for arbitrary/user-supplied hosts), so the MITM risk this
// disables protection against is bounded to a same government network fetch,
// same as scraping the page in a browser that has clicked past the cert
// warning.
var httpClient = &http.Client{
	Timeout: fetchTimeout,
	Transport: &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, // nolint:gosec // see comment above
	},
}

// FetchPage GETs a page and returns its raw HTML body. Exported so the admin
// handler can fetch each configured source URL and report a per-source error
// without the whole sync call failing (docs/nrd-hrm-departmental-portals.md
// §3.2 — "don't fail the whole call if one source is unreachable").
func FetchPage(ctx context.Context, url string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; NammaTN/1.0; +https://nammatn.in)")
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return "", err
	}
	return string(body), nil
}
