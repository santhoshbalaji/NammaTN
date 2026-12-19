package store

import (
	"regexp"
	"strings"
)

// Citizens sometimes paste a petition letter with their mobile number and
// email in it. Public UGC must not republish those, so they are masked on
// read (the stored text is unchanged, for moderators).
var (
	emailInText = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9\-]+(?:\.[A-Za-z0-9\-]+)+`)
	// A run of digits with optional spaces/hyphens and an optional +91 / 0
	// prefix; it is masked only when it reads as an Indian mobile number.
	digitRun = regexp.MustCompile(`\+?[0-9][0-9 \-]{8,16}[0-9]`)
)

const (
	phoneMask = "[phone number hidden]"
	emailMask = "[email hidden]"
)

// MaskContactDetails replaces email addresses and Indian mobile numbers in
// citizen-written text.
func MaskContactDetails(s string) string {
	if s == "" {
		return s
	}
	s = emailInText.ReplaceAllString(s, emailMask)
	return digitRun.ReplaceAllStringFunc(s, func(run string) string {
		var b strings.Builder
		for _, r := range run {
			if r >= '0' && r <= '9' {
				b.WriteRune(r)
			}
		}
		d := b.String()
		switch {
		case len(d) == 12 && strings.HasPrefix(d, "91"):
			d = d[2:]
		case len(d) == 11 && strings.HasPrefix(d, "0"):
			d = d[1:]
		}
		if len(d) == 10 && d[0] >= '6' && d[0] <= '9' {
			return phoneMask
		}
		return run
	})
}
