// Package budgetwatch checks the official listings for next year's budget
// documents (docs/budget-rollover-plan.md §3): the Finance Department's budget
// pages, the department Policy Notes on cms.tn.gov.in, CAG's Tamil Nadu state
// accounts and RBI's State Finances study. It only records what it finds and
// tells the admins; it parses, ingests and publishes nothing.
//
// A document counts when it answers 200, starts with %PDF, is larger than
// 50 KB, is linked with the watched year and is found on two consecutive
// polls. Its sha256 is kept, so a replaced file is reported as changed.
package budgetwatch

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	"nammatn/backend/internal/budgetdata"
	"nammatn/backend/internal/budgetyear"
	"nammatn/backend/internal/store"
)

// Source keys, shared with commitment_watch_sources (all prefixed
// store.BudgetWatchSourcePrefix so the commitment pages leave them out).
const (
	SourcePublications     = store.BudgetWatchSourcePrefix + "finance-publications"
	SourceSpeech           = store.BudgetWatchSourcePrefix + "finance-speech"
	SourceMTFP             = store.BudgetWatchSourcePrefix + "finance-mtfp"
	SourcePolicyNotes      = store.BudgetWatchSourcePrefix + "policy-notes"
	SourceCAGAppropriation = store.BudgetWatchSourcePrefix + "cag-appropriation"
	SourceCAGFinance       = store.BudgetWatchSourcePrefix + "cag-finance"
	SourceRBI              = store.BudgetWatchSourcePrefix + "rbi-state-finances"
)

const (
	userAgent    = "NammaTN-budgetwatch/1.0 (+https://nammatn.in)"
	minPDFBytes  = 50 << 10
	maxPDFBytes  = 200 << 20
	maxPageBytes = 8 << 20
	// After this many network failures in a row a host is left alone for the
	// rest of the run, so an unreachable server cannot stall it.
	hostGiveUp = 3
)

// Sources are the official addresses the watcher reads.
type Sources struct {
	Publications     string
	Speech           string
	MTFP             string
	PolicyNoteBase   string // folder of <code>_e_pn_<yyyy>_<yy>.pdf
	CAGAppropriation string
	CAGFinance       string
	RBIIndex         string
	// LinkHosts are the hosts a listed document may live on, besides the
	// listing's own host.
	LinkHosts []string
}

// DefaultSources are the live official listings.
func DefaultSources() Sources {
	const cag = "https://cag.gov.in/ae/tamil-nadu/en/state-accounts-report?defuat_account_report_type="
	return Sources{
		Publications:     "https://financedept.tn.gov.in/en/budget-publications/",
		Speech:           "https://financedept.tn.gov.in/en/budget-speech/",
		MTFP:             "https://financedept.tn.gov.in/en/mtfp/",
		PolicyNoteBase:   "https://cms.tn.gov.in/cms_migrated/document/docfiles/",
		CAGAppropriation: cag + "358",
		CAGFinance:       cag + "359",
		RBIIndex:         "https://www.rbi.org.in/Scripts/AnnualPublications.aspx?head=State+Finances+%3a+A+Study+of+Budgets",
		// d1jmc0u14z2tmp.cloudfront.net is where cag.gov.in serves its uploads.
		LinkHosts: []string{"cag.gov.in", "d1jmc0u14z2tmp.cloudfront.net", "rbidocs.rbi.org.in"},
	}
}

// Targets are the editions being watched for.
type Targets struct {
	Budget      string // Finance Department documents and Policy Notes
	CAG         string // the accounts year after the newest one on file
	RBI         string // the study edition after the one on file
	PolicyCodes []string
}

var ist = time.FixedZone("IST", 5*3600+1800)

// BudgetTarget is the budget year to watch for: the one after the year that
// was running three months ago. That is the next financial year from July to
// March, and stays on the new year from April to June, when its Policy Notes
// are still being tabled.
func BudgetTarget(now time.Time) string {
	start, _ := budgetyear.Parse(budgetyear.Running(now.In(ist).AddDate(0, -3, 0)))
	return budgetyear.Format(start + 1)
}

