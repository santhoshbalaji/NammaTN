// Package tourfares reads today's lowest fare of each listed government tour
// from the operator's own site. Fares change, so they are never stored: they
// are held in memory for half a day and left out when a site cannot be read.
package tourfares

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"nammatn/backend/internal/heritagedata"
	"nammatn/backend/internal/livecontacts"
)

const (
	ttl          = 12 * time.Hour
	fetchTimeout = 25 * time.Second
	maxBody      = 4 << 20
)

// Fares is what the operators publish now.
type Fares struct {
	// Fares maps a tour id to its lowest fare per person, in rupees.
	Fares map[string]int `json:"fares"`
	// Gone lists tours their operator no longer offers.
	Gone []string `json:"gone"`
	// CheckedAt says when each operator's site was last read.
	CheckedAt map[string]time.Time `json:"checkedAt"`
}

type operatorFares struct {
	fares map[string]int
	gone  []string
}

// Service reads and caches the fares.
type Service struct {
	cache                       *livecontacts.Cache
	client                      *http.Client
	ttdcURL, irctcURL, tnstcURL string
}

func New() *Service {
	return &Service{
		cache:    livecontacts.NewCache(ttl, fetchTimeout),
		client:   &http.Client{Timeout: fetchTimeout},
		ttdcURL:  "https://api.ttdcbooking.com/graphql",
		irctcURL: "https://www.irctctourism.com/tourism/pkgUser/pckgs/PackageBoxDetails?pckgCode=",
		tnstcURL: "https://www.tnstc.in/OTRSOnline/jqreq.do?hiddenAction=Package",
	}
}

// Get returns the fares of all operators. An operator that cannot be read
// before ctx ends is left out; the read goes on and fills the cache.
func (s *Service) Get(ctx context.Context) Fares {
	out := Fares{Fares: map[string]int{}, Gone: []string{}, CheckedAt: map[string]time.Time{}}
	var mu sync.Mutex
	var wg sync.WaitGroup
	for op, fetch := range map[string]func(context.Context) (operatorFares, error){
		heritagedata.OperatorTTDC: s.ttdc, heritagedata.OperatorIRCTC: s.irctc, heritagedata.OperatorTNSTC: s.tnstc,
	} {
		wg.Go(func() {
			got := s.cache.Get(ctx, op, func(ctx context.Context) (any, error) { return fetch(ctx) })
			f, ok := got.Value.(operatorFares)
			if !ok || time.Since(got.FetchedAt) > 2*ttl {
				return // nothing yet, or too old to show as today's fare
			}
			mu.Lock()
			defer mu.Unlock()
			for id, fare := range f.fares {
				out.Fares[id] = fare
			}
			out.Gone = append(out.Gone, f.gone...)
			out.CheckedAt[op] = got.FetchedAt
		})
	}
	wg.Wait()
	return out
}

func codes(op string) []string {
	var out []string
	for _, t := range heritagedata.Tours {
		if t.Operator == op {
			out = append(out, t.Code)
		}
	}
	return out
}

func (s *Service) do(ctx context.Context, method, url string, body []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", livecontacts.UserAgent)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: status %d", req.URL.Host, resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, maxBody))
}

func (s *Service) ttdc(ctx context.Context) (operatorFares, error) {
	raw, err := s.do(ctx, http.MethodPost, s.ttdcURL, []byte(`{"query":"{ tourPackages { tourCode price } }"}`))
	if err != nil {
		return operatorFares{}, err
	}
	var doc struct {
		Data struct {
			Tours []struct {
				Code  int     `json:"tourCode"`
				Price float64 `json:"price"`
			} `json:"tourPackages"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return operatorFares{}, err
	}
	if len(doc.Data.Tours) == 0 {
		return operatorFares{}, errors.New("ttdc: empty tour list")
	}
	live := map[string]int{}
	for _, t := range doc.Data.Tours {
		live[strconv.Itoa(t.Code)] = int(t.Price)
	}
	return match(heritagedata.OperatorTTDC, live), nil
}

// match splits our tours of one operator into priced and gone.
func match(op string, live map[string]int) operatorFares {
	out := operatorFares{fares: map[string]int{}}
	for _, code := range codes(op) {
		id := op + "-" + code
		if fare, ok := live[code]; !ok {
			out.gone = append(out.gone, id)
		} else if fare > 0 {
			out.fares[id] = fare
		}
	}
	return out
}

// irctc asks for each package. A package that fails is left without a fare;
// only an empty answer means that it is no longer sold.
func (s *Service) irctc(ctx context.Context) (operatorFares, error) {
	out := operatorFares{fares: map[string]int{}}
	read := 0
	for _, code := range codes(heritagedata.OperatorIRCTC) {
		raw, err := s.do(ctx, http.MethodPost, s.irctcURL+code, []byte("{}"))
		if err != nil {
			continue
		}
		var doc struct {
			Status string `json:"status"`
			Data   struct {
				Desc []struct {
					Fare float64 `json:"PCKG_FARE"`
				} `json:"PACKAGE_DESC"`
			} `json:"data"`
		}
		if json.Unmarshal(raw, &doc) != nil || doc.Status != "SUCCESS" {
			continue
		}
		read++
		id := heritagedata.OperatorIRCTC + "-" + code
		if len(doc.Data.Desc) == 0 {
			out.gone = append(out.gone, id)
		} else if fare := int(doc.Data.Desc[0].Fare); fare > 0 {
			out.fares[id] = fare
		}
	}
	if len(out.fares) == 0 {
		return operatorFares{}, fmt.Errorf("irctc: no fares, %d packages answered", read)
	}
	return out, nil
}

// tnstcHeading finds each package on the TNSTC page by its heading.
var tnstcHeading = map[string]string{
	"navagraha":    "kumbakonam navagraha package",
	"murugan":      "murugan thiruthalam package",
	"divya":        "14 divya dhesam",
	"navakailayam": "navakailayam special tour package",
}

var (
	htmlNoise = regexp.MustCompile(`(?s)<!--.*?-->|<script.*?</script>|<style.*?</style>|<[^>]+>`)
	spaces    = regexp.MustCompile(`\s+`)
	rupees    = regexp.MustCompile(`\brs\.? ?(\d{3,})`)
)

func (s *Service) tnstc(ctx context.Context) (operatorFares, error) {
	raw, err := s.do(ctx, http.MethodGet, s.tnstcURL, nil)
	if err != nil {
		return operatorFares{}, err
	}
	return parseTNSTC(string(raw))
}

func parseTNSTC(page string) (operatorFares, error) {
	text := strings.ToLower(spaces.ReplaceAllString(htmlNoise.ReplaceAllString(page, " "), " "))
	live := map[string]int{}
	for code, heading := range tnstcHeading {
		_, rest, ok := strings.Cut(text, heading)
		if !ok {
			continue
		}
		block, _, _ := strings.Cut(rest, "book now")
		live[code] = 0
		if m := rupees.FindStringSubmatch(block); m != nil {
			live[code], _ = strconv.Atoi(m[1])
		}
	}
	if len(live) == 0 {
		return operatorFares{}, errors.New("tnstc: no known package on the page")
	}
	return match(heritagedata.OperatorTNSTC, live), nil
}
