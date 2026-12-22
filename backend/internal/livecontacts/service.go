package livecontacts

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// UserAgent identifies our fetcher politely, like the admin sync fetchers.
const UserAgent = "Mozilla/5.0 (compatible; NammaTN/1.0; +https://nammatn.in)"

// Official source pages.
const (
	PoliceAPIBase  = "https://www.police.tn.gov.in/digigov"
	SecretariesURL = "https://www.tn.gov.in/secret_to_govt.php"
	CollectorsURL  = "https://www.tn.gov.in/district_collector.php"
	HODListURL     = "https://www.tn.gov.in/cont_dir_All_hod_list.php"
	MinistersURL   = "https://www.tn.gov.in/minister_list.php"
)

// Contact is one official's live contact details.
type Contact struct {
	Name        string `json:"name"`
	Designation string `json:"designation"`
	Phone       string `json:"phone,omitempty"`
	Email       string `json:"email,omitempty"`
	// Key is NameKey(name)+"|"+NormalizeKey(designation), for client matching.
	Key string `json:"key"`
	// Office is the unit / district / directorate the row belongs to.
	Office string `json:"office,omitempty"`
	// SourceURL is set when a row comes from a page other than the result's.
	SourceURL string `json:"sourceUrl,omitempty"`
}

// Result is the API payload for one live-contacts lookup.
type Result struct {
	SourceName string     `json:"sourceName"`
	SourceURL  string     `json:"sourceUrl"`
	FetchedAt  *time.Time `json:"fetchedAt"`
	Stale      bool       `json:"stale"`
	Contacts   []Contact  `json:"contacts"`
}

// Service fetches and caches official contact pages.
type Service struct {
	cache  *Cache
	client *http.Client
	// Overridable for tests.
	policeSectionURL, secretariesURL, collectorsURL, hodListURL string
}

// New returns a Service with the default TTL (6h) and fetch timeout (8s).
func New() *Service {
	return &Service{
		cache:            NewCache(DefaultTTL, DefaultFetchTimeout),
		client:           &http.Client{Timeout: DefaultFetchTimeout},
		policeSectionURL: PolicePublicSectionURL,
		secretariesURL:   SecretariesURL,
		collectorsURL:    CollectorsURL,
		hodListURL:       HODListURL,
	}
}

func (s *Service) get(ctx context.Context, rawURL string, accept string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	return s.do(req)
}

// postJSON sends a JSON body, as the police portal's public pages do to load
// their content blocks.
func (s *Service) postJSON(ctx context.Context, rawURL string, payload any) ([]byte, error) {
	b, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, rawURL, bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	return s.do(req)
}

