package petitioncheck_test

import (
	"slices"
	"strings"
	"testing"

	"nammatn/backend/internal/petitioncheck"
	"nammatn/backend/internal/store"
)

// All text here is invented. No citizen's words are copied.

func hasContact(s string) bool { return store.MaskContactDetails(s) != s }

func draft(title, body string) petitioncheck.Input {
	return petitioncheck.Input{Title: title, Body: body, Statewide: true, HasContact: hasContact}
}

func codes(problems []petitioncheck.Problem) []string {
	out := []string{}
	for _, p := range problems {
		out = append(out, p.Code+":"+p.Field)
	}
	return out
}

// words returns n different Latin (or Tamil) words.
func words(n int, tamil bool) string {
	consonants, vowels := []string{"b", "d", "k", "l", "m", "n", "p", "r", "s", "t"}, []string{"a", "e", "i", "o", "u"}
	if tamil {
		consonants = []string{"க", "ச", "ட", "த", "ப", "ம", "ய", "ர", "ல", "வ"}
		vowels = []string{"ா", "ி", "ீ", "ு", "ூ"}
	}
	out := make([]string, n)
	for i := range out {
		for _, d := range []int{i / 50, i % 50, (i + 7) % 50} {
			out[i] += consonants[d%10] + vowels[d/10%5]
		}
	}
	return strings.Join(out, " ")
}

const (
	goodTitle   = "A public library for every taluk"
	goodBody    = "Students in our taluk travel very far to read. Please open a public library with evening hours."
	goodTitleTA = "ஒவ்வொரு வட்டத்திலும் பொது நூலகம் வேண்டும்"
	goodBodyTA  = "எங்கள் வட்டத்தில் மாணவர்கள் படிப்பதற்காக மிகவும் தூரம் பயணம் செய்கிறார்கள். மாலை நேரங்களிலும் திறந்திருக்கும் பொது நூலகம் ஒன்றை அமைத்துத் தர வேண்டுகிறோம்."
	landline    = "044-25671234"
	mobile      = "9000000000"
)

// The shapes of the posts that were live when petitions started, by their id:
// how long, which script, and what they were about. It pins which rules each
// shape meets.
func TestLivePostShapes(t *testing.T) {
	longTitle := "Every government school in the delta districts should get a working science laboratory, a library with a librarian, clean drinking water and toilets for girls before the next academic year starts for all"
	longTamilTitle := strings.TrimSpace(strings.Repeat("எங்கள் தெரு சாலையில் பெரிய பள்ளம் உள்ளது ", 5))
	for _, c := range []struct {
		posts       string
		title, body string
		problems    []string
		warnings    []string
	}{
		{"#1: a few Tamil words", "நீர் வசதி தேவை", "water please now",
			[]string{"title_short:title", "body_short:body"}, nil},
		{"#7 #8: two-word Tamil title", "குடிநீர் பிரச்சினை", "எங்கள் ஊரில் தண்ணீர் வரவில்லை",
			[]string{"title_short:title", "body_short:body"}, nil},
		{"#25: one-word title", "Help!", "Kindly look into the matter which was raised earlier and do what is needed soon",
			[]string{"title_short:title"}, nil},
		{"#27: two-word title", "Pension request", "Kindly release the amount which was stopped last year for the old person",
			[]string{"title_short:title"}, nil},
		{"#28: two-word title, long letter with a number", "Land issue", words(202, false) + " call " + mobile,
			[]string{"title_short:title", "contact_details:body"}, nil},
		{"#29: two words and two words", "Road work", "do needful",
			[]string{"title_short:title", "body_short:body"}, nil},
		{"#26: a personal certificate", "Delay in issuing the community certificate that I applied for",
			"I applied for my community certificate four months ago at the taluk office and there is still no answer. Please help me get it issued soon.",
			nil, []string{"looks_personal"}},
		{"#17: a place problem that passes", "எங்கள் பகுதியில் குப்பை அள்ளப்படவில்லை",
			"எங்கள் தெருவில் பல நாட்களாக குப்பை குவிந்து கிடக்கிறது. " + words(40, true),
			nil, []string{"looks_like_place_problem"}},
		{"#11: a place problem with a number", "Street light broken near the bus stop",
			"The street light on our street is broken for weeks. " + words(20, false) + " " + mobile,
			[]string{"contact_details:body"}, []string{"looks_like_place_problem"}},
		{"#10: a long Tamil title and a number", longTamilTitle, words(66, true) + " " + mobile,
			[]string{"title_long:title", "contact_details:body"}, []string{"looks_like_place_problem"}},
		{"#2: long Tamil letter with a number", "Request for a new government arts college in our district", words(220, true) + " " + mobile,
			[]string{"contact_details:body"}, nil},
		{"#3 #6 #22 #23 #30: a title only", "Extend the bus route up to the new housing area", "",
			[]string{"body_short:body"}, nil},
		{"#21 #31: seven or eight words of details, a clear statewide title", "Regular buses for the college students here", "Please add more buses in the morning",
			nil, []string{"thin_details"}},
		{"#24: a very long title", longTitle, words(37, false),
			[]string{"title_long:title"}, nil},
		{"#32: twelve words of details", "Night shelters near every government hospital in the state",
			"Families waiting outside government hospitals need safe shelters with water and toilets.",
			nil, nil},
		{"#12 #14 #18 #19: three-word title", "Modern crematorium needed", words(29, false), nil, nil},
		{"#4 #5 #13 #15 #16 #20 #33: ordinary English", goodTitle, goodBody, nil, nil},
		{"#9 #34: ordinary Tamil", goodTitleTA, goodBodyTA, nil, nil},
	} {
		in := draft(c.title, c.body)
		if got := codes(petitioncheck.Check(in)); !slices.Equal(got, append([]string{}, c.problems...)) {
			t.Errorf("%s: problems %v, want %v", c.posts, got, c.problems)
		}
		want := append([]string{}, c.warnings...)
		if got := petitioncheck.Warnings(in); !slices.Equal(got, want) {
			t.Errorf("%s: warnings %v, want %v", c.posts, got, want)
		}
	}
}

