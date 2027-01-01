// Command benefitcheck compares the official pages behind the benefits finder
// with what they said when the rules were last checked.
//
//	go run ./cmd/benefitcheck            what changed, by page, with the schemes that rest on it
//	go run ./cmd/benefitcheck -dates     the same, and date the pages that did not change today
//	go run ./cmd/benefitcheck -update    keep today's pages as checked, changed or not
//
// It changes no rule: a person reads the page, corrects
// internal/benefitdata/schemes.go, and then runs -update.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"nammatn/backend/internal/benefitdata"
	"nammatn/backend/internal/livecontacts"
)

const (
	kept    = "internal/benefitdata/sources.json"
	maxPage = 64 << 20
	gap     = 2 * time.Second
	shown   = 12
)

type page struct {
	url   string
	lines []string // nil for a file
	print string
	next  string // next year's Policy Note, once it is there
	err   error
}

func main() {
	update := flag.Bool("update", false, "keep today's pages as checked")
	dates := flag.Bool("dates", false, "date the pages that did not change today")
	flag.Parse()
	log.SetFlags(0)

	today := time.Now().Format(time.DateOnly)
	was := map[string]benefitdata.Kept{}
	if raw, err := os.ReadFile(kept); err == nil {
		if err := json.Unmarshal(raw, &was); err != nil {
			log.Fatal(err)
		}
	} else if !*update {
		log.Fatal(err)
	}

	schemes := benefitdata.SourceURLs()
	now := map[string]benefitdata.Kept{}
	changed, failed := 0, 0
	for _, p := range readAll(schemes) {
		about := strings.Join(schemes[p.url], ", ")
		if p.next != "" {
			changed++
			fmt.Printf("NEW POLICY NOTE %s\n  schemes: %s\n", p.next, about)
		}
		if p.err != nil {
			failed++
			fmt.Printf("NOT READ %s: %v\n  schemes: %s\n", p.url, p.err, about)
			// Its old fingerprints stay; a page never read will count as changed once it is.
			if now[p.url] = was[p.url]; now[p.url].Prints == nil {
				now[p.url] = benefitdata.Kept{Read: today, Prints: []string{"never read"}}
			}
			continue
		}
		if p.lines == nil {
			now[p.url] = benefitdata.Kept{Read: today, Prints: []string{p.print}}
			if w := was[p.url].Prints; w == nil || w[0] != p.print {
				if changed++; !*update {
					now[p.url] = was[p.url]
				}
				fmt.Printf("CHANGED FILE %s\n  schemes: %s\n", p.url, about)
			}
			continue
		}
		now[p.url] = benefitdata.Kept{Read: today, Prints: benefitdata.Prints(p.lines)}
		added, gone := benefitdata.Changed(was[p.url].Prints, p.lines)
		if len(added)+gone == 0 {
			continue
		}
		if changed++; !*update {
			now[p.url] = was[p.url]
		}
		fmt.Printf("CHANGED %s: %d new lines, %d gone\n  schemes: %s\n", p.url, len(added), gone, about)
		for i, l := range added {
			if i == shown {
				fmt.Printf("  … and %d more\n", len(added)-shown)
				break
			}
			fmt.Printf("  + %.200s\n", l)
		}
	}
	fmt.Printf("%d page(s), %d changed, %d not read. Rules last checked %s.\n", len(schemes), changed, failed, benefitdata.Checked)
	if !*update && !*dates {
		return
	}
	raw, err := json.MarshalIndent(now, "", " ")
	if err == nil {
		err = os.WriteFile(kept, append(raw, '\n'), 0o644)
	}
	if err != nil {
		log.Fatal(err)
	}
}

// readAll reads the pages, one at a time per office, and the offices side by side.
func readAll(schemes map[string][]string) []page {
	hosts := map[string][]string{}
	for u := range schemes {
		hosts[benefitdata.SourceHost(u)] = append(hosts[benefitdata.SourceHost(u)], u)
	}
	var (
		mu  sync.Mutex
		wg  sync.WaitGroup
		out []page
	)
	for _, urls := range hosts {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sort.Strings(urls)
			for _, u := range urls {
				p := read(u)
				mu.Lock()
				out = append(out, p)
				mu.Unlock()
				time.Sleep(gap)
			}
		}()
	}
	wg.Wait()
	sort.Slice(out, func(i, j int) bool { return out[i].url < out[j].url })
	return out
}

func read(u string) page {
	p := page{url: u}
	raw, kind, err := get(http.MethodGet, u)
	if err != nil {
		p.err = err
		return p
	}
	if strings.Contains(kind, "html") {
		p.lines = benefitdata.PageLines(string(raw))
		if len(p.lines) == 0 {
			p.err = fmt.Errorf("the page shows no text")
		}
		return p
	}
	p.print = benefitdata.Print(raw)
	if next := benefitdata.NextNote(u); next != "" {
		time.Sleep(gap)
		if _, kind, err := get(http.MethodHead, next); err == nil && strings.Contains(kind, "pdf") {
			p.next = next
		}
	}
	return p
}

func get(method, u string) ([]byte, string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, u, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("User-Agent", livecontacts.UserAgent)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("status %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxPage))
	return raw, resp.Header.Get("Content-Type"), err
}
