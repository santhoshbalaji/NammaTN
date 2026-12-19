package xsocial

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// ErrPostNotFound means X's oEmbed endpoint has no public post for the ID
// (deleted, protected account, or never existed).
var ErrPostNotFound = errors.New("this X post is not public or does not exist")

// ErrBadPostURL means the pasted text isn't a link to a single X post.
var ErrBadPostURL = errors.New("paste the link of a single post on x.com (x.com/handle/status/…)")

// ErrUnavailable means X's oEmbed endpoint couldn't be reached or answered oddly.
var ErrUnavailable = errors.New("X could not confirm this post right now; try again shortly")

// ParsePostURL accepts the share links X produces (x.com, twitter.com, mobile
// and /i/web/status forms, with or without tracking query strings) and returns
// the numeric post ID plus the handle in the URL ("" for /i/ links).
func ParsePostURL(raw string) (handle, id string, err error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil {
		return "", "", ErrBadPostURL
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	host = strings.TrimPrefix(host, "mobile.")
	if host != "x.com" && host != "twitter.com" {
		return "", "", ErrBadPostURL
	}
	p := strings.Split(strings.Trim(u.Path, "/"), "/")
	switch {
	case len(p) >= 3 && p[1] == "status" && PostID.MatchString(p[2]):
		if p[0] == "i" {
			return "", p[2], nil
		}
		if !HandlePattern.MatchString(p[0]) {
			return "", "", ErrBadPostURL
		}
		return p[0], p[2], nil
	case len(p) >= 4 && p[0] == "i" && p[1] == "web" && p[2] == "status" && PostID.MatchString(p[3]):
		return "", p[3], nil
	}
	return "", "", ErrBadPostURL
}

// PostInfo is what NammaTN keeps about a public X post: enough to render it
// natively (no third-party script) and to check it references the issue.
type PostInfo struct {
	ID           string
	AuthorHandle string
	AuthorName   string
	Text         string
	Links        []string // hrefs inside the post body (usually t.co)
}

type OEmbed struct {
	HTTP     *http.Client
	Endpoint string // default https://publish.x.com/oembed
	// Shortener is the link-wrapping host whose redirects are resolved (t.co).
	Shortener string
}

func NewOEmbed() *OEmbed {
	return &OEmbed{
		HTTP: &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}},
		Endpoint:  "https://publish.x.com/oembed",
		Shortener: "t.co",
	}
}

var bodyPattern = regexp.MustCompile(`(?s)<p[^>]*>(.*?)</p>`)
var hrefPattern = regexp.MustCompile(`href="([^"]+)"`)
var tagPattern = regexp.MustCompile(`(?s)<[^>]+>`)
var brPattern = regexp.MustCompile(`(?i)<br\s*/?>`)

func (o *OEmbed) Fetch(ctx context.Context, id string) (PostInfo, error) {
	if !PostID.MatchString(id) {
		return PostInfo{}, ErrPostNotFound
	}
	q := url.Values{}
	q.Set("url", "https://x.com/i/status/"+id)
	q.Set("omit_script", "1")
	q.Set("dnt", "true")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, o.Endpoint+"?"+q.Encode(), nil)
	if err != nil {
		return PostInfo{}, err
	}
	req.Header.Set("User-Agent", "NammaTN-link-check/1.0")
	res, err := o.HTTP.Do(req)
	if err != nil {
		return PostInfo{}, ErrUnavailable
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound || res.StatusCode == http.StatusForbidden {
		return PostInfo{}, ErrPostNotFound
	}
	if res.StatusCode != http.StatusOK {
		return PostInfo{}, ErrUnavailable
	}
	var body struct {
		AuthorName string `json:"author_name"`
		AuthorURL  string `json:"author_url"`
		HTML       string `json:"html"`
	}
	if err = json.NewDecoder(io.LimitReader(res.Body, 256<<10)).Decode(&body); err != nil {
		return PostInfo{}, ErrUnavailable
	}
	return parseOEmbed(id, body.AuthorName, body.AuthorURL, body.HTML)
}

func parseOEmbed(id, authorName, authorURL, markup string) (PostInfo, error) {
	au, err := url.Parse(authorURL)
	if err != nil {
		return PostInfo{}, ErrPostNotFound
	}
	handle := strings.Trim(au.Path, "/")
	if !HandlePattern.MatchString(handle) {
		return PostInfo{}, ErrPostNotFound
	}
	info := PostInfo{ID: id, AuthorHandle: handle, AuthorName: truncate(authorName, 120)}
	if m := bodyPattern.FindStringSubmatch(markup); m != nil {
		inner := m[1]
		for _, h := range hrefPattern.FindAllStringSubmatch(inner, -1) {
			info.Links = append(info.Links, html.UnescapeString(h[1]))
		}
		text := brPattern.ReplaceAllString(inner, "\n")
		text = html.UnescapeString(tagPattern.ReplaceAllString(text, ""))
		info.Text = truncate(strings.TrimSpace(text), 1200)
	}
	return info, nil
}

// ReferencesIssue reports whether the post links to this issue on NammaTN.
// Links in posts are t.co-wrapped, so each is resolved with a single HEAD
// (no redirect following) and the Location checked.
func (o *OEmbed) ReferencesIssue(ctx context.Context, p PostInfo, base string, issueID int) bool {
	b, err := url.Parse(base)
	if err != nil {
		return false
	}
	if mentionsIssue(p.Text, b.Hostname(), issueID) {
		return true
	}
	for i, link := range p.Links {
		if i >= 6 {
			break
		}
		if issueURL(link, b.Hostname(), issueID) {
			return true
		}
		u, err := url.Parse(link)
		if err != nil || u.Hostname() != o.Shortener {
			continue
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodHead, link, nil)
		if err != nil {
			continue
		}
		req.Header.Set("User-Agent", "NammaTN-link-check/1.0")
		res, err := o.HTTP.Do(req)
		if err != nil {
			continue
		}
		res.Body.Close()
		if issueURL(res.Header.Get("Location"), b.Hostname(), issueID) {
			return true
		}
	}
	return false
}

func issueURL(raw, host string, id int) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	h := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	if h != strings.ToLower(host) && !strings.HasSuffix(h, "."+strings.ToLower(host)) {
		return false
	}
	p := strings.TrimRight(u.Path, "/")
	return p == fmt.Sprintf("/i/%d", id) || p == fmt.Sprintf("/issues/%d", id)
}

func mentionsIssue(text, host string, id int) bool {
	t := strings.ToLower(text)
	h := strings.ToLower(host)
	for _, p := range []string{fmt.Sprintf("%s/i/%d", h, id), fmt.Sprintf("%s/issues/%d", h, id)} {
		if i := strings.Index(t, p); i >= 0 {
			rest := t[i+len(p):]
			if rest == "" || !strings.ContainsAny(rest[:1], "0123456789") {
				return true
			}
		}
	}
	return false
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n])
	}
	return s
}
