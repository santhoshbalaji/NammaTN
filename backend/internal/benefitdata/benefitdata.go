// Package benefitdata holds the government schemes of the benefits finder
// (/benefits): what each gives, who it is for, how to apply and the official
// source each rule was read from. The finder's questions are here too, so the
// page, the rules and the search text use the same words.
//
// Nothing a person answers reaches the server: the browser compares the answers
// with Needs. A rule that cannot be asked, or that the official page leaves
// open, is written in Also or Unclear and shown with the scheme, never guessed.
package benefitdata

import (
	"strconv"
	"strings"
)

// Text is a sentence in English and Tamil.
type Text struct {
	En string `json:"en"`
	Ta string `json:"ta"`
}

func t(en, ta string) Text { return Text{en, ta} }

// Link is an official page.
type Link struct {
	Label Text   `json:"label"`
	URL   string `json:"url"`
}

// Need is one rule about an answer. Any lists the answers that meet it, Maybe
// those the official page leaves open; Min and Max (0 = none) are for numbers.
type Need struct {
	Q     string   `json:"q"`
	Any   []string `json:"any,omitempty"`
	Min   int      `json:"min,omitempty"`
	Max   int      `json:"max,omitempty"`
	Maybe []string `json:"maybe,omitempty"`
	Text  Text     `json:"text"`
}

// Scheme is one benefit.
type Scheme struct {
	Slug string `json:"slug"`
	Kind string `json:"kind"`
	Name Text   `json:"name"`
	Get  Text   `json:"get"`
	// More about what one gets.
	More  []Text `json:"more,omitempty"`
	Needs []Need `json:"needs"`
	// Also are rules the finder does not ask about.
	Also []Text `json:"also,omitempty"`
	// Unclear says what the official page leaves open; such a scheme is always
	// among those to check.
	Unclear *Text  `json:"unclear,omitempty"`
	Docs    []Text `json:"docs,omitempty"`
	// DocsListed: the official page itself lists Docs.
	DocsListed bool   `json:"docsListed,omitempty"`
	Steps      []Text `json:"steps"`
	Office     Text   `json:"office"`
	Apply      *Link  `json:"apply,omitempty"`
	Sources    []Link `json:"sources"`
	// Checked is the day the rules were last compared with all the Sources.
	Checked string `json:"checked"`
}

// Kind groups the schemes.
type Kind struct {
	Key  string `json:"key"`
	Name Text   `json:"name"`
}

// Option is one answer.
type Option struct {
	Value string `json:"value"`
	Label Text   `json:"label"`
	// Short is used inside a rule.
	Short *Text `json:"-"`
	// Genders: offered only to these, or to anyone who skipped the question.
	Genders []string `json:"genders,omitempty"`
	// Group puts the options of a long list under headings.
	Group *Text `json:"group,omitempty"`
	// Gives are answers to the "training" question that this one settles too.
	Gives []string `json:"gives,omitempty"`
}

// When is the earlier answer that makes a question worth asking.
type When struct {
	Q   string   `json:"q"`
	Any []string `json:"any"`
}

func (o Option) only(genders ...string) Option { o.Genders = genders; return o }

// Question is one step of the finder.
type Question struct {
	Key   string `json:"key"`
	Label Text   `json:"label"`
	Help  *Text  `json:"help,omitempty"`
	// Type is number, one or many.
	Type    string   `json:"type"`
	Options []Option `json:"options,omitempty"`
	// When: asked only if the answer to Q is one of Any.
	When *When `json:"when,omitempty"`
}

var kinds = []Kind{
	{"monthly", t("Monthly help", "மாத உதவி")},
	{"study", t("Studies", "கல்வி")},
	{"family", t("Family and marriage", "குடும்பம், திருமணம்")},
	{"work", t("Work and farming", "தொழில், விவசாயம்")},
	{"business", t("Start a business", "சொந்தத் தொழில்")},
	{"disability", t("Disability", "மாற்றுத்திறன்")},
	{"health", t("Health, home and travel", "மருத்துவம், வீடு, பயணம்")},
}

