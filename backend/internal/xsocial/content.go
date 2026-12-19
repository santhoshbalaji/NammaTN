// Package xsocial builds citizen-posted X content and checks posts through X's
// public oEmbed endpoint. NammaTN never authenticates to X or posts on anyone's
// behalf: the citizen sends the post from X's own composer (a web intent), so
// tagging officials is the citizen's own speech rather than API automation.
package xsocial

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

var HandlePattern = regexp.MustCompile(`^[A-Za-z0-9_]{1,15}$`)
var PostID = regexp.MustCompile(`^[0-9]{1,25}$`)
var linkPattern = regexp.MustCompile(`(?i)(https?://|www\.)\S+|(?:[\p{L}0-9-]+[.。．])+[\p{L}]{2,}(?:/\S*)?`)

// MaxWeighted is X's weighted character budget; every link counts as LinkWeight.
const MaxWeighted = 280
const LinkWeight = 23

// MaxMentions caps tags per post: enough for the accountable chain, few enough
// that the post doesn't read as spam.
const MaxMentions = 5

// WeightedLength follows X's Unicode weight ranges, conservatively counting
// multi-codepoint emoji separately.
func WeightedLength(s string) int {
	n := 0
	for _, r := range norm.NFC.String(s) {
		if r <= 0x10ff || (r >= 0x2000 && r <= 0x200d) || (r >= 0x2010 && r <= 0x201f) || (r >= 0x2032 && r <= 0x2037) {
			n++
		} else {
			n += 2
		}
	}
	return n
}

// CleanSummary strips links, @-signs and control/format characters so report
// text can never smuggle extra mentions, URLs or bidi tricks into a draft.
func CleanSummary(s string) string {
	s = linkPattern.ReplaceAllString(s, "")
	s = strings.NewReplacer("@", "", "＠", "", "#", "").Replace(s)
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.In(r, unicode.Cf) || r == 0xfffe || r == 0xffff {
			return ' '
		}
		return r
	}, s)
	return norm.NFC.String(strings.Join(strings.Fields(s), " "))
}

// Stages of the public accountability thread, in escalation order.
const (
	StageInitial            = "initial"
	StageFollowup           = "followup"
	StageEscalationMinister = "escalation_minister"
	StageEscalationCM       = "escalation_cm"
	StageResolution         = "resolution"
	StageSupporter          = "supporter"
)

func ValidStage(s string) bool {
	switch s {
	case StageInitial, StageFollowup, StageEscalationMinister, StageEscalationCM, StageResolution, StageSupporter:
		return true
	}
	return false
}

type DraftInput struct {
	Base      string // canonical HTTPS origin, e.g. https://nammatn.in
	IssueID   int
	Stage     string
	CardStage string // escalation stage the share card shows; versions the link so X re-fetches the card
	Lang      string // "en" | "ta"
	Title     string
	Place     string
	Days      int
	Mentions  []string // handles without '@'
	InReplyTo string   // X post ID to thread under (follow-ups)
}

type Draft struct {
	Stage     string   `json:"stage"`
	Text      string   `json:"text"`
	URL       string   `json:"url"`
	Mentions  []string `json:"mentions"`
	InReplyTo string   `json:"inReplyTo,omitempty"`
	IntentURL string   `json:"intentUrl"`
	Weighted  int      `json:"weighted"`
}

// IssueLink is the short, crawler-friendly link (served with Open Graph tags
// so X renders a card with the report photo) that redirects to the issue page.
func IssueLink(base string, id int) string {
	return fmt.Sprintf("%s/i/%d", strings.TrimRight(base, "/"), id)
}

func templates(stage, lang string) string {
	ta := lang == "ta"
	switch stage {
	case StageFollowup:
		if ta {
			return "{days}-ஆம் நாள்: இன்னும் தீர்க்கப்படவில்லை — {title}{place}. {mentions} #NammaTN"
		}
		return "Day {days}: still unresolved — {title}{place}. {mentions} #NammaTN"
	case StageEscalationMinister, StageEscalationCM:
		if ta {
			return "{days} நாட்களாகியும் தீர்வு இல்லை. {mentions} கவனத்திற்கு: {title}{place}. #NammaTN"
		}
		return "{days} days and still no resolution. Escalating to {mentions}: {title}{place}. #NammaTN"
	case StageResolution:
		if ta {
			return "{days} நாட்களில் தீர்க்கப்பட்டது ✅ {title}{place}. நன்றி {mentions} #NammaTN"
		}
		return "Resolved ✅ after {days} days: {title}{place}. Thank you {mentions} #NammaTN"
	case StageSupporter:
		if ta {
			return "நானும் பாதிக்கப்பட்டுள்ளேன்: {title}{place}. {mentions} #NammaTN"
		}
		return "I'm affected by this too: {title}{place}. {mentions} #NammaTN"
	default:
		if ta {
			return "{title}{place}. குடிமக்கள் புகார், #NammaTN மூலம். நடவடிக்கை எடுக்கவும் {mentions}"
		}
		return "{title}{place}. Citizen report via #NammaTN — please act on this {mentions}"
	}
}

func fill(tpl, title, place, mentions string, days int) string {
	if place != "" {
		place = ", " + place
	}
	s := strings.NewReplacer("{title}", title, "{place}", place, "{mentions}", mentions, "{days}", fmt.Sprint(days)).Replace(tpl)
	return strings.Join(strings.Fields(s), " ")
}