// Each rule, in English and Tamil, with its boundary.
func TestRules(t *testing.T) {
	tamilLetters := func(n int) string { return strings.Repeat("கம", n/2) + strings.Repeat("ல", n%2) }
	// three words with exactly n letters
	title := func(n int, tamil bool) string {
		if tamil {
			return tamilLetters(n-4) + " கம கம"
		}
		return strings.Repeat("ab", n)[:n-4] + " cd ef"
	}
	// n words with exactly total letters
	body := func(n, total int, tamil bool) string {
		w := strings.Fields(words(n, tamil))
		for i := range w {
			size := total / n
			if i < total%n {
				size++
			}
			// A different word each time, size letters long.
			if tamil {
				w[i] = strings.Repeat("க", 1) + tamilLetters(size-2) + string(rune('அ'+i%6))
			} else {
				w[i] = string(rune('a'+i%26)) + strings.Repeat("xy", size)[:size-1]
			}
		}
		return strings.Join(w, " ")
	}
	exactly := func(s string, n int) string { return string([]rune(strings.Repeat(s+" ", n))[:n-1]) + "z" }

	type c struct {
		name        string
		title, body string
		code        string // wanted or, with absent, not wanted
		absent      bool
	}
	cases := []c{}
	for _, tamil := range []bool{false, true} {
		lang, gt, gb := "en", goodTitle, goodBody
		if tamil {
			lang, gt, gb = "ta", goodTitleTA, goodBodyTA
		}
		add := func(name, t, b, code string, absent bool) {
			cases = append(cases, c{lang + " " + name, t, b, code, absent})
		}
		add("two words", strings.Join(strings.Fields(gt)[:2], " "), gb, "title_short:title", false)
		add("11 title letters", title(11, tamil), gb, "title_short:title", false)
		add("12 title letters", title(12, tamil), gb, "title_short:title", true)
		add("160 runes", exactly(gt, 160), gb, "title_long:title", true)
		add("161 runes", exactly(gt, 161), gb, "title_long:title", false)
		add("11 words", gt, body(11, 70, tamil), "body_short:body", false)
		add("12 words", gt, body(12, 70, tamil), "body_short:body", true)
		add("59 letters", gt, body(12, 59, tamil), "body_short:body", false)
		add("60 letters", gt, body(12, 60, tamil), "body_short:body", true)
		add("5000 runes", gt, exactly(gb, 5000), "body_long:body", true)
		add("5001 runes", gt, exactly(gb, 5001), "body_long:body", false)
		add("body is the title", gt, strings.ToUpper(gt)+" !!", "body_repeats_title:body", false)
		add("body says more", gt, gt+" "+gb, "body_repeats_title:body", true)
		add("mobile in body", gt, gb+" "+mobile, "contact_details:body", false)
		add("email in title", gt+" a@example.com", gb, "contact_details:title", false)
		add("aadhaar shape", gt, gb+" 2345 6789 0123", "contact_details:body", false)
		add("five in a row", gt+map[bool]string{false: " nooooo", true: " அஅஅஅஅ"}[tamil], gb, "repeated_chars:title", false)
		add("four in a row", gt, gb+map[bool]string{false: " nooo", true: " அஅஅஅ"}[tamil], "repeated_chars:body", true)
		five := strings.Join(strings.Fields(gb)[:5], " ")
		add("repeated words", gt, strings.Repeat(five+" ", 3), "repeated_words:body", false)
		add("symbols", gt, gb+" "+strings.Repeat("!?*# ", 40), "mostly_symbols:body", false)
		add("emoji title", strings.Repeat("🔥", 20), gb, "mostly_symbols:title", false)
		add("three links", gt, gb+" http://a.example www.b.example https://c.example", "too_many_links:body", false)
		add("two links", gt, gb+" http://a.example https://c.example", "too_many_links:body", true)
		add("links do not pad", gt, strings.Repeat("https://example.com/a-very-long-path-of-many-letters ", 2)+five, "body_short:body", false)
	}
	cases = append(cases,
		c{"en capitals", "STOP THE SAND MINING NOW", goodBody, "all_caps:title", false},
		c{"en an acronym", "NEET coaching in TNPSC centres", goodBody, "all_caps:title", true},
		c{"en few capitals", "SAVE OUR LAKE", goodBody, "all_caps:title", true},
		c{"ta no capitals", goodTitleTA, goodBodyTA, "all_caps:title", true},
	)
	for _, k := range cases {
		// A district with no area: the full minimum for the details applies.
		in := draft(k.title, k.body)
		in.Statewide, in.DistrictID = false, 3
		got := codes(petitioncheck.Check(in))
		if slices.Contains(got, k.code) == k.absent {
			t.Errorf("%s: %v, want %s present=%v", k.name, got, k.code, !k.absent)
		}
	}
}