func nextYear(fy string) (string, error) {
	start, err := budgetyear.Parse(fy)
	if err != nil {
		return "", err
	}
	return budgetyear.Format(start + 1), nil
}

var policyCodeRe = regexp.MustCompile(`/([A-Za-z0-9_-]+?)_e_pn_\d{4}_\d{2}[^/]*\.pdf$`)

// TargetsAt works out what to watch from the data already on file.
func TargetsAt(now time.Time) (Targets, error) {
	t := Targets{Budget: BudgetTarget(now)}
	years, err := budgetdata.AppropriationYears()
	if err != nil {
		return t, err
	}
	if len(years) == 0 {
		return t, errors.New("no Appropriation Accounts on file")
	}
	if t.CAG, err = nextYear(years[0]); err != nil {
		return t, err
	}
	rbi, err := budgetdata.StateFinancesData()
	if err != nil {
		return t, err
	}
	if t.RBI, err = nextYear(rbi.Edition); err != nil {
		return t, err
	}
	reg, err := budgetdata.DepartmentDocuments()
	if err != nil {
		return t, err
	}
	seen := map[string]bool{}
	for _, d := range reg.Departments {
		for _, p := range d.PolicyNotes {
			if m := policyCodeRe.FindStringSubmatch(p.URL); m != nil && !seen[m[1]] {
				seen[m[1]] = true
				t.PolicyCodes = append(t.PolicyCodes, m[1])
			}
		}
	}
	sort.Strings(t.PolicyCodes)
	return t, nil
}

// Interval is the time between polls: every 2 hours from 1 February to
// 30 June (budget and Policy Note season), otherwise daily.
func Interval(now time.Time) time.Duration {
	if m := now.In(ist).Month(); m >= time.February && m <= time.June {
		return 2 * time.Hour
	}
	return 24 * time.Hour
}

// Store is what the watcher persists (store.ProgressStore).
type Store interface {
	UpsertWatchSource(ctx context.Context, key, name, url string) error
	MarkWatchRun(ctx context.Context, key string, items, matches int, runErr error) error
	BudgetWatchDocuments(ctx context.Context, fiscalYears []string) ([]store.BudgetWatchDocument, error)
	SaveBudgetWatchDocument(ctx context.Context, d store.BudgetWatchDocument) error
	ClaimBudgetWatchAlert(ctx context.Context, fiscalYear, dataset, signature string) (bool, error)
	ReleaseBudgetWatchAlert(ctx context.Context, fiscalYear, dataset, signature string) error
	AdminUserIDs(ctx context.Context) ([]string, error)
}

// Notifier is the in-app notification fan-out (store.NotificationStore).
type Notifier interface {
	EmitMany(ctx context.Context, recipients []string, in store.NotifyInput) error
}

// Watcher polls the sources. One run at a time.
type Watcher struct {
	store    Store
	notifier Notifier
	src      Sources
	client   *http.Client
	delay    time.Duration // pause between two requests to the same host
	targets  func(time.Time) (Targets, error)
	now      func() time.Time

	running atomic.Bool
	// Owned by the running poll.
	pages    map[string]cachedPage
	lastHit  map[string]time.Time
	failures map[string]int
}

type cachedPage struct {
	etag, lastModified, body string
}

// New returns a watcher over the live official sources. notifier may be nil.
func New(s Store, notifier Notifier) *Watcher {
	return &Watcher{
		store:    s,
		notifier: notifier,
		src:      DefaultSources(),
		client:   &http.Client{},
		delay:    time.Second,
		targets:  TargetsAt,
		now:      time.Now,
		pages:    map[string]cachedPage{},
		lastHit:  map[string]time.Time{},
		failures: map[string]int{},
	}
}

type listing struct {
	key, name, url string
	kind           pageKind
}

