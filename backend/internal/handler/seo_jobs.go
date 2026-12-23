package handler

// Search metadata and server-written text of the government jobs pages
// (/jobs, /jobs/:district). Titles and descriptions mirror jobsMeta in
// src/app/core/meta/page-meta.ts.

import (
	"context"
	"maps"
	"slices"
	"strconv"
	"strings"

	"nammatn/backend/internal/jobdata"
	"nammatn/backend/internal/store"
)

const (
	seoJobHubPath        = "/jobs"
	seoJobHubTitle       = "Government jobs in Tamil Nadu open now: 38 districts and TNPSC"
	seoJobHubDescription = "Government jobs you can apply for today in Tamil Nadu, with the last date and the official notice: 38 districts, TNPSC, TRB and UPSC. Checked every day."
	seoJobTitle          = "Government jobs in {district} district: last dates, notices"
	seoJobDesc           = "Government jobs open now in {district} district, with the last date and the official notice, and the TNPSC, TRB and UPSC exams open to all. Checked every day."
)

type seoJobSource interface {
	Board(ctx context.Context) (*store.JobBoard, error)
}

// SetJobs gives the pages the job notices.
func (h *SEOHeadHandler) SetJobs(j seoJobSource) { h.jobs = j }

func (h *SEOHeadHandler) jobBoard(ctx context.Context) *store.JobBoard {
	if h.jobs == nil {
		return nil
	}
	b, err := h.jobs.Board(ctx)
	if err != nil {
		return nil
	}
	return b
}

func jobText(t jobdata.Text, l seoI18n) string { return l.pick(t.En, t.Ta) }

// jobName is what the page calls a job: its posts, else the notice's title.
func jobName(r *jobRow, l seoI18n) string {
	if len(r.Posts) == 0 {
		return l.pick(r.Title, r.TitleTa)
	}
	names := make([]string, 0, 3)
	for _, x := range r.Posts[:min(3, len(r.Posts))] {
		names = append(names, jobText(x, l))
	}
	out := strings.Join(names, ", ")
	if n := len(r.Posts) - 3; n > 0 {
		out += l.pick(" and "+strconv.Itoa(n)+" more", ", மேலும் "+strconv.Itoa(n))
	}
	return out
}

func jobFacts(rows []jobRow, keep func(*jobRow) bool, l seoI18n) []seoFact {
	var out []seoFact
	for i := range rows {
		r := &rows[i]
		if !keep(r) {
			continue
		}
		last := l.pick("see the notice", "அறிவிப்பைப் பார்க்கவும்")
		if r.LastDate != "" {
			last = l.pick("last date ", "கடைசி நாள் ") + wardDay(r.LastDate, l)
		}
		out = append(out, seoFact{jobName(r, l), last})
	}
	return out
}

func statewide(r *jobRow) bool { return r.DistrictSlug == "" }

func seoJobHubBody(page *seoPage, b *store.JobBoard, l seoI18n) {
	body := &seoPlaceBodyData{Title: l.t("Government jobs open now"), Text: []string{page.Description}, Hub: seoLink{seoHref("/tamil-nadu/districts", l), l.t("Districts")}}
	var open []jobRow
	if b != nil {
		open = jobsOpen(b, istNow())
		body.Facts = jobFacts(open, statewide, l)
	}
	count := map[string]int{}
	for _, r := range open {
		count[r.DistrictSlug]++
	}
	for _, slug := range slices.Sorted(maps.Keys(damDistrict)) {
		s := seoStop{URL: seoHref(seoJobHubPath+"/"+slug, l), Label: l.tf("Government jobs in {district} district", map[string]string{"district": damText(damDistrict[slug], l)})}
		if n := count[slug]; n > 0 {
			s.Note = strconv.Itoa(n) + l.pick(" open now", " வேலைகள்")
		}
		body.Stops = append(body.Stops, s)
	}
	page.Body = body
}

// seoJobDistrictPage describes the jobs of one district; nil when there is none.
func seoJobDistrictPage(slug string, b *store.JobBoard, l seoI18n) *seoPage {
	d, ok := damDistrict[slug]
	if !ok {
		return nil
	}
	p := map[string]string{"district": damText(d, l)}
	page := &seoPage{Path: seoJobHubPath + "/" + slug, Type: "website", Title: seoClip(l.tf(seoJobTitle, p), 66), Description: seoClip(l.tf(seoJobDesc, p), 158)}
	body := &seoPlaceBodyData{Title: l.tf("Government jobs in {district} district", p), Text: []string{page.Description}, Hub: seoLink{seoHref(seoJobHubPath, l), l.t("Government jobs open now")}}
	if b != nil {
		open := jobsOpen(b, istNow())
		body.Facts = append(jobFacts(open, func(r *jobRow) bool { return r.DistrictSlug == slug }, l), jobFacts(open, statewide, l)...)
	}
	page.Body = body
	return page
}
