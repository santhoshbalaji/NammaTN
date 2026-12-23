package handler

// Search metadata and server-written text of the benefits finder (/benefits,
// /benefits/:slug). Titles and descriptions mirror benefitsMeta in
// src/app/core/meta/page-meta.ts.

import "nammatn/backend/internal/benefitdata"

const (
	seoBenefitHubPath        = "/benefits"
	seoBenefitHubTitle       = "Tamil Nadu government schemes: which benefits can I get?"
	seoBenefitHubDescription = "Answer a few questions and see the pensions, scholarships, loans and other Tamil Nadu government help you may get, with the papers and how to apply."
	seoBenefitTitle          = "{scheme}: who can get it, how to apply"
	seoBenefitDesc           = "{scheme}: {get}. Who can get it in Tamil Nadu, the papers to keep ready, the steps to apply and the official source."
)

func benefitText(t benefitdata.Text, l seoI18n) string { return l.pick(t.En, t.Ta) }

func seoBenefitHubBody(page *seoPage, l seoI18n) {
	body := &seoPlaceBodyData{Title: l.t("Which benefits can I get?"), Text: []string{page.Description}, Hub: seoLink{seoHref(seoJobHubPath, l), l.t("Government jobs open now")}}
	for _, s := range benefitdata.Schemes() {
		body.Stops = append(body.Stops, seoStop{seoHref(seoBenefitHubPath+"/"+s.Slug, l), benefitText(s.Name, l), benefitText(s.Get, l)})
	}
	page.Body = body
}

// seoBenefitPage describes one scheme; nil when there is none.
func seoBenefitPage(slug string, l seoI18n) *seoPage {
	s := benefitdata.BySlug(slug)
	if s == nil {
		return nil
	}
	name, get := benefitText(s.Name, l), benefitText(s.Get, l)
	p := map[string]string{"scheme": name, "get": get}
	page := &seoPage{Path: seoBenefitHubPath + "/" + slug, Type: "article", Title: seoClip(l.tf(seoBenefitTitle, p), 66), Description: seoClip(l.tf(seoBenefitDesc, p), 158)}
	body := &seoPlaceBodyData{Title: name, Text: []string{get}, Hub: seoLink{seoHref(seoBenefitHubPath, l), l.t("Which benefits can I get?")}}
	add := func(label string, xs []benefitdata.Text) {
		for _, x := range xs {
			body.Facts = append(body.Facts, seoFact{l.t(label), benefitText(x, l)})
		}
	}
	for _, x := range s.More {
		body.Text = append(body.Text, benefitText(x, l))
	}
	for _, n := range s.Needs {
		body.Facts = append(body.Facts, seoFact{l.t("Who can get it"), benefitText(n.Text, l)})
	}
	add("Who can get it", s.Also)
	if s.Unclear != nil {
		add("Who can get it", []benefitdata.Text{*s.Unclear})
	}
	add("Papers", s.Docs)
	add("How to apply", s.Steps)
	add("Where to ask", []benefitdata.Text{s.Office})
	for _, x := range s.Sources {
		body.Stops = append(body.Stops, seoStop{URL: x.URL, Label: benefitText(x.Label, l)})
	}
	page.Body = body
	return page
}