func (w *Watcher) listings() []listing {
	return []listing{
		{SourcePublications, "Finance Department — budget publications", w.src.Publications, pagePublications},
		{SourceSpeech, "Finance Department — budget speech", w.src.Speech, pageSpeech},
		{SourceMTFP, "Finance Department — Medium Term Fiscal Plan", w.src.MTFP, pageMTFP},
		{SourceCAGAppropriation, "CAG — Tamil Nadu Appropriation Accounts", w.src.CAGAppropriation, pageCAGAppropriation},
		{SourceCAGFinance, "CAG — Tamil Nadu Finance Accounts", w.src.CAGFinance, pageCAGFinance},
		{SourceRBI, "Reserve Bank of India — State Finances study", w.src.RBIIndex, pageRBI},
	}
}

// RegisterSources records the watched sources (idempotent).
func (w *Watcher) RegisterSources(ctx context.Context) error {
	for _, l := range w.listings() {
		if err := w.store.UpsertWatchSource(ctx, l.key, l.name, l.url); err != nil {
			return err
		}
	}
	return w.store.UpsertWatchSource(ctx, SourcePolicyNotes, "Department Policy Notes (cms.tn.gov.in)", w.src.PolicyNoteBase)
}

// Running reports whether a poll is in progress.
func (w *Watcher) Running() bool { return w.running.Load() }

// Start polls in the background unless a poll is already running.
func (w *Watcher) Start(timeout time.Duration) bool {
	if !w.running.CompareAndSwap(false, true) {
		return false
	}
	go func() {
		defer w.running.Store(false)
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		w.poll(ctx)
	}()
	return true
}

// Run polls every source once and waits; false when a poll was already running.
func (w *Watcher) Run(ctx context.Context) bool {
	if !w.running.CompareAndSwap(false, true) {
		return false
	}
	defer w.running.Store(false)
	w.poll(ctx)
	return true
}

func docKey(fy, u string) string { return fy + " " + u }

func (w *Watcher) poll(ctx context.Context) {
	defer func() {
		if p := recover(); p != nil {
			log.Printf("budget watch: %v", p)
		}
	}()
	t, err := w.targets(w.now())
	if err != nil {
		log.Printf("budget watch: %v", err)
		return
	}
	stored, err := w.store.BudgetWatchDocuments(ctx, []string{t.Budget, t.CAG, t.RBI})
	if err != nil {
		log.Printf("budget watch: %v", err)
		return
	}
	known := map[string]store.BudgetWatchDocument{}
	for _, d := range stored {
		known[docKey(d.FiscalYear, d.URL)] = d
	}
	w.failures = map[string]int{}

	// 1. Read the listings. The same file may be linked from several pages;
	// it is checked once per poll, so one poll never counts as two sightings.
	var found []Candidate
	listed := map[string]bool{}
	readOK := map[string]bool{}
	for _, l := range w.listings() {
		items, total, err := w.read(ctx, l, t)
		if err != nil {
			w.mark(ctx, l.key, 0, 0, err)
			continue
		}
		readOK[l.key] = true
		w.mark(ctx, l.key, total, len(items), nil)
		for _, c := range items {
			if k := docKey(c.FiscalYear, c.URL); !listed[k] {
				listed[k] = true
				found = append(found, c)
			}
		}
	}

	// 2. Check each linked document.
	for _, c := range found {
		prev, ok := known[docKey(c.FiscalYear, c.URL)]
		var res check
		if c.ListingOnly {
			sum := sha256.Sum256([]byte(c.Title + "\n" + c.URL))
			res = check{ok: true, sha: hex.EncodeToString(sum[:])}
		} else {
			res = w.verify(ctx, c.URL, prev)
		}
		var before *store.BudgetWatchDocument
		if ok {
			before = &prev
		}
		w.save(ctx, advance(before, c, res, w.now()))
	}

	// 3. Policy Notes have predictable names, so they are probed.
	w.probePolicyNotes(ctx, t, known, listed, readOK)

	// 4. A document that left a listing before its second sighting starts over.
	for k, d := range known {
		if !listed[k] && readOK[d.SourceKey] && d.ConfirmedAt == nil && d.SeenCount > 0 {
			d.SeenCount = 0
			d.CheckError = "no longer listed"
			w.save(ctx, d)
		}
	}

	w.alert(ctx, t)
}

