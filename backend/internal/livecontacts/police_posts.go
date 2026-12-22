package livecontacts

import (
	"context"
	"regexp"
	"strings"
)

// PolicePost is one post a public Contact Us block lists, whether or not
// anyone holds it. ParsePolicePublicPage answers "whom can I call"; this
// answers "which posts exist", so vacant posts, rows without a number and the
// sub-division headings of the station tables are kept, and no phone or email
// is read.
type PolicePost struct {
	Post        string // "DEPUTY SUPERINTENDENT OF POLICE", or a special unit's own wording ("SP, Metro Zone Chennai")
	Place       string // the post's charge: a sub-division, a branch, a station; "" for a special unit
	SubDivision string // station rows: the heading they are listed under ("ARIYALUR", "PEW")
	Holder      string // as published, honorific dropped; "" when vacant or not named
	Station     bool   // a police station row; the post is its Station House Officer
	Vacant      bool   // the page itself says the post is vacant
}

// StationHeadPost is the post of a police-station row: the pages name the
// officer in charge without a designation.
const StationHeadPost = "Station House Officer"

var (
	// "Vacant", "Vaccant", "Vacatn": the whole cell, so no place name matches.
	ppVacantRe = regexp.MustCompile(`(?i)^vac+a\w*\.?$`)
	// "ARIYALUR SUB DIVISION POLICE STATIONS", "Coimbatore PodanurACP OFFICE POLICE STATIONS".
	ppStationHeadRe = regexp.MustCompile(`(?i)^(.*?)\s*(sub\s*-?\s*division|acp\s+office)\s+police\s+stations?\s*$`)
	// Phone lines listed among the posts.
	ppLineRe = regexp.MustCompile(`(?i)^(-|control\s+room|toll\s+free.*|whatsapp.*|help\s*line.*)$`)
	ppHonRe  = regexp.MustCompile(`(?i)^\s*(thiru|tmt|selvi|thirumathi)\b`)
)

// sectionPost is headingPost for the post list. One block heads its vacant
// Additional Commissioner post "COMMISSIONER OF POLICE - Addl. COP".
func sectionPost(h string) string {
	p := headingPost(h)
	if strings.EqualFold(p, "COMMISSIONER OF POLICE") && strings.Contains(strings.ToUpper(h), "ADDL") {
		return "ADDITIONAL COMMISSIONER OF POLICE"
	}
	return p
}

// ParsePolicePosts reads every post of one public contact block, in page
// order. RTI roles and phone lines are not posts and are left out.
func ParsePolicePosts(page string) []PolicePost {
	page = ppStyleRe.ReplaceAllString(page, "")
	var out []PolicePost
	nameCol, placeCol, postCol := -1, -1, -1
	stationTable := false
	post, division := "", ""
	for _, rm := range ppRowRe.FindAllStringSubmatch(page, -1) {
		var cells, filled []string
		for _, cm := range ppCellRe.FindAllStringSubmatch(rm[1], -1) {
			c := CleanText(cm[1])
			cells = append(cells, c)
			if c != "" {
				filled = append(filled, c)
			}
		}
		if len(filled) == 0 {
			continue
		}
		if ppHeaderRe.MatchString(cells[0]) {
			nameCol, placeCol, postCol, stationTable = -1, -1, -1, false
			for i, c := range cells {
				switch l := strings.ToLower(c); {
				case strings.Contains(l, "designation"):
					postCol = i
				case strings.Contains(l, "officer"):
					nameCol = i
				case strings.Contains(l, "police station"):
					placeCol, stationTable = i, true
				case strings.Contains(l, "district"):
					placeCol = i
				}
			}
			post, division = "", ""
			continue
		}
		if len(filled) == 1 && !ppSerialRe.MatchString(filled[0]) {
			if m := ppStationHeadRe.FindStringSubmatch(filled[0]); m != nil {
				division = strings.TrimSpace(m[1])
			} else {
				post = sectionPost(filled[0])
			}
			continue
		}
		get := func(i int) string {
			if i >= 0 && i < len(cells) {
				return cells[i]
			}
			return ""
		}
		name, place := get(nameCol), get(placeCol)
		if ppHonRe.MatchString(place) && !ppHonRe.MatchString(name) {
			name, place = place, name // "DCB | Thiru P.Raja": the two cells swapped
		}
		p := PolicePost{Post: post, Place: place, Station: stationTable}
		if postCol >= 0 {
			// A special unit's rows are numbered; an unnumbered one is a phone line.
			if p.Post = strings.Trim(get(postCol), " ,"); !ppSerialRe.MatchString(cells[0]) {
				continue
			}
		}
		if stationTable {
			p.Post, p.SubDivision = StationHeadPost, division
		}
		name = strings.Trim(name, " .,")
		if p.Post == "" || ppLineRe.MatchString(p.Post) || ppRTIRoleRe.MatchString(name) ||
			ppRTIRoleRe.MatchString(strings.TrimPrefix(p.Post, "The ")) || (stationTable && place == "") {
			continue
		}
		if ppVacantRe.MatchString(name) {
			p.Vacant = true
		} else if raw := CleanPoliceName(name); raw != "" && raw != "-" && !IsVacantName(raw) {
			p.Holder = officerDisplayName(raw)
		}
		out = append(out, p)
	}
	return out
}

// PoliceSectionPosts reads the officers a public Contact Us block lists (as
// PoliceSectionRoster does) together with every post on it, vacant ones
// included. ok is false when the block could not be read.
func (s *Service) PoliceSectionPosts(ctx context.Context, sec PoliceSection) (contacts []Contact, posts []PolicePost, ok bool) {
	page, err := s.policeSectionPage(ctx, sec)
	if err != nil {
		return nil, nil, false
	}
	return ParsePolicePublicPage(page), ParsePolicePosts(page), true
}