func opt(value string, label Text, short *Text) Option {
	return Option{Value: value, Label: label, Short: short}
}

func help(en, ta string) *Text { x := t(en, ta); return &x }

var studying = &When{"doing", []string{"study"}}

// passed is shared with the exams and the jobs.
var passed = Question{Key: "passed", Type: "one", Label: t("What is the highest you have passed?", "நீங்கள் தேர்ச்சி பெற்ற உயர்ந்த படிப்பு எது?"), Options: []Option{
	opt("below8", t("Below class 8", "8-ஆம் வகுப்புக்குக் கீழ்"), nil),
	opt("8", t("Class 8 or 9", "8 அல்லது 9-ஆம் வகுப்பு"), nil),
	opt("10", t("Class 10 (SSLC)", "10-ஆம் வகுப்பு (SSLC)"), nil),
	opt("iti", t("ITI", "ITI"), nil),
	opt("12", t("Class 12 (HSC)", "12-ஆம் வகுப்பு (HSC)"), nil),
	opt("diploma", t("Diploma", "டிப்ளோமா"), nil),
	opt("degree", t("A degree", "இளநிலைப் பட்டம்"), nil),
	opt("pg", t("A postgraduate degree", "முதுநிலைப் பட்டம்"), nil),
	opt("phd", t("A doctorate (Ph.D.)", "முனைவர் பட்டம் (Ph.D.)"), nil),
}}

// Passed asks how far someone studied.
func Passed() Question { return passed }

// None is the answer "none of these".
const None = "none"

