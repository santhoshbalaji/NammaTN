// Package commitwatch reads official Government of Tamil Nadu listings every
// day and queues the documents whose titles match a manifesto pledge for staff
// review (store.ProgressStore.QueueCandidate). It never publishes anything:
// a person approves each document as evidence with a stage and a summary.
package commitwatch

import (
	"html"
	"regexp"
	"strings"
	"time"
)

// Item is one document in an official listing.
type Item struct {
	Date  time.Time
	Title string
	URL   string
}

var (
	tagRe   = regexp.MustCompile(`<[^>]+>`)
	spaceRe = regexp.MustCompile(`\s+`)
	hrefRe  = regexp.MustCompile(`href=["']([^"']+)["']`)
	prDate  = regexp.MustCompile(`tag-label'>([^<]+)<`)
	prTitle = regexp.MustCompile(`(?s)<p class='list-group-item-text'>(.*?)</p>`)
	tdRe    = regexp.MustCompile(`(?is)<td[^>]*>`)
)

func clean(s string) string {
	s = html.UnescapeString(tagRe.ReplaceAllString(s, " "))
	return strings.TrimSpace(spaceRe.ReplaceAllString(strings.ReplaceAll(s, " ", " "), " "))
}

// ParsePressReleases reads the tn.gov.in press-release list (current page or
// a month archive). Each item has a date ("November 26 ,2026"), an English
// title and links to the release; the PDF is preferred over the image.
func ParsePressReleases(page string) []Item {
	var out []Item
	for _, block := range strings.Split(page, "<li class='list-group-item pr-list-group-item clearfix'>")[1:] {
		d := prDate.FindStringSubmatch(block)
		t := prTitle.FindStringSubmatch(block)
		if d == nil || t == nil {
			continue
		}
		date, err := time.Parse("January 2 ,2006", clean(d[1]))
		if err != nil {
			continue
		}
		url := ""
		for _, m := range hrefRe.FindAllStringSubmatch(block, -1) {
			if strings.HasPrefix(m[1], "https://") && (url == "" || strings.HasSuffix(strings.ToLower(m[1]), ".pdf")) {
				url = m[1]
			}
		}
		title := clean(t[1])
		if url == "" || title == "" {
			continue
		}
		out = append(out, Item{Date: date, Title: title, URL: url})
	}
	return out
}

// ParseGazetteExtraordinary reads the Gazette extraordinary list for a year
// (columns: issue, date, part link, type, subject, department, G.O. no.). The
// title is the subject with the department and order number.
func ParseGazetteExtraordinary(page, base string) []Item {
	var out []Item
	for _, row := range strings.Split(page, "<tr")[1:] {
		cells := tdRe.Split(row, -1)
		if len(cells) < 7 {
			continue
		}
		date, err := time.Parse("02-01-2006", clean(cells[2]))
		if err != nil {
			continue
		}
		link := hrefRe.FindStringSubmatch(cells[3])
		if link == nil {
			continue
		}
		url := link[1]
		if !strings.HasPrefix(url, "https://") {
			url = strings.TrimSuffix(base, "/") + "/" + strings.TrimPrefix(url, "/")
		}
		subject := clean(cells[5])
		if subject == "" {
			continue
		}
		title := subject
		if dept := clean(cells[6]); dept != "" && !strings.Contains(strings.ToLower(subject), strings.ToLower(dept)) {
			title += " (" + dept + ")"
		}
		if len(cells) > 7 {
			if g := clean(cells[7]); g != "" {
				title += " · " + g
			}
		}
		out = append(out, Item{Date: date, Title: title, URL: url})
	}
	return out
}