// ComposeDraft renders the pre-filled post for a stage, shortening the issue
// title (never the mentions or link) until it fits X's weighted budget.
func ComposeDraft(in DraftInput) (Draft, error) {
	if !ValidStage(in.Stage) {
		return Draft{}, fmt.Errorf("unknown stage")
	}
	if in.InReplyTo != "" && !PostID.MatchString(in.InReplyTo) {
		return Draft{}, fmt.Errorf("invalid reply target")
	}
	mentions, tagged := tags(in.Mentions)
	title := CleanSummary(in.Title)
	if title == "" {
		title = "Civic issue"
		if in.Lang == "ta" {
			title = "குடிமைப் பிரச்சினை"
		}
	}
	link := IssueLink(in.Base, in.IssueID)
	if in.CardStage != "" && in.CardStage != StageInitial && ValidStage(in.CardStage) {
		// X caches a link's card for days; a per-stage URL shows the current card.
		link += "?s=" + in.CardStage
	}
	d, err := fitDraft(templates(in.Stage, in.Lang), title, CleanSummary(in.Place), tagged, in.Days, link, in.InReplyTo)
	if err != nil {
		return Draft{}, err
	}
	d.Stage, d.Mentions = in.Stage, mentions
	return d, nil
}

// tags keeps the first MaxMentions distinct, well-formed handles and joins them
// as "@a @b".
func tags(handles []string) ([]string, string) {
	seen := map[string]bool{}
	mentions := []string{}
	tagged := []string{}
	for _, h := range handles {
		h = strings.TrimPrefix(strings.TrimSpace(h), "@")
		if !HandlePattern.MatchString(h) || seen[strings.ToLower(h)] {
			continue
		}
		seen[strings.ToLower(h)] = true
		mentions = append(mentions, h)
		tagged = append(tagged, "@"+h)
		if len(mentions) == MaxMentions {
			break
		}
	}
	return mentions, strings.Join(tagged, " ")
}

// fitDraft fills a template, shortening the title and then dropping the place
// (never the mentions or the link) until the post fits X's weighted budget, and
// builds the composer link. Stage and Mentions are left to the caller.
func fitDraft(tpl, title, place, tagged string, days int, link, inReplyTo string) (Draft, error) {
	budget := MaxWeighted - LinkWeight - 1
	text := fill(tpl, title, place, tagged, days)
	runes := []rune(title)
	for WeightedLength(text) > budget {
		if len(runes) > 12 {
			runes = runes[:len(runes)-1]
			text = fill(tpl, strings.TrimSpace(string(runes))+"…", place, tagged, days)
			continue
		}
		if place != "" {
			place = ""
			text = fill(tpl, strings.TrimSpace(string(runes))+"…", place, tagged, days)
			continue
		}
		return Draft{}, fmt.Errorf("post does not fit X's character limit")
	}
	q := url.Values{}
	q.Set("text", text)
	q.Set("url", link)
	if inReplyTo != "" {
		q.Set("in_reply_to", inReplyTo)
	}
	return Draft{
		Text: text, URL: link, InReplyTo: inReplyTo,
		IntentURL: "https://x.com/intent/post?" + q.Encode(),
		Weighted:  WeightedLength(text) + 1 + LinkWeight,
	}, nil
}

// PetitionInput is what a petition's post is written from.
type PetitionInput struct {
	Base       string // canonical HTTPS origin
	ID         int
	Lang       string // "en" | "ta"
	Title      string
	Place      string // "" for a statewide petition
	Signatures int
	Mentions   []string // handles without '@'
}

// PetitionLink is the petition's page; its own head already gives X the card.
func PetitionLink(base string, id int) string {
	return fmt.Sprintf("%s/makkal-arangam/%d", strings.TrimRight(base, "/"), id)
}

// ComposePetitionDraft renders the citizen's own post asking officials to answer
// a petition that reached a NammaTN community goal. It says where the people
// signed, so nobody reads it as a Government petition; it names no date and
// sets no deadline. The draft's stage is "initial": petitions have no
// escalation thread.
func ComposePetitionDraft(in PetitionInput) (Draft, error) {
	mentions, tagged := tags(in.Mentions)
	tpl := "{n} people signed on NammaTN Makkal Arangam: {title}{place}. {mentions} please respond. #NammaTN"
	fallback := "Petition"
	if tagged == "" {
		tpl = "{n} people signed on NammaTN Makkal Arangam: {title}{place}. Please respond. #NammaTN"
	}
	if in.Lang == "ta" {
		tpl = "நம்ம TN மக்கள் அரங்கத்தில் {n} பேர் கையெழுத்திட்டுள்ளனர்: {title}{place}. {mentions} பதிலளிக்கவும். #NammaTN"
		fallback = "மனு"
	}
	// The count goes in first: fill never re-reads what it has substituted.
	tpl = strings.Replace(tpl, "{n}", fmt.Sprint(in.Signatures), 1)
	// The template supplies the full stop.
	title := strings.TrimRight(CleanSummary(in.Title), ". ")
	if title == "" {
		title = fallback
	}
	d, err := fitDraft(tpl, title, strings.TrimRight(CleanSummary(in.Place), ". "), tagged, 0, PetitionLink(in.Base, in.ID), "")
	if err != nil {
		return Draft{}, err
	}
	d.Stage, d.Mentions = StageInitial, mentions
	return d, nil
}