var questions = []Question{
	{Key: "age", Type: "number", Label: t("How old are you?", "உங்கள் வயது என்ன?")},
	{Key: "gender", Type: "one", Label: t("You are", "நீங்கள்"), Options: []Option{
		opt("woman", t("A woman or girl", "பெண்"), help("women and girls", "பெண்கள்")),
		opt("man", t("A man or boy", "ஆண்"), help("men and boys", "ஆண்கள்")),
		opt("trans", t("A transgender person", "திருநர்"), help("transgender persons", "திருநர்கள்")),
	}},
	{Key: "doing", Type: "many", Label: t("What do you do?", "நீங்கள் என்ன செய்கிறீர்கள்?"), Help: help("Choose all that apply.", "பொருந்தும் எல்லாவற்றையும் தேர்ந்தெடுங்கள்."), Options: []Option{
		opt("study", t("I study", "படிக்கிறேன்"), help("students", "மாணவர்கள்")),
		opt("farmer", t("I farm my own or leased land", "சொந்த அல்லது குத்தகை நிலத்தில் விவசாயம்"), help("farmers", "விவசாயிகள்")),
		opt("farmwork", t("I work on others’ farms for wages", "விவசாயக் கூலி வேலை"), help("farm workers", "விவசாயத் தொழிலாளர்கள்")),
		opt("worker", t("Building, driving, tailoring, house work, delivery or other daily work", "கட்டுமானம், ஓட்டுநர், தையல், வீட்டு வேலை, டெலிவரி அல்லது பிற தினசரி வேலை"), help("workers without a regular employer, such as building, driving, tailoring, house or delivery work", "அமைப்புசாராத் தொழிலாளர்கள் (கட்டுமானம், ஓட்டுநர், தையல், வீட்டு வேலை, டெலிவரி போன்றவை)")),
		opt("fisher", t("Sea fishing", "கடல் மீன்பிடித் தொழில்"), help("sea fishers", "கடல் மீனவர்கள்")),
		opt("weaver", t("Weaving", "நெசவு"), help("weavers", "நெசவாளர்கள்")),
		opt("artisan", t("A traditional craft or trade", "பாரம்பரிய கைவினை அல்லது கைத்தொழில்"), help("traditional artisans", "பாரம்பரிய கைவினைஞர்கள்")),
		opt("jobless", t("I am looking for a job", "வேலை தேடுகிறேன்"), help("people without a job", "வேலையில்லாதோர்")),
		opt("business", t("I want to start or grow a business", "தொழில் தொடங்க அல்லது விரிவாக்க விரும்புகிறேன்"), help("people starting or growing a business", "தொழில் தொடங்குவோர், விரிவாக்குவோர்")),
		opt(None, t("None of these", "இவை எதுவும் இல்லை"), nil),
	}},
	func() Question { q := passed; q.When = &When{"doing", []string{"jobless", "business"}}; return q }(),
	{Key: "study", Type: "one", When: studying, Label: t("What do you study now?", "இப்போது என்ன படிக்கிறீர்கள்?"), Options: []Option{
		opt("1-5", t("Class 1 to 5", "1 முதல் 5-ஆம் வகுப்பு"), nil),
		opt("6-8", t("Class 6 to 8", "6 முதல் 8-ஆம் வகுப்பு"), nil),
		opt("9-10", t("Class 9 or 10", "9 அல்லது 10-ஆம் வகுப்பு"), nil),
		opt("11-12", t("Class 11 or 12", "11 அல்லது 12-ஆம் வகுப்பு"), nil),
		opt("iti", t("ITI or diploma", "ITI அல்லது டிப்ளமோ"), nil),
		opt("degree", t("First degree", "இளநிலைப் பட்டம்"), nil),
		opt("pg", t("Postgraduate degree", "முதுநிலைப் பட்டம்"), nil),
		opt("phd", t("PhD", "முனைவர் பட்டம் (PhD)"), nil),
	}},
	{Key: "school", Type: "one", When: studying, Label: t("Which school is it, or was it from class 6 to 12?", "எந்தப் பள்ளி? (கல்லூரி மாணவர்கள்: 6 முதல் 12-ஆம் வகுப்பு வரை படித்த பள்ளி)"), Options: []Option{
		opt("gov", t("Government school", "அரசுப் பள்ளி"), nil),
		opt("aided", t("Government-aided school", "அரசு உதவி பெறும் பள்ளி"), nil),
		opt("private", t("Private school", "தனியார் பள்ளி"), nil),
	}},
	{Key: "income", Type: "one", Label: t("What does your family earn in a year?", "உங்கள் குடும்பத்தின் ஆண்டு வருமானம் எவ்வளவு?"), Help: help("Use the amount on your income certificate if you have one.", "வருமானச் சான்றிதழ் இருந்தால் அதில் உள்ள தொகையைப் பயன்படுத்துங்கள்."), Options: []Option{
		opt("72000", t("Up to ₹72,000", "₹72,000 வரை"), nil),
		opt("100000", t("₹72,001 to ₹1 lakh", "₹72,001 முதல் ₹1 லட்சம்"), nil),
		opt("120000", t("Above ₹1 lakh, up to ₹1.2 lakh", "₹1 லட்சத்துக்கு மேல், ₹1.2 லட்சம் வரை"), nil),
		opt("200000", t("Above ₹1.2 lakh, up to ₹2 lakh", "₹1.2 லட்சத்துக்கு மேல், ₹2 லட்சம் வரை"), nil),
		opt("250000", t("Above ₹2 lakh, up to ₹2.5 lakh", "₹2 லட்சத்துக்கு மேல், ₹2.5 லட்சம் வரை"), nil),
		opt("300000", t("Above ₹2.5 lakh, up to ₹3 lakh", "₹2.5 லட்சத்துக்கு மேல், ₹3 லட்சம் வரை"), nil),
		opt("500000", t("Above ₹3 lakh, up to ₹5 lakh", "₹3 லட்சத்துக்கு மேல், ₹5 லட்சம் வரை"), nil),
		opt("800000", t("Above ₹5 lakh, up to ₹8 lakh", "₹5 லட்சத்துக்கு மேல், ₹8 லட்சம் வரை"), nil),
		opt("1200000", t("Above ₹8 lakh, up to ₹12 lakh", "₹8 லட்சத்துக்கு மேல், ₹12 லட்சம் வரை"), nil),
		opt("99999999", t("Above ₹12 lakh", "₹12 லட்சத்துக்கு மேல்"), nil),
	}},
	{Key: "community", Type: "one", Label: t("Which community is on your certificate?", "உங்கள் சாதிச் சான்றிதழில் உள்ள பிரிவு எது?"), Options: []Option{
		opt("sc", t("SC (Adi Dravidar, Arunthathiyar)", "SC (ஆதிதிராவிடர், அருந்ததியர்)"), help("SC", "SC")),
		opt("scc", t("Christian of Adi Dravidar origin", "கிறிஸ்தவ ஆதிதிராவிடர்"), help("Christian Adi Dravidar", "கிறிஸ்தவ ஆதிதிராவிடர்")),
		opt("st", t("ST (Tribal)", "ST (பழங்குடியினர்)"), help("ST", "ST")),
		opt("bc", t("BC or BC Muslim", "BC அல்லது BC முஸ்லிம்"), help("BC", "BC")),
		opt("mbc", t("MBC or DNC", "MBC அல்லது DNC"), help("MBC and DNC", "MBC, DNC")),
		opt("other", t("Other community", "பிற பிரிவு"), nil),
	}},
	{Key: "disability", Type: "one", Label: t("Do you have a disability?", "உங்களுக்கு மாற்றுத்திறன் உள்ளதா?"), Help: help("Use the percentage on the disability certificate.", "மாற்றுத்திறனாளி சான்றிதழில் உள்ள சதவீதத்தைப் பயன்படுத்துங்கள்."), Options: []Option{
		opt("0", t("No, or below 40%", "இல்லை, அல்லது 40%-க்குக் கீழ்"), nil),
		opt("40", t("40% to 74%", "40% முதல் 74%"), nil),
		opt("75", t("75% to 79%", "75% முதல் 79%"), nil),
		opt("80", t("80% or more", "80% அல்லது அதற்கு மேல்"), nil),
	}},
	{Key: "life", Type: "many", Label: t("Is any of this true for you?", "இவற்றில் எது உங்களுக்குப் பொருந்தும்?"), Help: help("Choose all that apply.", "பொருந்தும் எல்லாவற்றையும் தேர்ந்தெடுங்கள்."), Options: []Option{
		opt("widow", t("My husband has died", "கணவர் இறந்துவிட்டார்"), help("widows", "கைம்பெண்கள்")).only("woman"),
		opt("separated", t("Divorced, separated or left by my husband", "விவாகரத்து, பிரிவு அல்லது கணவரால் கைவிடப்பட்டவர்"), help("divorced, separated or deserted wives", "விவாகரத்து பெற்ற, பிரிந்த அல்லது கைவிடப்பட்ட பெண்கள்")).only("woman"),
		opt("single", t("I never married", "திருமணம் ஆகவில்லை"), help("women who never married", "திருமணமாகாத பெண்கள்")).only("woman"),
		opt("pregnant", t("Pregnant, or had a baby in the last year", "கர்ப்பமாக உள்ளேன், அல்லது ஓராண்டுக்குள் குழந்தை பிறந்தது"), help("pregnant women and new mothers", "கர்ப்பிணிகள், புதிய தாய்மார்கள்")).only("woman", "trans"),
		opt("marrying", t("About to marry, or married recently", "விரைவில் திருமணம், அல்லது சமீபத்தில் திருமணம் ஆனது"), help("couples about to marry or just married", "திருமணம் செய்யவுள்ள அல்லது சமீபத்தில் செய்த தம்பதியர்")),
		opt("daughters", t("I have only one or two daughters, and no son", "ஒரு மகள் அல்லது இரண்டு மகள்கள் மட்டும்; மகன் இல்லை"), help("parents of only one or two daughters", "ஒன்று அல்லது இரண்டு மகள்கள் மட்டும் உள்ள பெற்றோர்")),
		opt("orphan", t("I lost one or both parents", "பெற்றோரில் ஒருவரை அல்லது இருவரையும் இழந்தவர்"), help("children who lost one or both parents", "பெற்றோரில் ஒருவரை அல்லது இருவரையும் இழந்த குழந்தைகள்")),
		opt("earner", t("The main earner of my family died recently", "குடும்பத்தின் முக்கிய வருவாய் ஈட்டுபவர் சமீபத்தில் இறந்துவிட்டார்"), help("families whose main earner has died", "முக்கிய வருவாய் ஈட்டுபவரை இழந்த குடும்பங்கள்")),
		opt("nohouse", t("I have no house of my own, or live in a hut", "சொந்த வீடு இல்லை, அல்லது குடிசையில் வசிக்கிறேன்"), help("families without a house, or living in a hut", "சொந்த வீடு இல்லாத அல்லது குடிசையில் வசிக்கும் குடும்பங்கள்")),
		opt(None, t("None of these", "இவை எதுவும் இல்லை"), nil),
	}},
}

