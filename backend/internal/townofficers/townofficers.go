// Package townofficers reads the name of each town panchayat's Executive
// Officer from the Directorate of Town Panchayats' own list. Officers move
// often, so the names are held in memory for half a day and never stored.
package townofficers

import (
	"context"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode"

	"nammatn/backend/internal/livecontacts"
)

// PageURL is the list people can open themselves.
const PageURL = "https://dtp.tn.gov.in/project/reports/Public/WhosWho.php"

const (
	ttl          = 12 * time.Hour
	fetchTimeout = 25 * time.Second
	maxBody      = 4 << 20
	minOfficers  = 300 // fewer means the page changed or came cut short
)

// Service reads and caches the list.
type Service struct {
	cache  *livecontacts.Cache
	client *http.Client
	url    string
}

func New() *Service {
	return &Service{cache: livecontacts.NewCache(ttl, fetchTimeout), client: &http.Client{Timeout: fetchTimeout}, url: PageURL}
}

// Name returns the Executive Officer of a town ("District|Town" as the list
// writes them) and when the list was read. ok is false while the list cannot
// be read; a town whose post is empty in the list gives "" and true.
func (s *Service) Name(ctx context.Context, town string) (name string, at time.Time, ok bool) {
	got := s.cache.Get(ctx, "all", func(ctx context.Context) (any, error) { return s.fetch(ctx) })
	m, _ := got.Value.(map[string]string)
	if m == nil || time.Since(got.FetchedAt) > 14*ttl {
		return "", time.Time{}, false
	}
	return m[town], got.FetchedAt, true
}

func (s *Service) fetch(ctx context.Context) (map[string]string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", livecontacts.UserAgent)
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("town panchayat officers: status %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return nil, err
	}
	m := parse(string(raw))
	if len(m) < minOfficers {
		return nil, errors.New("town panchayat officers: list too short")
	}
	return m, nil
}

var (
	rowRe  = regexp.MustCompile(`(?s)<tr[^>]*>(.*?)</tr>`)
	cellRe = regexp.MustCompile(`(?s)<td[^>]*>(.*?)</td>`)
	tagRe  = regexp.MustCompile(`<[^>]+>`)
)

func parse(page string) map[string]string {
	out := map[string]string{}
	for _, row := range rowRe.FindAllStringSubmatch(page, -1) {
		var c []string
		for _, cell := range cellRe.FindAllStringSubmatch(row[1], -1) {
			c = append(c, strings.Join(strings.Fields(html.UnescapeString(tagRe.ReplaceAllString(cell[1], ""))), " "))
		}
		if len(c) >= 5 && c[3] == "Executive Officer" && person(c[4]) != "" {
			out[c[1]+"|"+c[2]] = person(c[4])
		}
	}
	return out
}

// person tidies a name: "S.SIVA PRAKASH" becomes "S Siva Prakash".
func person(s string) string {
	s = strings.Join(strings.Fields(strings.ReplaceAll(s, ".", " ")), " ")
	if len([]rune(s)) < 3 || strings.EqualFold(s, "admin") || strings.EqualFold(s, "vacant") {
		return ""
	}
	if s != strings.ToUpper(s) && s != strings.ToLower(s) {
		return s
	}
	start := true
	return strings.Map(func(r rune) rune {
		up := start
		start = r == ' '
		if up {
			return unicode.ToUpper(r)
		}
		return unicode.ToLower(r)
	}, s)
}