func TestPlaceAndArea(t *testing.T) {
	for _, c := range []struct {
		statewide bool
		district  int
		bad       bool
	}{{true, 0, false}, {false, 3, false}, {false, 0, true}, {true, 3, true}} {
		in := draft(goodTitle, goodBody)
		in.Statewide, in.DistrictID = c.statewide, c.district
		if got := codes(petitioncheck.Check(in)); slices.Contains(got, "place_required:place") != c.bad {
			t.Errorf("statewide=%v district=%d: %v", c.statewide, c.district, got)
		}
	}
	in := draft(goodTitle, goodBody)
	in.Area = "Near " + mobile
	if got := codes(petitioncheck.Check(in)); !slices.Equal(got, []string{"contact_details:area"}) {
		t.Errorf("area: %v", got)
	}
}

func TestOrdinaryDraftsPass(t *testing.T) {
	for name, in := range map[string]petitioncheck.Input{
		"tamil":      draft(goodTitleTA, goodBodyTA),
		"neet":       draft("NEET coaching centre needed", goodBody),
		"one emoji":  draft("Save the village lake 🌊", goodBody),
		"a heart":    draft("Save the village lake ❤️", goodBody),
		"pincode":    draft(goodTitle, goodBody+" Our pincode is 600001."),
		"landline":   draft(goodTitle, goodBody+" The office number is "+landline+"."),
		"rupees":     draft(goodTitle, goodBody+" It was budgeted at ₹2,50,00,000."),
		"door":       draft(goodTitle, goodBody+" The site is at 139/73A, Main Road."),
		"years":      draft(goodTitle, goodBody+" This has been asked since 2019, 2021 and 2024."),
		"long id":    draft(goodTitle, goodBody+" https://news.example/story/234567890123"),
		"punctuated": draft(goodTitle, goodBody+"\n- reading room\n- evening hours"),
	} {
		if got := petitioncheck.Check(in); len(got) != 0 {
			t.Errorf("%s: %v", name, got)
		}
	}
}