// Kinds, Questions and Schemes are read-only.
func Kinds() []Kind         { return kinds }
func Questions() []Question { return questions }
func Schemes() []Scheme     { return schemes }

func init() {
	for i := range schemes {
		schemes[i].Checked = schemes[i].checked()
	}
}

// BySlug finds a scheme.
func BySlug(slug string) *Scheme {
	for i := range schemes {
		if schemes[i].Slug == slug {
			return &schemes[i]
		}
	}
	return nil
}

func question(key string) *Question {
	for i := range questions {
		if questions[i].Key == key {
			return &questions[i]
		}
	}
	panic("benefitdata: no question " + key)
}

func (q *Question) option(v string) *Option {
	for i := range q.Options {
		if q.Options[i].Value == v {
			return &q.Options[i]
		}
	}
	panic("benefitdata: no answer " + v + " to " + q.Key)
}

// labels joins the names of some answers: "SC, ST".
func labels(key string, vals []string) (en, ta string) {
	var ens, tas []string
	for _, v := range vals {
		o := question(key).option(v)
		x := o.Label
		if o.Short != nil {
			x = *o.Short
		}
		ens, tas = append(ens, x.En), append(tas, x.Ta)
	}
	return strings.Join(ens, ", "), strings.Join(tas, ", ")
}