func (s *Service) do(req *http.Request) ([]byte, error) {
	req.Header.Set("User-Agent", UserAgent)
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("source returned status %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 8<<20))
}

var errEmpty = errors.New("source returned no contacts")

func result(name, src string, l Lookup) Result {
	r := Result{SourceName: name, SourceURL: src, Stale: l.Stale, Contacts: []Contact{}}
	if !l.FetchedAt.IsZero() {
		t := l.FetchedAt.UTC()
		r.FetchedAt = &t
	}
	if cs, ok := l.Value.([]Contact); ok && cs != nil {
		r.Contacts = WithholdContacts(cs)
	}
	return r
}

// HostOf returns the host of a URL for provenance labels.
func HostOf(raw string) string {
	if u, err := url.Parse(raw); err == nil && u.Host != "" {
		return u.Host
	}
	return raw
}

// PoliceUnit returns the contacts the police portal publishes for a unit on
// its public "Contact Us" pages. A unit with no public block gets an empty,
// never-fetched result, so pages link to the official site instead.
func (s *Service) PoliceUnit(ctx context.Context, unitName string) Result {
	sec, ok := PoliceSectionFor(unitName)
	if !ok {
		return result("Tamil Nadu Police", PoliceContactPage, Lookup{})
	}
	l := s.cache.Get(ctx, "police:"+sec.Code, func(fctx context.Context) (any, error) {
		cs, err := s.fetchPoliceSection(fctx, sec)
		if err != nil {
			return nil, err
		}
		if len(cs) == 0 {
			return nil, errEmpty
		}
		return cs, nil
	})
	return result("Tamil Nadu Police", sec.PageURL(), l)
}

// fetchPoliceSection reads one public Contact Us block. An empty block is
// (nil, nil): the page loaded and lists nobody.
func (s *Service) fetchPoliceSection(ctx context.Context, sec PoliceSection) ([]Contact, error) {
	page, err := s.policeSectionPage(ctx, sec)
	if err != nil {
		return nil, err
	}
	return ParsePolicePublicPage(page), nil
}

func (s *Service) policeSectionPage(ctx context.Context, sec PoliceSection) (string, error) {
	body, err := s.postJSON(ctx, s.policeSectionURL, map[string]any{"appSectionCode": sec.Code, "placeHolderMap": nil, "langId": 1})
	if err != nil {
		return "", err
	}
	return policeSectionBody(body)
}

// PoliceSectionRoster reads the officers a public Contact Us block lists, for
// the roster sync (uncached). ok is false when the block could not be read;
// a block that loaded empty is ok with no contacts.
func (s *Service) PoliceSectionRoster(ctx context.Context, sec PoliceSection) (contacts []Contact, ok bool) {
	cs, err := s.fetchPoliceSection(ctx, sec)
	if err != nil {
		return nil, false
	}
	return cs, true
}

// Collectors returns every District Collector's contact (Office = district).
func (s *Service) Collectors(ctx context.Context) Result {
	l := s.cache.Get(ctx, "collectors", func(fctx context.Context) (any, error) {
		body, err := s.get(fctx, s.collectorsURL, "")
		if err != nil {
			return nil, err
		}
		var cs []Contact
		for _, c := range ParseCollectors(string(body)) {
			cs = append(cs, Contact{
				Name: c.Name, Designation: "District Collector", Office: c.District,
				Phone: FirstPhone(c.Phone), Email: c.Email, Key: ContactKey(c.Name, "District Collector"),
			})
		}
		if len(cs) == 0 {
			return nil, errEmpty
		}
		return cs, nil
	})
	return result("Government of Tamil Nadu", CollectorsURL, l)
}

// Secretaries returns every department's Secretary (Office = department name
// as the source prints it).
func (s *Service) Secretaries(ctx context.Context) Result {
	l := s.cache.Get(ctx, "secretaries", func(fctx context.Context) (any, error) {
		body, err := s.get(fctx, s.secretariesURL, "")
		if err != nil {
			return nil, err
		}
		var cs []Contact
		for _, sec := range ParseSecretaries(string(body)) {
			cs = append(cs, Contact{
				Name: sec.Name, Designation: sec.Designation, Office: sec.Department,
				Phone: sec.Phone, Email: sec.Email, Key: ContactKey(sec.Name, sec.Designation),
			})
		}
		if len(cs) == 0 {
			return nil, errEmpty
		}
		return cs, nil
	})
	return result("Government of Tamil Nadu", SecretariesURL, l)
}

// HODLinks returns the organisation → detail page index (cached).
func (s *Service) HODLinks(ctx context.Context) []HODLink {
	l := s.cache.Get(ctx, "hodlinks", func(fctx context.Context) (any, error) {
		body, err := s.get(fctx, s.hodListURL, "")
		if err != nil {
			return nil, err
		}
		links := ParseHODLinks(string(body))
		if len(links) == 0 {
			return nil, errEmpty
		}
		return links, nil
	})
	links, _ := l.Value.([]HODLink)
	return links
}

// HODDetail returns the officer rows of one directorate detail page. The URL
// must be one returned by HODLinks.
func (s *Service) HODDetail(ctx context.Context, link HODLink) Result {
	if !strings.HasPrefix(link.URL, HODDetailBase) {
		return result("Government of Tamil Nadu", HODListURL, Lookup{})
	}
	l := s.cache.Get(ctx, "hod:"+link.URL, func(fctx context.Context) (any, error) {
		body, err := s.get(fctx, link.URL, "")
		if err != nil {
			return nil, err
		}
		cs := []Contact{}
		for _, row := range ParseHODDetail(string(body)) {
			name := CleanOfficerName(row.Name)
			if name == "" || row.Designation == "" {
				continue
			}
			cs = append(cs, Contact{
				Name: name, Designation: row.Designation, Office: link.Organisation,
				Phone: FirstPhone(row.Phone), Key: ContactKey(name, row.Designation), SourceURL: link.URL,
			})
		}
		// An empty directorate page is a valid answer (all posts vacant), so
		// cache it rather than treating it as a failure.
		return cs, nil
	})
	return result("Government of Tamil Nadu", link.URL, l)
}

// HODDetails fetches several detail pages concurrently (bounded) and merges
// them. The merged result is stale if any part is, and carries the oldest
// fetchedAt.
func (s *Service) HODDetails(ctx context.Context, links []HODLink) Result {
	out := Result{SourceName: "Government of Tamil Nadu", SourceURL: HODListURL, Contacts: []Contact{}}
	parts := make([]Result, len(links))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4)
	for i, link := range links {
		wg.Add(1)
		go func(i int, link HODLink) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			parts[i] = s.HODDetail(ctx, link)
		}(i, link)
	}
	wg.Wait()
	for _, p := range parts {
		out.Contacts = append(out.Contacts, p.Contacts...)
		out.Stale = out.Stale || p.Stale
		if p.FetchedAt != nil && (out.FetchedAt == nil || p.FetchedAt.Before(*out.FetchedAt)) {
			out.FetchedAt = p.FetchedAt
		}
	}
	return out
}
