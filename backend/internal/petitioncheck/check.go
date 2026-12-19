// Package petitioncheck holds the quality rules for a new petition. Problems
// stop it from being saved; warnings only suggest a better place for it. The
// package is pure: checks that need the database (duplicate and similar
// petitions) live in the store.
package petitioncheck

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Hard problem codes. They are part of the API: never rename a shipped one.
const (
	TitleShort       = "title_short"
	TitleLong        = "title_long"
	BodyShort        = "body_short"
	BodyLong         = "body_long"
	BodyRepeatsTitle = "body_repeats_title"
	PlaceRequired    = "place_required"
	ContactDetails   = "contact_details"
	AllCaps          = "all_caps"
	RepeatedChars    = "repeated_chars"
	RepeatedWords    = "repeated_words"
	MostlySymbols    = "mostly_symbols"
	TooManyLinks     = "too_many_links"
	Duplicate        = "duplicate"
)

// Soft warning codes. "similar" is added by the caller that searched.
const (
	Similar               = "similar"
	LooksPersonal         = "looks_personal"
	LooksLikePlaceProblem = "looks_like_place_problem"
	// ThinDetails: the details pass only because the title and the place are
	// clear; a reason would help people decide to sign.
	ThinDetails = "thin_details"
	// PersonalDetails: a home address, a family member or someone's age. The
	// petition is public.
	PersonalDetails = "personal_details"
)

// The details needed to publish: the full minimum, and the shorter one allowed
// when the title says clearly what should change and the place is specific
// (statewide, or a district with an area).
const (
	MinBodyWords        = 12
	MinBodyLetters      = 60
	MinShortBodyWords   = 5
	MinShortBodyLetters = 25
	clearTitleWords     = 5
	clearTitleLetters   = 25
)

// MaxTitleRunes and MaxBodyRunes are the length limits.
const (
	MaxTitleRunes = 160
	MaxBodyRunes  = 5000
)

// Input is a draft petition. A DistrictID of 0 means no district.
type Input struct {
	Title, Body, Area string
	Statewide         bool
	DistrictID        int
	// HasContact reports a phone number or email address in a text.
	HasContact func(string) bool
}

// Problem is one reason a draft cannot be published.
type Problem struct {
	Code  string `json:"code"`
	Field string `json:"field"` // title | body | area | place
	// PetitionID is the existing petition, for a duplicate.
	PetitionID int `json:"petitionId,omitempty"`
}

var (
	urlInText = regexp.MustCompile(`(?i)\b(?:https?://|www\.)\S+`)
	// Twelve digits shaped like an Aadhaar number.
	aadhaarShape = regexp.MustCompile(`\b[2-9]\d{3}[ -]?\d{4}[ -]?\d{4}\b`)
)

// Check returns every hard problem, in a fixed order.
func Check(in Input) []Problem {
	out := []Problem{}
	add := func(code, field string) { out = append(out, Problem{Code: code, Field: field}) }

	// Links are removed before the text is judged, so they neither pad a short
	// petition nor count as junk.
	title := strings.TrimSpace(urlInText.ReplaceAllString(in.Title, " "))
	body := strings.TrimSpace(urlInText.ReplaceAllString(in.Body, " "))
	both := []struct{ field, text string }{{"title", title}, {"body", body}}

	if len(strings.Fields(title)) < 3 || letters(title) < 12 {
		add(TitleShort, "title")
	}
	if utf8.RuneCountInString(strings.TrimSpace(in.Title)) > MaxTitleRunes {
		add(TitleLong, "title")
	}
	minWords, minLetters := MinBodyWords, MinBodyLetters
	if clearAsk(title, in) {
		minWords, minLetters = MinShortBodyWords, MinShortBodyLetters
	}
	if len(strings.Fields(body)) < minWords || letters(body) < minLetters {
		add(BodyShort, "body")
	}
	if utf8.RuneCountInString(strings.TrimSpace(in.Body)) > MaxBodyRunes {
		add(BodyLong, "body")
	}
	if n := Normalize(in.Body); n != "" && n == Normalize(in.Title) {
		add(BodyRepeatsTitle, "body")
	}
	if in.Statewide == (in.DistrictID > 0) {
		add(PlaceRequired, "place")
	}
	for _, f := range []struct{ field, raw, text string }{
		{"title", in.Title, title}, {"body", in.Body, body}, {"area", in.Area, urlInText.ReplaceAllString(in.Area, " ")},
	} {
		// Contacts are looked for in the whole text (a link can carry a phone
		// number); a long id inside a link is not an Aadhaar number.
		if (in.HasContact != nil && in.HasContact(f.raw)) || aadhaarShape.MatchString(f.text) {
			add(ContactDetails, f.field)
		}
	}
	if shouting(title) {
		add(AllCaps, "title")
	}
	for _, f := range both {
		if longRun(f.text) {
			add(RepeatedChars, f.field)
		}
	}
	if w := tokens(body); len(w) >= 12 {
		distinct := map[string]bool{}
		for _, t := range w {
			distinct[t] = true
		}
		if len(distinct)*10 < len(w)*4 {
			add(RepeatedWords, "body")
		}
	}
	for _, f := range both {
		if symbolHeavy(f.text) {
			add(MostlySymbols, f.field)
		}
	}
	if len(urlInText.FindAllString(in.Body, -1)) > 2 {
		add(TooManyLinks, "body")
	}
	return out
}

