package commitwatch

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"nammatn/backend/internal/store"
)

// Watched listings. Both are server-rendered HTML that the production server
// can reach; the per-department G.O. pages are not watched (they redirect and
// differ by department).
const (
	SourcePress   = "tn-press-releases"
	SourceGazette = "tn-gazette-extraordinary"

	pressURL    = "https://www.tn.gov.in/press_release.php"
	pressArch   = "https://www.tn.gov.in/press_release_archieves.php?field_press_date_value=%s&field_press_month_value=%s"
	gazetteURL  = "https://stationeryprinting.tn.gov.in/extra_ordinary_lists.php?id=%s"
	gazetteBase = "https://stationeryprinting.tn.gov.in"
)

// pledgeKeywords are the phrases (case-insensitive, whole words) that make a
// document worth a staff review for a manifesto pledge, keyed by the pledge
// title in the register. Broad on purpose: a person decides, so a missed
// document costs more than an extra one in the queue.
var pledgeKeywords = map[string][]string{
	"₹2,500 monthly assistance for women heads of family":                  {"magalir urimai", "madhippumigu magalir", "women heads of family", "women head of family"},
	"8 grams of gold and a silk saree for brides":                          {"annan seer", "gold coin", "marriage assistance", "silk saree"},
	"₹3,000 monthly pension for seniors, widows and the differently-abled": {"old age pension", "widow pension", "social security pension", "disability pension", "differently abled pension"},
	"₹15,000 a year for mothers of schoolgirls":                            {"girl students", "schoolgirls", "mothers of girl"},
	"Interest-free loans up to ₹5 lakh for women's Self-Help Groups":       {"self-help group", "self help group", "self-help groups", "self help groups", "shg", "shgs"},
	"₹4,000 monthly unemployment allowance for graduates":                  {"unemployment allowance", "unemployment assistance", "unemployed graduates", "unemployed youth"},
	"₹2,500 monthly allowance for unemployed diploma holders":              {"diploma holders", "unemployed diploma"},
	"₹8,000 monthly allowance for unemployed ITI holders":                  {"iti holders", "iti graduates", "unemployed iti"},
	"Collateral-free education loans up to ₹20 lakh":                       {"education loan", "education loans"},
	"Free AI-powered competitive-exam coaching":                            {"competitive exam", "competitive exams", "competitive examination", "competitive examinations", "free coaching"},
	"100 residential Kamarajar Special Schools":                            {"kamarajar schools", "schools of excellence", "residential school", "residential schools"},
	"₹25 lakh family health insurance":                                     {"cmchis", "health insurance", "comprehensive health insurance"},
	"Free annual health check-ups and hospital modernisation":              {"nalam 360", "health check", "health checkup", "health check-up", "health check-ups", "master health"},
	"Full crop-loan waiver for small farmers":                              {"crop loan", "crop loans", "loan waiver"},
	"Legally guaranteed MSP for paddy and sugarcane":                       {"minimum support price", "msp", "paddy procurement", "sugarcane incentive", "procurement price"},
	"₹27,000 lean-season relief and subsidised diesel for fishermen":       {"lean period", "lean season", "fishing ban", "fishermen relief", "diesel subsidy"},
	"₹25 lakh accident insurance and statutory MSP for fish":               {"fishermen accident", "group accident insurance", "price for fish"},
	"200 units of free electricity per household every month":              {"free electricity", "free units", "200 units"},
	"Piped drinking water to every household":                              {"drinking water", "jal jeevan", "tap connection", "tap connections", "combined water supply"},
	"Six free LPG cylinders a year":                                        {"lpg", "cooking gas", "annapoorani", "gas cylinder", "gas cylinders"},
	"Police pay raised to ₹25,000 with hardship allowance":                 {"police constables", "hardship allowance", "police pay"},
	"Permanent jobs for long-serving temporary staff":                      {"regularisation", "regularization", "temporary teachers", "part-time teachers", "contract employees", "permanent posts"},
	"Transparent, time-bound government recruitment":                       {"recruitment", "tnpsc", "annual planner"},
	"Business licences within 21 days":                                     {"single window", "business facilitation", "investment promotion commission", "ease of doing business"},
}

type rule struct {
	title string
	re    *regexp.Regexp
}

var rules = func() []rule {
	var out []rule
	for title, kws := range pledgeKeywords {
		parts := make([]string, len(kws))
		for i, k := range kws {
			parts[i] = regexp.QuoteMeta(k)
		}
		out = append(out, rule{title, regexp.MustCompile(`(?i)\b(` + strings.Join(parts, "|") + `)\b`)})
	}
	return out
}()

// Match returns the pledge titles a document title matches and the phrases found.
func Match(title string) (pledges []string, phrases []string) {
	seen := map[string]bool{}
	for _, r := range rules {
		found := r.re.FindAllString(title, -1)
		if len(found) == 0 {
			continue
		}
		pledges = append(pledges, r.title)
		for _, f := range found {
			if k := strings.ToLower(f); !seen[k] {
				seen[k] = true
				phrases = append(phrases, k)
			}
		}
	}
	return pledges, phrases
}

// Generic words that never identify a budget announcement on their own.
var genericWords = map[string]bool{
	"scheme": true, "schemes": true, "programme": true, "program": true, "project": true, "projects": true, "expansion": true,
	"initiative": true, "support": true, "allocation": true, "subsidy": true, "subsidies": true, "plan": true, "sub-plan": true,
	"development": true, "rural": true, "urban": true, "state": true, "special": true, "components": true, "component": true,
	"comprehensive": true, "infrastructure": true, "electricity": true, "consumer": true, "food": true, "employment": true,
	"transport": true, "undertaking": true, "compensation": true, "houses": true, "housing": true, "schools": true, "school": true,
	"students": true, "student": true, "for": true, "of": true, "the": true, "and": true, "in": true, "to": true, "new": true,
	"scholarship": true, "farmers": true, "women": true, "centres": true, "centre": true, "phase": true, "mission": true,
	"thittam": true, "fund": true, "grant": true, "grants": true, "assistance": true, "district": true, "districts": true,
}

