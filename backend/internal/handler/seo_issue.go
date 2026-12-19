package handler

// Search metadata and the server-written body of a citizen report
// (/issues/{id}). Only public reports reach here (seo_head.go answers hidden
// ones as missing), and every word a citizen typed is masked for phone numbers
// and emails first. No coordinates and no reporter name, anywhere.

import (
	"strconv"
	"strings"

	"nammatn/backend/internal/store"
)

const seoIssueHubPath = "/issues"

var seoIssueStatusLabel = map[string]string{
	"unverified":   "Unverified",
	"verified":     "Verified",
	"disputed":     "Disputed",
	"fix_pending":  "Fix reported",
	"resolved":     "Resolved",
	"fix_disputed": "Fix disputed",
}

// seoIssuePage mirrors issue-detail.component setMeta (English-only wording in
// the head). A thin report (store.IssueIndexable) is noindex, with no
// structured data and no body.
func seoIssuePage(base string, i *store.SEOIssue, l seoI18n) seoPage {
	where := seoJoin(", ", i.ACName, i.DistrictName)
	status, ok := seoIssueStatusLabel[i.DisplayStatus()]
	if !ok {
		status = "Unverified"
	}
	// Search snippets must not carry a phone number or email a reporter typed.
	title := store.MaskContactDetails(strings.TrimSpace(i.Title))
	text := store.MaskContactDetails(strings.TrimSpace(i.Description))
	first := text
	if first == "" {
		cat := i.CategoryName
		if cat == "" {
			cat = "Civic"
		}
		first = cat + " issue reported on NammaTN."
	}
	parts := []string{first}
	if where != "" {
		parts = append(parts, "Location: "+where+".")
	}
	parts = append(parts, "Status: "+status+".")
	page := seoPage{
		Title:       seoIssueTitle(title, where, i.ID),
		Description: strings.Join(parts, " "),
		Path:        seoIssuePath(i.ID),
		Type:        "article",
		Image:       i.PhotoURL,
		NoIndex:     !i.Indexable(),
	}
	if !page.NoIndex {
		if title == "" {
			title = "Issue"
		}
		page.JSONLD = seoIssueJSONLD(base, i, page, title, text, where, l)
		page.Body = seoIssueBody(i, title, text, where, status, l)
	}
	return page
}

func seoIssuePath(id int) string { return seoIssueHubPath + "/" + strconv.Itoa(id) }

// seoIssueJSONLD is a plain WebPage: a report has no public author, so it is
// not a forum post. The place is named, never located.
func seoIssueJSONLD(base string, i *store.SEOIssue, page seoPage, title, text, where string, l seoI18n) any {
	url := base + page.Path
	web := ldObject{
		"@type":        "WebPage",
		"url":          url,
		"name":         page.Title,
		"description":  page.Description,
		"dateCreated":  i.CreatedAt,
		"dateModified": i.UpdatedAt,
		"inLanguage":   seoTextLang(title + " " + text),
	}
	if where != "" {
		web["contentLocation"] = ldObject{"@type": "Place", "name": where}
	}
	if photo := seoPhotoURL(i.PhotoURL); photo != "" {
		if strings.HasPrefix(photo, "/") {
			photo = base + photo
		}
		web["primaryImageOfPage"] = ldObject{"@type": "ImageObject", "url": photo}
	}
	return ldObject{
		"@context": "https://schema.org",
		"@graph": []ldObject{
			web,
			{
				"@type": "BreadcrumbList",
				"itemListElement": []ldObject{
					seoListItem(1, "item", base+seoIssueHubPath, l.t("Citizen issues")),
					seoListItem(2, "item", url, title),
				},
			},
		},
	}
}

// seoPhotoURL is a stored photo address a public page may load: https, http or
// a path on this site.
func seoPhotoURL(u string) string {
	if strings.HasPrefix(u, "https://") || strings.HasPrefix(u, "http://") ||
		(strings.HasPrefix(u, "/") && !strings.HasPrefix(u, "//")) {
		return u
	}
	return ""
}

type seoIssueBodyData struct {
	Title, Place, Status, Updates string
	Text                          []string
	PhotoURL, PhotoAlt            string
	Hub                           seoLink
}

func seoIssueBody(i *store.SEOIssue, title, text, where, status string, l seoI18n) *seoIssueBodyData {
	updates := l.bt("No updates yet.")
	if i.Updates > 0 {
		updates = l.bt("Updates") + ": " + strconv.Itoa(i.Updates)
	}
	return &seoIssueBodyData{
		Title:    title,
		Place:    where,
		Status:   l.bt("Status") + ": " + l.bt(status),
		Updates:  updates,
		Text:     seoParagraphs(text),
		PhotoURL: seoPhotoURL(i.PhotoURL),
		PhotoAlt: l.bt("Photo of the reported issue"),
		Hub:      seoLink{seoHref(seoIssueHubPath, l), l.bt("Citizen issues")},
	}
}
