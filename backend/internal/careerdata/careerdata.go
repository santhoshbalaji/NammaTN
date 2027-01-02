// Package careerdata is the list of posts that government bodies recruit from
// the public, with who may apply for each: the degree and its subject, courses,
// experience and age. A rule is that of the last official notice (or service
// rule) for the post, named in its source. Unlike a notice on the jobs page, a
// post stays in the list when nobody recruits for it at the moment.
//
// The rules have the shape of a notice's reading (package jobdata), so the
// browser compares both with a person's answers in the same way.
package careerdata

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"nammatn/backend/internal/jobdata"
)

// Text is words in English and Tamil.
type Text = jobdata.Text

// Board is a body that recruits.
type Board struct {
	Key  string `json:"key"`
	Name Text   `json:"name"`
	// Union: a body of the Union Government, not of Tamil Nadu.
	Union bool `json:"union,omitempty"`
	// URL is its own page of notices.
	URL string `json:"url"`
}

// Source is the official document a rule was read in.
type Source struct {
	Title string `json:"title"`
	URL   string `json:"url"`
	Day   string `json:"day"` // of the document
	Page  int    `json:"page,omitempty"`
	// Quote is the rule in the document's own words, for whoever checks it.
	Quote string `json:"quote"`
}

// Career is a post and its rules.
type Career struct {
	ID         string `json:"id"`
	Board      string `json:"board"`
	Group      string `json:"group"`
	Department Text   `json:"department"`
	Contract   bool   `json:"contract,omitempty"`
	jobdata.Post
	Selection *Text  `json:"selection,omitempty"`
	Source    Source `json:"source"`
}

// Group is a kind of work.
type Group struct {
	Key  string `json:"key"`
	Name Text   `json:"name"`
}

// Groups are the kinds of work, in the order shown.
var Groups = []Group{
	{"engineering", Text{En: "Engineering", Ta: "பொறியியல்"}},
	{"health", Text{En: "Hospitals and health", Ta: "மருத்துவம், சுகாதாரம்"}},
	{"teaching", Text{En: "Teaching and research", Ta: "ஆசிரியர், ஆராய்ச்சி"}},
	{"office", Text{En: "Offices and accounts", Ta: "அலுவலகம், கணக்கு"}},
	{"science", Text{En: "Science and laboratories", Ta: "அறிவியல், ஆய்வகம்"}},
	{"farm", Text{En: "Farming, animals and forests", Ta: "வேளாண்மை, கால்நடை, வனம்"}},
	{"law", Text{En: "Law and courts", Ta: "சட்டம், நீதிமன்றம்"}},
	{"police", Text{En: "Police, fire and defence", Ta: "காவல், தீயணைப்பு, பாதுகாப்பு"}},
	{"social", Text{En: "Social welfare", Ta: "சமூக நலம்"}},
	{"trade", Text{En: "Trades, drivers and helpers", Ta: "தொழிற்பணி, ஓட்டுநர், உதவியாளர்"}},
	{"other", Text{En: "Other", Ta: "பிற"}},
}

//go:embed boards.json posts/*.json
var files embed.FS

var boards, careers = load()

// Boards are the bodies that recruit; Careers all posts. Both are read-only.
func Boards() []Board   { return boards }
func Careers() []Career { return careers }

// In are all posts with their words in one language, "en" or "ta", so that a
// phone downloads half; the other language is empty. Tamil keeps the English
// name too, as many look for a post by it. Any other language: both.
func In(lang string) []Career {
	if only, ok := single[lang]; ok {
		return only
	}
	return careers
}

var single = map[string][]Career{"en": inOne("en"), "ta": inOne("ta")}

func inOne(lang string) []Career {
	cut := func(t Text) Text {
		if lang == "ta" {
			return Text{Ta: t.Ta}
		}
		return Text{En: t.En}
	}
	out := slices.Clone(careers)
	for i := range out {
		c := &out[i]
		c.Department = cut(c.Department)
		if lang == "en" {
			c.Name = cut(c.Name)
		}
		if c.Selection != nil {
			s := cut(*c.Selection)
			c.Selection = &s
		}
		c.Also = slices.Clone(c.Also)
		for j, t := range c.Also {
			c.Also[j] = cut(t)
		}
		c.Routes = slices.Clone(c.Routes)
		for j := range c.Routes {
			c.Routes[j].Text = cut(c.Routes[j].Text)
		}
	}
	return out
}

// Checked is the day the newest rule was read.
const Checked = "2027-01-02"

func load() ([]Board, []Career) {
	read := func(name string, into any) {
		raw, err := files.ReadFile(name)
		if err == nil {
			d := json.NewDecoder(strings.NewReader(string(raw)))
			d.DisallowUnknownFields()
			err = d.Decode(into)
		}
		if err != nil {
			panic(fmt.Sprintf("careerdata: %s: %v", name, err)) // caught by the tests
		}
	}
	var bs []Board
	read("boards.json", &bs)
	names, _ := fs.Glob(files, "posts/*.json")
	var out []Career
	for _, name := range names {
		var cs []Career
		read(name, &cs)
		out = append(out, cs...)
	}
	return bs, out
}

var reID = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func known(key string, has func(string) bool) error {
	if !has(key) {
		return fmt.Errorf("%q is not in the list", key)
	}
	return nil
}

// Check refuses a post that is incomplete or cannot be right.
func (c *Career) Check() error {
	if !reID.MatchString(c.ID) || len(c.ID) > 80 {
		return fmt.Errorf("id %q", c.ID)
	}
	if err := known(c.Board, func(k string) bool { return slices.ContainsFunc(boards, func(b Board) bool { return b.Key == k }) }); err != nil {
		return fmt.Errorf("board: %w", err)
	}
	if err := known(c.Group, func(k string) bool { return slices.ContainsFunc(Groups, func(g Group) bool { return g.Key == k }) }); err != nil {
		return fmt.Errorf("group: %w", err)
	}
	if err := jobdata.CheckText("department", c.Department, 200); err != nil {
		return err
	}
	if c.Selection != nil {
		if err := jobdata.CheckText("selection", *c.Selection, 240); err != nil {
			return err
		}
	}
	if len(c.Routes) == 0 {
		return fmt.Errorf("no route: nobody could tell who may apply")
	}
	if c.Vacancies != 0 {
		return fmt.Errorf("vacancies belong to a notice, not to a post")
	}
	if err := c.Post.Check(); err != nil {
		return err
	}
	s := c.Source
	if u, err := url.Parse(s.URL); err != nil || u.Host == "" || u.Scheme != "https" && u.Scheme != "http" {
		return fmt.Errorf("source: url %q", s.URL)
	}
	if day, err := time.Parse(time.DateOnly, s.Day); err != nil || day.Year() < 1950 || s.Day > Checked {
		return fmt.Errorf("source: day %q", s.Day)
	}
	if s.Title == "" || len([]rune(s.Quote)) < 8 {
		return fmt.Errorf("source: needs a title and the rule's own words")
	}
	return nil
}