// trailing words dropped from an announcement title before matching
// ("Vetri Laptop Scheme" → "vetri laptop").
var trailingWords = map[string]bool{"scheme": true, "programme": true, "program": true, "project": true, "expansion": true, "initiative": true}

type annRule struct {
	id     string
	phrase string
	re     *regexp.Regexp
}

// AnnouncementRules turns budget announcement titles into phrase rules. A
// title is used only if, after dropping a trailing "scheme"/"programme"…, it
// keeps at least two words and one that is not generic.
func AnnouncementRules(titles map[string]string) []annRule {
	var out []annRule
	for id, title := range titles {
		words := strings.Fields(strings.ToLower(title))
		for len(words) > 0 && trailingWords[words[len(words)-1]] {
			words = words[:len(words)-1]
		}
		distinctive := false
		for _, w := range words {
			w = strings.Trim(w, "()’'\",.:")
			if w != "" && !genericWords[w] && !strings.ContainsAny(w[:1], "0123456789₹") {
				distinctive = true
			}
		}
		phrase := strings.Join(words, " ")
		if len(words) < 2 || !distinctive || len(phrase) < 8 {
			continue
		}
		out = append(out, annRule{id, phrase, regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(phrase) + `\b`)})
	}
	return out
}

// MatchAnnouncements returns the registry ids whose phrase appears in a title.
func MatchAnnouncements(rules []annRule, title string) (ids []string, phrases []string) {
	for _, r := range rules {
		if r.re.MatchString(title) {
			ids = append(ids, r.id)
			phrases = append(phrases, r.phrase)
		}
	}
	return ids, phrases
}

func get(ctx context.Context, url string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; NammaTN commitment tracker)")
	req.Header.Set("Accept", "text/html")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%s: HTTP %d", url, res.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	return string(b), err
}

func b64(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }

// pressPages: the current list, this month's archive and, early in a month,
// last month's (the current list only shows the newest releases).
func pressPages(now time.Time) []string {
	pages := []string{pressURL, fmt.Sprintf(pressArch, b64(now.Format("2006")), b64(now.Format("01")))}
	if now.Day() <= 3 {
		p := now.AddDate(0, 0, -now.Day())
		pages = append(pages, fmt.Sprintf(pressArch, b64(p.Format("2006")), b64(p.Format("01"))))
	}
	return pages
}

// RegisterSources records the watched listings (idempotent).
func RegisterSources(ctx context.Context, ps *store.ProgressStore) error {
	if err := ps.UpsertWatchSource(ctx, SourcePress, "Government press releases (tn.gov.in)", pressURL); err != nil {
		return err
	}
	return ps.UpsertWatchSource(ctx, SourceGazette, "Tamil Nadu Government Gazette, extraordinary issues", fmt.Sprintf(gazetteURL, b64(time.Now().Format("2006"))))
}

// Run reads every watched listing once and queues new matching documents.
// Documents older than the 2026 government (before 10 May 2026) are ignored.
func Run(ctx context.Context, ps *store.ProgressStore, now time.Time) {
	pledgeIDs, err := ps.ManifestoPledges(ctx)
	if err != nil {
		log.Printf("commitment watch: %v", err)
		return
	}
	fy, annTitles, err := ps.AnnouncementTitles(ctx)
	if err != nil {
		log.Printf("commitment watch: budget announcements: %v", err)
	}
	annRules := AnnouncementRules(annTitles)
	since := time.Date(2026, 5, 10, 0, 0, 0, 0, time.UTC)
	run := func(key string, pages []string, parse func(string) []Item) {
		var items []Item
		var firstErr error
		for _, u := range pages {
			page, err := get(ctx, u)
			if err != nil {
				if firstErr == nil {
					firstErr = err
				}
				continue
			}
			items = append(items, parse(page)...)
		}
		if len(items) == 0 && firstErr != nil {
			_ = ps.MarkWatchRun(ctx, key, 0, 0, firstErr)
			log.Printf("commitment watch %s: %v", key, firstErr)
			return
		}
		matches, added := 0, 0
		for _, it := range items {
			if it.Date.Before(since) {
				continue
			}
			titles, phrases := Match(it.Title)
			var ids []int
			for _, t := range titles {
				if id, ok := pledgeIDs[t]; ok {
					ids = append(ids, id)
				}
			}
			regIDs, annPhrases := MatchAnnouncements(annRules, it.Title)
			if len(ids) == 0 && len(regIDs) == 0 {
				continue
			}
			phrases = append(phrases, annPhrases...)
			matches++
			ok, err := ps.QueueCandidate(ctx, key, it.URL, it.Title, it.Date, ids, fy, regIDs, phrases)
			if err != nil {
				log.Printf("commitment watch %s: queue %s: %v", key, it.URL, err)
				continue
			}
			if ok {
				added++
			}
		}
		_ = ps.MarkWatchRun(ctx, key, len(items), matches, nil)
		log.Printf("commitment watch %s: %d documents read, %d match a pledge or budget announcement, %d new for review", key, len(items), matches, added)
	}
	run(SourcePress, pressPages(now), ParsePressReleases)
	run(SourceGazette, []string{fmt.Sprintf(gazetteURL, b64(now.Format("2006")))}, func(p string) []Item {
		return ParseGazetteExtraordinary(p, gazetteBase)
	})
}
