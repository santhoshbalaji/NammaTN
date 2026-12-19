package handler

// Search metadata for NammaTN Makkal Arangam: the petition page and the petition list.
// The wording and the structured data mirror petitionMeta and petitionJsonLd in
// src/app/core/meta/page-meta.ts.

import (
	"context"
	"strconv"
	"unicode"

	"nammatn/backend/internal/store"
)

const seoPetitionHubPath = "/makkal-arangam"

// seoPetitionID parses a petition id as the page does: digits only, within the
// column's range. 0 is not found.
func seoPetitionID(s string) int {
	n, err := strconv.ParseUint(s, 10, 31)
	if err != nil {
		return 0
	}
	return int(n)
}

func seoPetitionPath(id int) string { return seoPetitionHubPath + "/" + strconv.Itoa(id) }

func seoPetitionPage(base string, p *store.SEOPetition, l seoI18n) seoPage {
	place := l.t("Tamil Nadu")
	if !p.Statewide {
		place = l.pick(p.DistrictName, p.DistrictNameLocal)
	}
	params := map[string]string{"title": p.Title, "place": place}
	title := l.tf("{title} — petition", params)
	if place != "" {
		title = l.tf("{title} — petition, {place}", params)
	}
	desc := p.Body
	if desc == "" {
		desc = p.Title
	}
	page := seoPage{
		Title: seoClip(title, 62), Description: seoClip(desc, 158),
		Path: seoPetitionPath(p.ID), Type: "article", NoIndex: !p.Indexable,
	}
	if !page.NoIndex {
		page.JSONLD = seoPetitionJSONLD(base, p, l)
		page.Body = seoPetitionBody(p, l)
	}
	return page
}

// seoTextLang is the language of a text by its script: citizens write in either,
// whatever the language of the page around it.
func seoTextLang(s string) string {
	tamil, latin := 0, 0
	for _, r := range s {
		switch {
		case !unicode.IsLetter(r):
		case unicode.Is(unicode.Tamil, r):
			tamil++
		case unicode.Is(unicode.Latin, r):
			latin++
		}
	}
	if tamil > latin {
		return "ta"
	}
	return "en"
}

type ldObject = map[string]any

func seoListItem(position int, key, url, name string) ldObject {
	return ldObject{"@type": "ListItem", "position": position, "name": name, key: url}
}

// seoPetitionJSONLD: schema.org has no petition type, so it is a forum post
// whose signatures are endorsements.
func seoPetitionJSONLD(base string, p *store.SEOPetition, l seoI18n) any {
	url := base + seoPetitionPath(p.ID)
	return ldObject{
		"@context": "https://schema.org",
		"@graph": []ldObject{
			{
				"@type":         "DiscussionForumPosting",
				"headline":      p.Title,
				"text":          p.Body,
				"url":           url,
				"datePublished": p.CreatedAt,
				"dateModified":  p.UpdatedAt,
				"inLanguage":    seoTextLang(p.Title + " " + p.Body),
				"author":        ldObject{"@type": "Person", "name": p.AuthorFirstName},
				"interactionStatistic": ldObject{
					"@type":                "InteractionCounter",
					"interactionType":      "https://schema.org/EndorseAction",
					"userInteractionCount": p.SignatureCount,
				},
			},
			{
				"@type": "BreadcrumbList",
				"itemListElement": []ldObject{
					seoListItem(1, "item", base+seoPetitionHubPath, l.t("NammaTN Makkal Arangam")),
					seoListItem(2, "item", url, p.Title),
				},
			},
		},
	}
}

// addPetitionHub adds the list's structured data and body. The page keeps its
// title and description if the petitions cannot be read.
func (h *SEOHeadHandler) addPetitionHub(ctx context.Context, page *seoPage, l seoI18n) {
	top, err := h.src.TopPetitions(ctx)
	if err != nil {
		page.retry = true
		return
	}
	items := []ldObject{}
	for i, p := range top[:min(len(top), 12)] {
		items = append(items, seoListItem(i+1, "url", h.base+seoPetitionPath(p.ID), p.Title))
	}
	page.JSONLD = ldObject{
		"@context": "https://schema.org",
		"@graph": []ldObject{
			{
				"@type": "BreadcrumbList",
				"itemListElement": []ldObject{
					seoListItem(1, "item", h.base+"/welcome", seoSiteName),
					seoListItem(2, "item", h.base+seoPetitionHubPath, l.t("NammaTN Makkal Arangam")),
				},
			},
			{"@type": "ItemList", "itemListElement": items},
		},
	}
	page.Body = seoPetitionHubBody(page.Description, top, l)
}