func age(lo, hi int) Need {
	n := Need{Q: "age", Min: lo, Max: hi}
	a, b := strconv.Itoa(lo), strconv.Itoa(hi)
	switch {
	case hi == 0:
		n.Text = t("Age "+a+" or above", a+" வயது அல்லது அதற்கு மேல்")
	case lo == 0:
		n.Text = t("Age "+b+" or below", b+" வயது வரை")
	default:
		n.Text = t("Age "+a+" to "+b, a+" முதல் "+b+" வயது வரை")
	}
	return n
}

// rupees writes 250000 as "₹2.5 lakh".
func rupees(n int) (en, ta string) {
	s := "₹" + strconv.FormatFloat(float64(n)/100000, 'f', -1, 64)
	return s + " lakh", s + " லட்சம்"
}

func income(most int) Need {
	en, ta := rupees(most)
	return Need{Q: "income", Max: most, Text: t("Family income up to "+en+" a year", "குடும்ப ஆண்டு வருமானம் "+ta+" வரை")}
}

func disabled(least int) Need {
	p := strconv.Itoa(least)
	return Need{Q: "disability", Min: least, Text: t("Disability of "+p+"% or more", "மாற்றுத்திறன் "+p+"% அல்லது அதற்கு மேல்")}
}

func anyOf(q string, vals ...string) Need {
	en, ta := labels(q, vals)
	n := Need{Q: q, Any: vals}
	switch q {
	case "community":
		n.Text = t("Community: "+en, "பிரிவு: "+ta)
	case "study":
		n.Text = t("Studying: "+en, "படிப்பு: "+ta)
	case "school":
		n.Text = t("School: "+en, "பள்ளி: "+ta)
	default:
		n.Text = t("For "+en, "யாருக்கு: "+ta)
	}
	return n
}

// passedFrom asks for a level of study, or any above it.
func passedFrom(level, en, ta string) Need {
	n := Need{Q: passed.Key, Text: t(en, ta)}
	for _, o := range passed.Options {
		if o.Value == level || len(n.Any) > 0 {
			n.Any = append(n.Any, o.Value)
		}
	}
	return n
}

func (n Need) maybe(vals ...string) Need { n.Maybe = vals; return n }