func (w *Watcher) mark(ctx context.Context, key string, items, matches int, runErr error) {
	if runErr != nil {
		log.Printf("budget watch %s: %v", key, runErr)
	} else {
		log.Printf("budget watch %s: %d read, %d for the watched year", key, items, matches)
	}
	if err := w.store.MarkWatchRun(ctx, key, items, matches, runErr); err != nil {
		log.Printf("budget watch %s: record run: %v", key, err)
	}
}

func (w *Watcher) save(ctx context.Context, d store.BudgetWatchDocument) {
	if err := w.store.SaveBudgetWatchDocument(ctx, d); err != nil {
		log.Printf("budget watch: save %s: %v", d.URL, err)
	}
}

// read fetches and parses one listing.
func (w *Watcher) read(ctx context.Context, l listing, t Targets) ([]Candidate, int, error) {
	body, err := w.page(ctx, l.url)
	if err != nil {
		return nil, 0, err
	}
	base, err := url.Parse(l.url)
	if err != nil {
		return nil, 0, err
	}
	var items []Candidate
	var total int
	switch l.kind {
	case pageCAGAppropriation, pageCAGFinance:
		items, total, err = parseCAG(body, base, l.kind, t.CAG, l.key)
	case pageRBI:
		items, total, err = parseRBI(body, base, t.RBI, l.key)
	default:
		items, total, err = parseFinance(body, base, l.kind, t.Budget, l.key)
	}
	if err != nil {
		return nil, 0, err
	}
	allowed := items[:0]
	for _, c := range items {
		if w.allowedLink(base, c.URL) {
			allowed = append(allowed, c)
		}
	}
	return allowed, total, nil
}

// allowedLink keeps the watcher on official hosts: the listing's own host, or
// an HTTPS link to a listed document host.
func (w *Watcher) allowedLink(base *url.URL, raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	if u.Host == base.Host {
		return true
	}
	if u.Scheme != "https" {
		return false
	}
	for _, h := range w.src.LinkHosts {
		if u.Host == h {
			return true
		}
	}
	return false
}

// do sends one polite request: one at a time per host, with a pause between.
func (w *Watcher) do(ctx context.Context, method, raw string, header map[string]string, timeout time.Duration) (*http.Response, context.CancelFunc, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, nil, err
	}
	if w.failures[u.Host] >= hostGiveUp {
		return nil, nil, fmt.Errorf("%s is not answering", u.Host)
	}
	if wait := time.Until(w.lastHit[u.Host].Add(w.delay)); w.delay > 0 && wait > 0 {
		select {
		case <-ctx.Done():
			return nil, nil, ctx.Err()
		case <-time.After(wait):
		}
	}
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	req, err := http.NewRequestWithContext(reqCtx, method, raw, nil)
	if err != nil {
		cancel()
		return nil, nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	for k, v := range header {
		if v != "" {
			req.Header.Set(k, v)
		}
	}
	res, err := w.client.Do(req)
	w.lastHit[u.Host] = time.Now()
	if err != nil {
		cancel()
		w.failures[u.Host]++
		return nil, nil, err
	}
	w.failures[u.Host] = 0
	return res, cancel, nil
}

func done(res *http.Response, cancel context.CancelFunc) {
	res.Body.Close()
	cancel()
}