// clearAsk: a title that says what should change, at a specific place. Such a
// petition needs less in its details.
func clearAsk(title string, in Input) bool {
	specific := in.Statewide || in.DistrictID > 0 && strings.TrimSpace(in.Area) != ""
	return specific && len(strings.Fields(title)) >= clearTitleWords && letters(title) >= clearTitleLetters
}

// thin: the details pass only on the shorter minimum that a clear ask allows.
func thin(in Input) bool {
	title := strings.TrimSpace(urlInText.ReplaceAllString(in.Title, " "))
	body := strings.TrimSpace(urlInText.ReplaceAllString(in.Body, " "))
	words, n := len(strings.Fields(body)), letters(body)
	return clearAsk(title, in) && (words < MinBodyWords || n < MinBodyLetters) &&
		words >= MinShortBodyWords && n >= MinShortBodyLetters
}

var (
	// A labelled home address, a relation ("S/o", "த/பெ"), or a person's age.
	homeAddress = regexp.MustCompile(`(?i)\b(?:door|house|h|d|flat)\s*\.?\s*no\b|கதவு\s*எண்|வீட்டு\s*எண்|அனுப்புநர்`)
	relation    = regexp.MustCompile(`(?i)(?:^|[^\p{L}])[sdwc]\s*/\s*o(?:[^\p{L}]|$)|(?:த|க|ம)\s*/\s*(?:பெ|க)`)
	personAge   = regexp.MustCompile(`(?i)\b(?:age|aged)\s*:?\s*\d{1,2}\b|\b\d{1,2}\s*(?:years?|yrs?)\s*old\b|வயது\s*:?\s*\d{1,2}|\d{1,2}\s*வயது`)
)

// Warnings suggests where a draft might be better taken, or what to add or
// remove. It never blocks.
func Warnings(in Input) []string {
	text := " " + strings.Join(tokens(urlInText.ReplaceAllString(in.Title+"\n"+in.Body, " ")), " ") + " "
	has := func(words []string) bool {
		for _, w := range words {
			for _, f := range forms(w) {
				if strings.Contains(text, f) {
					return true
				}
			}
		}
		return false
	}
	out := []string{}
	// One person's application: a benefit or an application, said by someone
	// speaking for themselves, or kept waiting when no group is speaking.
	asks := has(benefitWords) || has(applicationWords)
	if asks && (has(firstPersonWords) || has(waitingWords) && !has(collectiveWords)) {
		out = append(out, LooksPersonal)
	}
	if has(faultWords) && has(localityWords) {
		out = append(out, LooksLikePlaceProblem)
	}
	if thin(in) {
		out = append(out, ThinDetails)
	}
	all := in.Title + "\n" + in.Body + "\n" + in.Area
	if homeAddress.MatchString(all) || relation.MatchString(all) || personAge.MatchString(all) {
		out = append(out, PersonalDetails)
	}
	return out
}

// minStem is the fewest letters a word needs before an ending is added to it or
// taken from it. Shorter ones ("my", "தெரு") are matched as written.
const (
	minLatinStem = 4
	minTamilStem = 3
)

