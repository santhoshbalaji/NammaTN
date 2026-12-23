package handler

// Search metadata and server-written text of the exams (/exams, /exams/:slug).
// Titles and descriptions mirror examsMeta in src/app/core/meta/page-meta.ts.

import (
	"nammatn/backend/internal/benefitdata"
	"nammatn/backend/internal/examdata"
)

const (
	seoExamHubPath        = "/exams"
	seoExamHubTitle       = "Which government jobs suit me? Age limit and qualification"
	seoExamHubDescription = "Answer a few questions and see the Tamil Nadu government exams you may write: TNPSC Group I, II and IV, police, teachers and nurses, with the rules."
	seoExamTitle          = "{exam}: age limit, qualification, stages"
	seoExamDesc           = "{exam}: {posts}. Age limit, qualification, stages and how to apply, from the official notice."
)

func seoExamHubBody(page *seoPage, l seoI18n) {
	body := &seoPlaceBodyData{Title: l.t("Which government jobs suit me?"), Text: []string{page.Description}, Hub: seoLink{seoHref(seoJobHubPath, l), l.t("Government jobs open now")}}
	for _, e := range examdata.Exams() {
		body.Stops = append(body.Stops, seoStop{seoHref(seoExamHubPath+"/"+e.Slug, l), benefitText(e.Name, l), benefitText(e.Posts, l)})
	}
	page.Body = body
}

// seoExamPage describes one exam; nil when there is none.
func seoExamPage(slug string, l seoI18n) *seoPage {
	e := examdata.BySlug(slug)
	if e == nil {
		return nil
	}
	name, posts := benefitText(e.Name, l), benefitText(e.Posts, l)
	p := map[string]string{"exam": name, "posts": posts}
	page := &seoPage{Path: seoExamHubPath + "/" + slug, Type: "article", Title: seoClip(l.tf(seoExamTitle, p), 66), Description: seoClip(l.tf(seoExamDesc, p), 158)}
	body := &seoPlaceBodyData{Title: name, Text: []string{posts}, Hub: seoLink{seoHref(seoExamHubPath, l), l.t("Which government jobs suit me?")}}
	add := func(label string, xs ...benefitdata.Text) {
		for _, x := range xs {
			body.Facts = append(body.Facts, seoFact{l.t(label), benefitText(x, l)})
		}
	}
	add("Age limit", e.Age.Text)
	for _, n := range e.Needs {
		add("What you need", n.Text)
	}
	add("What you need", e.Also...)
	add("Stages of the exam", e.Stages...)
	if e.Unclear != nil {
		body.Text = append(body.Text, benefitText(*e.Unclear, l))
	}
	for _, x := range []benefitdata.Link{e.Notice, e.Apply} {
		body.Stops = append(body.Stops, seoStop{URL: x.URL, Label: benefitText(x.Label, l)})
	}
	page.Body = body
	return page
}