// page returns a listing's HTML, using a conditional GET when it was read before.
func (w *Watcher) page(ctx context.Context, raw string) (string, error) {
	cached, ok := w.pages[raw]
	header := map[string]string{"Accept": "text/html"}
	if ok {
		header["If-None-Match"], header["If-Modified-Since"] = cached.etag, cached.lastModified
	}
	res, cancel, err := w.do(ctx, http.MethodGet, raw, header, 90*time.Second)
	if err != nil {
		return "", err
	}
	defer done(res, cancel)
	if ok && res.StatusCode == http.StatusNotModified {
		return cached.body, nil
	}
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%s: HTTP %d", raw, res.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, maxPageBytes))
	if err != nil {
		return "", err
	}
	w.pages[raw] = cachedPage{etag: res.Header.Get("ETag"), lastModified: res.Header.Get("Last-Modified"), body: string(b)}
	return string(b), nil
}

// check is the outcome of looking at one document.
type check struct {
	ok bool
	// transient: the server could not be asked (network, 5xx); nothing is
	// concluded about the document.
	transient          bool
	reason             string
	sha                string
	size               int64
	etag, lastModified string
}

func httpFailure(status int) check {
	return check{reason: fmt.Sprintf("HTTP %d", status), transient: status >= 500 || status == http.StatusTooManyRequests}
}

// verify downloads a document (or confirms it is unchanged) and applies the
// 200, %PDF and size rules.
func (w *Watcher) verify(ctx context.Context, raw string, prev store.BudgetWatchDocument) check {
	header := map[string]string{}
	if prev.SHA256 != "" {
		header["If-None-Match"], header["If-Modified-Since"] = prev.ETag, prev.LastModified
	}
	res, cancel, err := w.do(ctx, http.MethodGet, raw, header, 10*time.Minute)
	if err != nil {
		return check{transient: true, reason: err.Error()}
	}
	defer done(res, cancel)
	same := check{ok: true, sha: prev.SHA256, size: prev.SizeBytes, etag: prev.ETag, lastModified: prev.LastModified}
	if res.StatusCode == http.StatusNotModified && prev.SHA256 != "" {
		return same
	}
	if res.StatusCode != http.StatusOK {
		return httpFailure(res.StatusCode)
	}
	etag, modified := res.Header.Get("ETag"), res.Header.Get("Last-Modified")
	// Some hosts ignore conditional requests: identical validators and length
	// mean the same file, so the body is not downloaded again.
	if prev.SHA256 != "" && modified != "" && modified == prev.LastModified && etag == prev.ETag && res.ContentLength == prev.SizeBytes {
		return same
	}
	body := bufio.NewReader(res.Body)
	if magic, _ := body.Peek(4); string(magic) != "%PDF" {
		return check{reason: "not a PDF (the server sent " + strings.SplitN(res.Header.Get("Content-Type")+";", ";", 2)[0] + ")"}
	}
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(body, maxPDFBytes+1))
	switch {
	case err != nil:
		return check{transient: true, reason: "download stopped: " + err.Error()}
	case n > maxPDFBytes:
		return check{reason: "larger than 200 MB"}
	case n <= minPDFBytes:
		return check{reason: fmt.Sprintf("only %d KB (a budget document is larger than 50 KB)", n>>10)}
	}
	return check{ok: true, sha: hex.EncodeToString(h.Sum(nil)), size: n, etag: etag, lastModified: modified}
}

// advance applies one poll's result to a document's record.
func advance(prev *store.BudgetWatchDocument, c Candidate, res check, now time.Time) store.BudgetWatchDocument {
	d := store.BudgetWatchDocument{FirstSeenAt: now}
	if prev != nil {
		d = *prev
	}
	d.FiscalYear, d.Dataset, d.URL, d.Title, d.Item, d.SourceKey, d.ListingOnly = c.FiscalYear, c.Dataset, c.URL, c.Title, c.Item, c.SourceKey, c.ListingOnly
	if !res.ok {
		d.CheckError = res.reason
		if !res.transient && d.ConfirmedAt == nil {
			d.SeenCount = 0
		}
		return d
	}
	if d.SHA256 != "" && d.SHA256 != res.sha {
		if d.ConfirmedAt != nil {
			d.PreviousSHA256 = d.SHA256
			d.ChangedAt = &now
		} else {
			d.SeenCount = 0 // still being uploaded: count the new file from here
		}
	}
	d.CheckError = ""
	d.SHA256, d.SizeBytes, d.ETag, d.LastModified = res.sha, res.size, res.etag, res.lastModified
	d.LastSeenAt = &now
	d.SeenCount++
	if d.ConfirmedAt == nil && d.SeenCount >= 2 {
		d.ConfirmedAt = &now
	}
	return d
}