// forms returns what to look for in a text, which is its words joined by single
// spaces with one at each end. A Latin word matches whole, or with a plural "s"
// or "es". A Tamil one matches anywhere, because suffixes attach to it, and
// also in the shapes where the suffix changes its last sound:
//
//	கிராமம் → கிராமத்த(ில்), கிராமங்க(ள்), கிராமமா(க), கிராமமு(ம்)
//	பழுது → பழுதா(கி), பழுதட(ைந்த), பழுதை, பழுதி(ல்)
//	சான்றிதழ் → சான்றிதழ(ை), சான்றிதழ(ில்)
//
// The short endings are never matched bare: "பள்ள" alone would also be in
// "பள்ளி" (school).
func forms(word string) []string {
	if strings.IndexFunc(word, func(r rune) bool { return unicode.Is(unicode.Tamil, r) }) < 0 {
		out := []string{" " + word + " "}
		if letters(word) >= minLatinStem {
			out = append(out, " "+word+"s ", " "+word+"es ")
		}
		return out
	}
	out := []string{word}
	add := func(stem string, endings ...string) {
		if letters(stem) < minTamilStem {
			return
		}
		for _, e := range endings {
			out = append(out, stem+e)
		}
	}
	if stem, ok := strings.CutSuffix(word, "ம்"); ok {
		add(stem, "த்த", "ங்க", "மா", "மு")
	} else if stem, ok := strings.CutSuffix(word, "ு"); ok {
		add(stem, "ா", "ட", "ை", "ி")
	} else if stem, ok := strings.CutSuffix(word, "்"); ok {
		add(stem, "") // a vowel suffix replaces the final dot
	}
	return out
}

// Message is the English sentence for a problem. Older web clients print it, so
// it has to make sense on its own.
func Message(p Problem) string {
	part := map[string]string{"title": "title", "body": "details", "area": "area"}[p.Field]
	switch p.Code {
	case TitleShort:
		return "The title is too short. Say what should change in at least 3 words."
	case TitleLong:
		return "The title is too long. Keep it within 160 characters."
	case BodyShort:
		return "The details are too short. Say what should change and why, in at least 12 words (5 if the title is clear and the place is specific)."
	case BodyLong:
		return "The details are too long. Keep them within 5,000 characters."
	case BodyRepeatsTitle:
		return "The details only repeat the title. Say what should change and why."
	case PlaceRequired:
		return "Choose a district, or mark the petition as statewide."
	case ContactDetails:
		return "Remove phone numbers, email addresses and ID numbers from the " + part + ". Petitions are public."
	case AllCaps:
		return "Please do not write the title in capital letters."
	case RepeatedChars:
		return "A letter is repeated many times in the " + part + "."
	case RepeatedWords:
		return "The details repeat the same words over and over."
	case MostlySymbols:
		return "The " + part + " must be written in words, not mostly symbols."
	case TooManyLinks:
		return "Use at most 2 links in the details."
	case Duplicate:
		return "A petition with this title already exists for this place. Sign that one instead."
	default:
		return "This petition cannot be published as written."
	}
}

// Normalize is the form two titles are compared in: lower case, with only
// letters, their vowel signs, and digits.
func Normalize(s string) string {
	return strings.Map(func(r rune) rune {
		if !wordRune(r) {
			return -1
		}
		return unicode.ToLower(r)
	}, s)
}

// wordRune: a letter, a digit or a mark. Tamil vowel signs are marks; the
// invisible selectors that follow emoji are not text.
func wordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) ||
		unicode.IsMark(r) && !unicode.Is(unicode.Variation_Selector, r)
}

// tokens splits a text into lower-case words.
func tokens(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !wordRune(r) })
}

func letters(s string) int {
	n := 0
	for _, r := range s {
		if unicode.IsLetter(r) {
			n++
		}
	}
	return n
}

// shouting: at least 12 Latin letters, 70% or more of them capitals.
func shouting(s string) bool {
	total, upper := 0, 0
	for _, r := range s {
		if unicode.IsLetter(r) && unicode.Is(unicode.Latin, r) {
			total++
			if unicode.IsUpper(r) {
				upper++
			}
		}
	}
	return total >= 12 && upper*10 >= total*7
}

// longRun: one letter five or more times in a row.
func longRun(s string) bool {
	var prev rune
	n := 0
	for _, r := range s {
		r = unicode.ToLower(r)
		if r == prev {
			n++
		} else {
			prev, n = r, 1
		}
		if n >= 5 && unicode.IsLetter(r) {
			return true
		}
	}
	return false
}

// symbolHeavy: words make up under 70% of what is not a space.
func symbolHeavy(s string) bool {
	total, words := 0, 0
	for _, r := range s {
		if unicode.IsSpace(r) {
			continue
		}
		total++
		if wordRune(r) {
			words++
		}
	}
	return words*10 < total*7
}