func TestWarnings(t *testing.T) {
	for _, c := range []struct {
		text string
		want []string
	}{
		{"My patta transfer is pending", []string{"looks_personal"}},
		{"I applied for a ration card", []string{"looks_personal"}},
		{"Give me the pension, please", []string{"looks_personal"}},
		{"எனக்கு ஓய்வூதியம் வரவில்லை", []string{"looks_personal"}},
		{"என் மகன் சான்றிதழ் கேட்டு காத்திருக்கிறார்", []string{"looks_personal"}},
		{"A scheme for every farmer", []string{}},                // nobody speaking for themselves
		{"Mysore schemes and the mention of pattas", []string{}}, // whole words only
		{"Garbage is piling up on our street", []string{"looks_like_place_problem"}},
		{"The water pipe in ward 12 is not working", []string{"looks_like_place_problem"}},
		{"எங்கள் தெருவில் குப்பை", []string{"looks_like_place_problem"}},
		{"Ban garbage burning", []string{}}, // no locality
		{"Potholes on streets", []string{"looks_like_place_problem"}},
		{"Garbages and leaks in our villages", []string{"looks_like_place_problem"}},
		{"My ration cards were lost", []string{"looks_personal"}},
		{"Give me both certificates", []string{"looks_personal"}},
		// Only a plural ending: a longer word is a different word.
		{"A leaky argument about wardrobes", []string{}},
		{"Mes and mys are not first person for a pension", []string{}},
		// Tamil: the suffix changes the end of the word.
		{"எங்கள் கிராமத்தில் குப்பை", []string{"looks_like_place_problem"}},
		{"கிராமங்களில் சாலைகள் பள்ளங்களாக உள்ளன", []string{"looks_like_place_problem"}},
		{"தெருவில் பள்ளத்தால் விபத்து", []string{"looks_like_place_problem"}},
		{"தெருவிளக்கு பழுதடைந்துள்ளது", []string{"looks_like_place_problem"}},
		{"தெருவில் விளக்கு பழுதாகி உள்ளது", []string{"looks_like_place_problem"}},
		{"எனக்கு சான்றிதழை வழங்கவில்லை", []string{"looks_personal"}},
		{"எனக்கு ஓய்வூதியத்தை வழங்குங்கள்", []string{"looks_personal"}},
		{"என் மகனுக்கு திட்டத்தில் உதவி வேண்டும்", []string{"looks_personal"}},
		// Near misses: a school is not a pit, a ripe fruit is not a fault.
		{"எங்கள் தெருவில் பள்ளி வேண்டும்", []string{}},
		{"எங்கள் தெருவில் பழுத்த பழம் விற்கிறார்கள்", []string{}},
		{"My street is broken and my certificate is lost", []string{"looks_personal", "looks_like_place_problem"}},
	} {
		if got := petitioncheck.Warnings(draft(c.text, "")); !slices.Equal(got, c.want) {
			t.Errorf("%q: %v, want %v", c.text, got, c.want)
		}
	}
}

func TestNormalize(t *testing.T) {
	if petitioncheck.Normalize("Save  the Lake! ❤️") != petitioncheck.Normalize("save the lake") {
		t.Error("case, spacing, punctuation and emoji must not matter")
	}
	// Vowel signs are marks, and they change the word.
	if petitioncheck.Normalize("கல்") == petitioncheck.Normalize("கால்") {
		t.Error("Tamil vowel signs must matter")
	}
}

func TestEveryCodeHasASentence(t *testing.T) {
	fallback := petitioncheck.Message(petitioncheck.Problem{Code: "unknown"})
	for _, code := range []string{
		petitioncheck.TitleShort, petitioncheck.TitleLong, petitioncheck.BodyShort, petitioncheck.BodyLong,
		petitioncheck.BodyRepeatsTitle, petitioncheck.PlaceRequired, petitioncheck.ContactDetails,
		petitioncheck.AllCaps, petitioncheck.RepeatedChars, petitioncheck.RepeatedWords,
		petitioncheck.MostlySymbols, petitioncheck.TooManyLinks, petitioncheck.Duplicate,
	} {
		if got := petitioncheck.Message(petitioncheck.Problem{Code: code, Field: "body"}); got == fallback {
			t.Errorf("%s has no sentence", code)
		}
	}
}