func (w *Watcher) probePolicyNotes(ctx context.Context, t Targets, known map[string]store.BudgetWatchDocument, listed, readOK map[string]bool) {
	start, err := budgetyear.Parse(t.Budget)
	if err != nil || len(t.PolicyCodes) == 0 {
		return
	}
	suffix := fmt.Sprintf("_e_pn_%d_%02d.pdf", start, (start+1)%100)
	probed, found, failed := 0, 0, 0
	var firstErr error
	for _, code := range t.PolicyCodes {
		raw := w.src.PolicyNoteBase + code + suffix
		k := docKey(t.Budget, raw)
		c := Candidate{Dataset: DatasetPolicyNotes, FiscalYear: t.Budget, URL: raw, Title: code + suffix, Item: code, SourceKey: SourcePolicyNotes}
		prev, seen := known[k]
		probed++
		if !seen {
			exists, err := w.exists(ctx, raw)
			if err != nil {
				failed++
				if firstErr == nil {
					firstErr = err
				}
				continue
			}
			if !exists {
				continue
			}
		}
		res := w.verify(ctx, raw, prev)
		if res.transient {
			failed++
			if firstErr == nil {
				firstErr = errors.New(res.reason)
			}
		}
		// A guessed address is recorded only once a real PDF has been there:
		// a "not found" page served as 200 is not a document.
		if !seen && !res.ok {
			continue
		}
		listed[k] = true
		var before *store.BudgetWatchDocument
		if seen {
			before = &prev
		}
		if res.ok {
			found++
		}
		w.save(ctx, advance(before, c, res, w.now()))
	}
	u, _ := url.Parse(w.src.PolicyNoteBase)
	if firstErr != nil && (failed == probed || (u != nil && w.failures[u.Host] >= hostGiveUp)) {
		w.mark(ctx, SourcePolicyNotes, 0, 0, firstErr)
		return
	}
	readOK[SourcePolicyNotes] = true
	w.mark(ctx, SourcePolicyNotes, probed, found, nil)
}

// exists asks whether a guessed address has a file: HEAD, or the first bytes
// when the server refuses HEAD.
func (w *Watcher) exists(ctx context.Context, raw string) (bool, error) {
	res, cancel, err := w.do(ctx, http.MethodHead, raw, nil, 30*time.Second)
	if err != nil {
		return false, err
	}
	done(res, cancel)
	switch res.StatusCode {
	case http.StatusOK:
		return true, nil
	case http.StatusNotFound, http.StatusGone:
		return false, nil
	case http.StatusForbidden, http.StatusMethodNotAllowed, http.StatusNotImplemented:
	default:
		return false, fmt.Errorf("%s: HTTP %d", raw, res.StatusCode)
	}
	res, cancel, err = w.do(ctx, http.MethodGet, raw, map[string]string{"Range": "bytes=0-1023"}, 30*time.Second)
	if err != nil {
		return false, err
	}
	defer done(res, cancel)
	switch res.StatusCode {
	case http.StatusOK, http.StatusPartialContent:
		magic := make([]byte, 4)
		_, err := io.ReadFull(res.Body, magic)
		return err == nil && string(magic) == "%PDF", nil
	case http.StatusNotFound, http.StatusGone:
		return false, nil
	}
	return false, fmt.Errorf("%s: HTTP %d", raw, res.StatusCode)
}

