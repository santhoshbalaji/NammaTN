package store

import (
	"net"
	"regexp"
	"strings"
)

// automated matches the user agents of crawlers, link previews, test browsers
// and scripts. Many of them run the page's code, so without this they were more
// than half of all "visits".
var automated = regexp.MustCompile(`bot\b|bot/|crawl|spider|slurp|headless|lighthouse|pagespeed|facebookexternalhit|` +
	`meta-|read-aloud|webindexer|preview|phantomjs|puppeteer|playwright|selenium|curl/|wget/|python|go-http|` +
	`axios|okhttp|java/|scrap|scanner|monitor|uptime`)

// Automated reports whether a request comes from a program, not a person. Only
// programs that say so can be recognised.
func Automated(userAgent string) bool {
	ua := strings.ToLower(userAgent)
	return !strings.Contains(ua, "mozilla/") || automated.MatchString(strings.ReplaceAll(ua, "cubot", "")) // Cubot is a phone brand
}

// deviceKind is phone, tablet or computer: all that is kept of a user agent.
func deviceKind(userAgent string) string {
	ua := strings.ToLower(userAgent)
	switch {
	case strings.Contains(ua, "ipad"), strings.Contains(ua, "tablet"),
		strings.Contains(ua, "android") && !strings.Contains(ua, "mobile"):
		return "tablet"
	case strings.Contains(ua, "mobi"), strings.Contains(ua, "iphone"), strings.Contains(ua, "android"):
		return "phone"
	}
	return "computer"
}

// network cuts an IPv6 address to its /64. Phones change the rest of the address
// through the day, which counted one person several times.
func network(ip string) string {
	if a := net.ParseIP(ip); a != nil && a.To4() == nil {
		return a.Mask(net.CIDRMask(64, 128)).String()
	}
	return ip
}