// A clear title at a specific place needs only a short reason; anything else
// needs the full one.
func TestShortDetails(t *testing.T) {
	clear := "Open a government hospital in Perumbakkam village"
	short := "Patients now travel forty kilometres daily." // 6 words, 38 letters
	for _, c := range []struct {
		name            string
		title, body     string
		statewide       bool
		district        int
		area            string
		problem, warned bool
	}{
		{"statewide, clear title", clear, short, true, 0, "", false, true},
		{"district and area, clear title", clear, short, false, 3, "Perumbakkam", false, true},
		{"district, no area", clear, short, false, 3, "", true, false},
		{"vague title", "Hospital needed", short, true, 0, "", true, false},
		{"four words", clear, "Patients travel forty kilometres.", true, 0, "", true, false},
		{"empty details", clear, "", true, 0, "", true, false},
		{"full details", clear, goodBody, true, 0, "", false, false},
	} {
		in := petitioncheck.Input{Title: c.title, Body: c.body, Statewide: c.statewide, DistrictID: c.district, Area: c.area, HasContact: hasContact}
		if got := slices.Contains(codes(petitioncheck.Check(in)), "body_short:body"); got != c.problem {
			t.Errorf("%s: body_short=%v, want %v", c.name, got, c.problem)
		}
		if got := slices.Contains(petitioncheck.Warnings(in), "thin_details"); got != c.warned {
			t.Errorf("%s: thin_details=%v, want %v", c.name, got, c.warned)
		}
	}
}

// One person's pending application, in Romanized Tamil and Tamil, and the
// shared grievances that must not be taken for one.
func TestPersonalRequests(t *testing.T) {
	for _, c := range []struct {
		text string
		want bool
	}{
		{"Patta apply panni one year waiting, nobody answers", true},
		{"Sewing machine apply panni 3 years agathu, still varala", true},
		{"Pension application pending for months", true},
		{"Please add my family to the housing scheme, my son is unwell", true},
		{"எனது மகனுக்கு வீடு கட்டும் திட்டத்தில் முன்னுரிமை வேண்டும்", true},
		{"விண்ணப்பம் கொடுத்து ஆறு மாதங்களாக பதில் இல்லை", true},
		{"We residents have waited years for patta on housing board plots", false},
		{"எங்கள் பகுதி மக்களுக்கு பட்டா வழங்க ஆண்டுகளாக காத்திருக்கிறோம்", false},
		{"Extend the laptop scheme to private college students", false},
		{"A government order for name changes in birth certificates", false},
	} {
		in := draft("A title", c.text)
		if got := slices.Contains(petitioncheck.Warnings(in), "looks_personal"); got != c.want {
			t.Errorf("%q: looks_personal=%v, want %v", c.text, got, c.want)
		}
	}
}

// A home address, a relation or a person's age prompts the writer to remove it.
func TestPersonalDetails(t *testing.T) {
	for _, c := range []struct {
		text string
		want bool
	}{
		{"From: Murugan, Door No. 12/4A, Gandhi Street", true},
		{"H.No 45, second cross", true},
		{"அனுப்புநர்: முருகன், கதவு எண் 12", true},
		{"வீட்டு எண் 7, பெரிய தெரு", true},
		{"Ravi S/o Kannan of this village", true},
		{"கண்ணன் த/பெ முருகன்", true},
		{"My son, age 9, cannot speak", true},
		{"a girl of 14 years old", true},
		{"என் மகளுக்கு 12 வயது", true},
		{"The site is at 139/73A, Main Road", false},
		{"Our pincode is 600001", false},
		{"There is no house near the lake and no road", false},
		{"Schools for children aged between 6 and 14", false},
		{"Seats in the age group of 18 to 25", false},
	} {
		in := draft("A title", c.text)
		if got := slices.Contains(petitioncheck.Warnings(in), "personal_details"); got != c.want {
			t.Errorf("%q: personal_details=%v, want %v", c.text, got, c.want)
		}
	}
}