// alert tells the admins once when a dataset is first detected, and once for
// each later replacement of a confirmed file.
func (w *Watcher) alert(ctx context.Context, t Targets) {
	if w.notifier == nil {
		return
	}
	docs, err := w.store.BudgetWatchDocuments(ctx, []string{t.Budget, t.CAG, t.RBI})
	if err != nil {
		log.Printf("budget watch: alerts: %v", err)
		return
	}
	var admins []string
	for _, d := range Summaries(t, docs) {
		var signature string
		switch d.State {
		case StateDetected:
			signature = "detected"
		case StateChanged:
			signature = fmt.Sprintf("changed:%d", d.ChangedAt.Unix())
		default:
			continue
		}
		claimed, err := w.store.ClaimBudgetWatchAlert(ctx, d.FiscalYear, d.Key, signature)
		if err != nil || !claimed {
			if err != nil {
				log.Printf("budget watch: claim alert %s: %v", d.Key, err)
			}
			continue
		}
		if admins == nil {
			admins, err = w.store.AdminUserIDs(ctx)
		}
		if err == nil && len(admins) > 0 {
			err = w.notifier.EmitMany(ctx, admins, notification(d))
		}
		if err != nil || len(admins) == 0 {
			// Nobody was told: try again on the next poll.
			if err != nil {
				log.Printf("budget watch: notify %s: %v", d.Key, err)
			}
			if err := w.store.ReleaseBudgetWatchAlert(ctx, d.FiscalYear, d.Key, signature); err != nil {
				log.Printf("budget watch: release alert %s: %v", d.Key, err)
			}
		}
	}
}

var datasetNames = map[string][2]string{
	DatasetDemandBooks:      {"Demand books", "கோரிக்கைப் புத்தகங்கள்"},
	DatasetSpeech:           {"Budget speech", "வரவுசெலவுத் திட்ட உரை"},
	DatasetCitizenBudget:    {"Citizen budget", "குடிமக்கள் வரவுசெலவுத் திட்டம்"},
	DatasetMTFP:             {"Medium Term Fiscal Plan", "நடுத்தர கால நிதித் திட்டம்"},
	DatasetWorksBooks:       {"Works books", "பணிகள் விவர நூல்கள்"},
	DatasetPub60:            {"Receipts book (Publication 60)", "வரவினங்கள் நூல் (வெளியீடு 60)"},
	DatasetPolicyNotes:      {"Policy Notes", "கொள்கை விளக்கக் குறிப்புகள்"},
	DatasetCAGAppropriation: {"CAG Appropriation Accounts", "CAG ஒதுக்கீட்டுக் கணக்குகள்"},
	DatasetCAGFinance:       {"CAG Finance Accounts", "CAG நிதிக் கணக்குகள்"},
	DatasetRBI:              {"RBI State Finances study", "RBI மாநில நிதி ஆய்வு"},
}

func notification(d Dataset) store.NotifyInput {
	name := datasetNames[d.Key]
	title, titleTa := fmt.Sprintf("%s %s: published", name[0], d.FiscalYear), fmt.Sprintf("%s %s: வெளியாகியுள்ளது", name[1], d.FiscalYear)
	if d.State == StateChanged {
		title, titleTa = fmt.Sprintf("%s %s: a file was replaced", name[0], d.FiscalYear), fmt.Sprintf("%s %s: ஒரு கோப்பு மாற்றப்பட்டுள்ளது", name[1], d.FiscalYear)
	}
	return store.NotifyInput{
		Type:    "budget_watch_" + d.Key + "_" + d.FiscalYear,
		Title:   title,
		TitleTa: titleTa,
		Body:    "Open Budget rollover for the documents and the next step.",
		BodyTa:  "ஆவணங்களுக்கும் அடுத்த படிக்கும் வரவுசெலவுத் திட்ட ஆண்டு மாற்றப் பக்கத்தைத் திறக்கவும்.",
	}
}
