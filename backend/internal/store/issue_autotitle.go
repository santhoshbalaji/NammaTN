package store

import (
	"context"
	"strings"
)

// The apps fill in a title when the reporter leaves it empty: the category name,
// or "<category> — <constituency>". Every such report reads the same, although
// the form often asked what is wrong. autoTitleRule names the answers that say it.
type autoTitleRule struct {
	problem string   // the answer that leads the title
	context []string // the first of these with an answer follows it
	prefix  string   // for answers that do not stand alone ("Dog")
}

var autoTitleRules = map[string]autoTitleRule{
	"roads-potholes":        {problem: "damageType", context: []string{"roadClass"}},
	"bridges-flyovers":      {problem: "structureType", context: []string{"hazardLevel"}, prefix: "Damaged structure"},
	"road-safety":           {problem: "hazardType"},
	"water-bodies":          {problem: "issueType", context: []string{"waterbodyName", "waterbodyType"}},
	"dams-canals":           {problem: "issueType", context: []string{"structureName", "structureType"}},
	"flooding-drainage":     {problem: "cause", prefix: "Flooding"},
	"govt-buildings":        {problem: "riskLevel", context: []string{"buildingName", "buildingType"}},
	"port-facilities":       {problem: "facilityType", context: []string{"portName"}, prefix: "Port facility"},
	"stray-animals":         {problem: "animalType", prefix: "Stray animals"},
	"encroachment":          {problem: "encroachmentType", prefix: "Encroachment"},
	"public-safety-hazards": {problem: "hazardType"},
}

// autoTitleFreeText are the answers people type; the rest are fixed options.
var autoTitleFreeText = map[string]bool{"waterbodyName": true, "structureName": true, "buildingName": true, "portName": true}

// issueTitleFromAnswers builds a title from the reporter's form answers, or ""
// when they do not say what is wrong.
func issueTitleFromAnswers(categorySlug string, attrs map[string]any, place string) string {
	rule, ok := autoTitleRules[categorySlug]
	if !ok {
		return ""
	}
	answer := func(key string) string {
		v := strings.Join(strings.Fields(mapAttrString(attrs, key)), " ")
		if l := strings.ToLower(v); l == "other" || l == "not sure" || strings.HasPrefix(l, "other /") {
			return ""
		}
		return v
	}
	problem := answer(rule.problem)
	if problem == "" {
		return ""
	}
	title := problem
	if rule.prefix != "" {
		title = rule.prefix + " – " + lowerFirst(problem)
	}
	for _, key := range rule.context {
		v := answer(key)
		if v == "" {
			continue
		}
		if !autoTitleFreeText[key] {
			v = lowerFirst(v)
		}
		title += " – " + v
		break
	}
	if place = strings.TrimSpace(place); place != "" {
		title += ", " + place
	}
	if r := []rune(title); len(r) > 160 {
		title = strings.TrimSpace(string(r[:160]))
	}
	return title
}

func lowerFirst(s string) string {
	r := []rune(s)
	if len(r) == 0 {
		return s
	}
	return strings.ToLower(string(r[:1])) + string(r[1:])
}

// isAutoTitle reports whether a title is one the apps make up, exactly: anything
// else was typed by the reporter.
func isAutoTitle(title, categoryName, acName string) bool {
	title = strings.TrimSpace(title)
	return categoryName != "" && (title == categoryName || (acName != "" && title == categoryName+" — "+acName))
}

// improveAutoTitle returns a better title for one the app made up, or the title
// unchanged: when the reporter wrote it, or gave no answers to build one from.
func (s *IssueStore) improveAutoTitle(ctx context.Context, title, categorySlug string, acID int, attrs map[string]any) string {
	if _, ok := autoTitleRules[categorySlug]; !ok || len(attrs) == 0 {
		return title
	}
	var categoryName, acName string
	if err := s.pool.QueryRow(ctx, `SELECT c.name, COALESCE((SELECT name FROM assembly_constituencies WHERE id = $2),'')
		FROM issue_categories c WHERE c.slug = $1`, categorySlug, acID).Scan(&categoryName, &acName); err != nil {
		return title
	}
	if !isAutoTitle(title, categoryName, acName) {
		return title
	}
	if better := issueTitleFromAnswers(categorySlug, attrs, acName); better != "" {
		return better
	}
	return title
}

// appMadeTitle reports whether a stored title was made up by the app, by either
// rule, and whether it names the constituency.
func (s *IssueStore) appMadeTitle(ctx context.Context, in CreateIssueInput) (made, place bool, err error) {
	var categoryName, acName string
	if err := s.pool.QueryRow(ctx, `SELECT COALESCE((SELECT name FROM issue_categories WHERE slug = $1),''),
		COALESCE((SELECT name FROM assembly_constituencies WHERE id = $2),'')`, in.CategorySlug, in.AcID).
		Scan(&categoryName, &acName); err != nil {
		return false, false, err
	}
	if isAutoTitle(in.Title, categoryName, acName) {
		return true, strings.TrimSpace(in.Title) != categoryName, nil
	}
	built := issueTitleFromAnswers(in.CategorySlug, in.Attributes, acName)
	return built != "" && in.Title == built, acName != "", nil
}
