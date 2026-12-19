package store

// Makkal Arangam as a petition platform. A petition is a row of `proposals`
// (the table ideas always lived in), and `upvotes` is its signature count.
//
// Two rules shape everything here: the public status is derived, never stored,
// and there are no dates. A milestone is a NammaTN community goal: the signers
// are told, nothing is filed with the Government, and no clock starts.

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	// ErrPetitionClosed: the petition no longer takes signatures.
	ErrPetitionClosed = errors.New("petition is closed for signatures")
	// ErrInvalidPetitionStatus: the status filter is not a derived status.
	ErrInvalidPetitionStatus = errors.New("invalid petition status")
	// ErrInvalidPetitionTopic: the topic filter is not one of PetitionTopics.
	ErrInvalidPetitionTopic = errors.New("invalid petition topic")
	// ErrInvalidPetitionStage: the stage filter is not one of the stages.
	ErrInvalidPetitionStage = errors.New("invalid petition stage")
)

// ---- Derived status ----

const (
	PetitionHidden            = "hidden"
	PetitionMerged            = "merged"
	PetitionImplemented       = "implemented"
	PetitionAccepted          = "accepted"
	PetitionDeclined          = "declined"
	PetitionReplied           = "replied"
	PetitionResponseRequested = "response_requested"
	PetitionGathering         = "gathering"
)

var petitionStatuses = map[string]bool{
	PetitionHidden: true, PetitionMerged: true, PetitionImplemented: true, PetitionAccepted: true,
	PetitionDeclined: true, PetitionReplied: true, PetitionResponseRequested: true, PetitionGathering: true,
}

// petitionDisplayStatus is the public status of a petition; the first matching
// rule wins. petitionDisplayStatusSQL must stay its exact mirror.
func petitionDisplayStatus(visibility, status, response string, milestoneAt *time.Time) string {
	switch {
	case visibility == "hidden":
		return PetitionHidden
	case visibility == "merged":
		return PetitionMerged
	case status == "implemented":
		return PetitionImplemented
	case status == "accepted":
		return PetitionAccepted
	case status == "declined":
		return PetitionDeclined
	case response != "":
		return PetitionReplied
	case milestoneAt != nil:
		return PetitionResponseRequested
	default:
		return PetitionGathering
	}
}

const petitionDisplayStatusSQL = `(CASE
	WHEN p.visibility = 'hidden' THEN 'hidden'
	WHEN p.visibility = 'merged' THEN 'merged'
	WHEN p.status = 'implemented' THEN 'implemented'
	WHEN p.status = 'accepted' THEN 'accepted'
	WHEN p.status = 'declined' THEN 'declined'
	WHEN p.response <> '' THEN 'replied'
	WHEN p.milestone_at IS NOT NULL THEN 'response_requested'
	ELSE 'gathering' END)`

func petitionSigningOpen(displayStatus string) bool {
	switch displayStatus {
	case PetitionGathering, PetitionResponseRequested, PetitionReplied, PetitionAccepted:
		return true
	}
	return false
}

// ---- Milestones ----

// PetitionMilestones are NammaTN's community goals. A statewide petition uses
// its own, higher ladder; every other petition uses the district one. They are
// NammaTN's choice and ask nothing of the Government.
type PetitionMilestones struct {
	District  []int
	Statewide []int
}

var (
	defaultDistrictMilestones  = []int{25, 100, 500}
	defaultStatewideMilestones = []int{100, 500, 2000}
)

// SetMilestones overrides the milestone ladders; an empty ladder keeps the
// default.
func (s *ParticipationStore) SetMilestones(m PetitionMilestones) {
	s.milestones = m
}

func (m PetitionMilestones) levels(statewide bool) []int {
	l, fallback := m.District, defaultDistrictMilestones
	if statewide {
		l, fallback = m.Statewide, defaultStatewideMilestones
	}
	if len(l) == 0 {
		return fallback
	}
	return l
}

// reached is the number of levels a signature count has met.
func (m PetitionMilestones) reached(statewide bool, count int) int {
	n := 0
	for _, l := range m.levels(statewide) {
		if count >= l {
			n++
		}
	}
	return n
}

// next is the first level still ahead, or nil after the last one. Levels
// already reached stay reached even if signatures were withdrawn since.
func (m PetitionMilestones) next(statewide bool, level, count int) *int {
	for i, l := range m.levels(statewide) {
		if i >= level && l > count {
			return &l
		}
	}
	return nil
}

// ---- Official reference marks ----

// PetitionOfficialMark is one of the signature counts in G.O.(Ms) No.31 (AI, IT
// and Digital Services (C1) Department, 24.11.2026) for the Government's own
// Makkal Arangam portal. It is a comparison only: signing on NammaTN files
// nothing with the Government. Computed from the count, never stored.
type PetitionOfficialMark struct {
	Signatures int  `json:"signatures"`
	Reached    bool `json:"reached"`
}

// officialMarkCounts: 10,000 are "taken up by the Government for
// consideration"; 5,00,000 get "a dedicated one-day discussion" in the
// Assembly.
var officialMarkCounts = []int{10000, 500000}

// petitionOfficialMarks compares a signature count with the G.O.'s numbers,
// whatever the petition's scope.
func petitionOfficialMarks(count int) []PetitionOfficialMark {
	out := make([]PetitionOfficialMark, len(officialMarkCounts))
	for i, n := range officialMarkCounts {
		out[i] = PetitionOfficialMark{Signatures: n, Reached: count >= n}
	}
	return out
}

// ---- Stage ----

// The stage filter: how far a petition has come. Stages overlap (a petition
// past 10,000 has also reached a community goal); each is one test.
const (
	// PetitionStageBelowGoal: no NammaTN community goal reached yet.
	PetitionStageBelowGoal = "below_goal"
	// PetitionStageCommunity: at least one community goal reached (kept even
	// if signatures were withdrawn since, like the milestone itself).
	PetitionStageCommunity = "community"
	// PetitionStageOfficial10k and PetitionStageOfficial5l: at least the
	// G.O.'s 10,000 or 5,00,000 signatures on NammaTN (a comparison only).
	PetitionStageOfficial10k = "official_10k"
	PetitionStageOfficial5l  = "official_5l"
)

// petitionStageMarks are the signature counts of the official stages.
var petitionStageMarks = map[string]int{
	PetitionStageOfficial10k: officialMarkCounts[0],
	PetitionStageOfficial5l:  officialMarkCounts[1],
}

func validPetitionStage(stage string) bool {
	switch stage {
	case PetitionStageBelowGoal, PetitionStageCommunity, PetitionStageOfficial10k, PetitionStageOfficial5l:
		return true
	}
	return false
}

// petitionInStage reports whether a petition is in a stage.
// petitionStageSQL must stay its exact mirror.
func petitionInStage(stage string, milestoneLevel, count int) bool {
	switch stage {
	case PetitionStageBelowGoal:
		return milestoneLevel == 0
	case PetitionStageCommunity:
		return milestoneLevel > 0
	case PetitionStageOfficial10k, PetitionStageOfficial5l:
		return count >= petitionStageMarks[stage]
	}
	return false
}

// petitionStageSQL is the condition for a valid stage; arg adds a parameter.
func petitionStageSQL(stage string, arg func(any) string) string {
	switch stage {
	case PetitionStageBelowGoal:
		return `p.milestone_level = 0`
	case PetitionStageCommunity:
		return `p.milestone_level > 0`
	default:
		return `p.upvotes >= ` + arg(petitionStageMarks[stage])
	}
}

// PetitionGoal is the next NammaTN community goal and how many signatures it
// still needs.
type PetitionGoal struct {
	Target    int `json:"target"`
	Remaining int `json:"remaining"`
}

func petitionGoal(next *int, count int) *PetitionGoal {
	if next == nil {
		return nil
	}
	return &PetitionGoal{Target: *next, Remaining: max(*next-count, 0)}
}

// ---- Public author name ----

// LabelDistrict is a district name in English and Tamil.
type LabelDistrict struct{ Name, Local string }

// AuthorLabel is all the public learns about an author: "Kavitha · Villupuram".
type AuthorLabel struct {
	FirstName     string
	District      string
	DistrictLocal string
	Name          string // FirstName and District joined, for older clients
}

var nameHonorifics = map[string]bool{
	"mr": true, "mrs": true, "ms": true, "dr": true, "thiru": true, "tmt": true, "selvi": true,
	"திரு": true, "திருமதி": true,
}

// PublicAuthorLabel reduces a profile display name to a first name, followed by
// the author's profile district (else the petition's district).
func PublicAuthorLabel(displayName string, profile, petition LabelDistrict) AuthorLabel {
	d := profile
	if d.Name == "" {
		d = petition
	}
	out := AuthorLabel{FirstName: publicFirstName(displayName), District: d.Name, DistrictLocal: d.Local}
	out.Name = out.FirstName
	if out.District != "" {
		out.Name += " · " + out.District
	}
	return out
}

func publicFirstName(displayName string) string {
	const anonymous = "Citizen"
	if strings.Contains(displayName, "@") || strings.IndexFunc(displayName, unicode.IsDigit) >= 0 {
		return anonymous
	}
	tokens := strings.Fields(displayName)
	name := ""
	for _, t := range tokens {
		if strings.Contains(t, ".") || nameHonorifics[strings.ToLower(t)] {
			continue // an initial ("R.", "K.S.") or a title
		}
		shortest := 3
		if strings.IndexFunc(t, func(r rune) bool { return unicode.Is(unicode.Tamil, r) }) >= 0 {
			shortest = 2
		}
		if countLetters(t) >= shortest {
			name = t
			break
		}
	}
	if name == "" {
		for _, t := range tokens {
			if len([]rune(t)) > len([]rune(name)) {
				name = t
			}
		}
	}
	if countLetters(name) == 0 {
		return anonymous
	}
	if name == strings.ToUpper(name) || name == strings.ToLower(name) {
		r := []rune(strings.ToLower(name))
		r[0] = unicode.ToUpper(r[0])
		name = string(r)
	}
	if r := []rune(name); len(r) > 20 {
		name = string(r[:20])
	}
	return name
}

func countLetters(s string) int {
	n := 0
	for _, r := range s {
		if unicode.IsLetter(r) {
			n++
		}
	}
	return n
}

// petitionIndexable reports whether a petition has enough in it to be offered
// to search engines.
func petitionIndexable(visibility, title, body string) bool {
	return visibility == "published" &&
		len(strings.Fields(title)) >= 3 && countLetters(title) >= 12 &&
		len(strings.Fields(body)) >= 20 && countLetters(body) >= 120
}

// ---- Trigram support ----

type trigramDB interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// ensureTrigram enables pg_trgm when it can. It never fails boot: a database
// that refuses the extension only loses fuzzy title matching.
func (s *ParticipationStore) ensureTrigram(ctx context.Context, db trigramDB) {
	if _, err := db.Exec(ctx, `CREATE EXTENSION IF NOT EXISTS pg_trgm`); err != nil {
		log.Printf("petitions: could not create pg_trgm: %v", err)
	}
	// A refused CREATE can still mean it is already installed.
	s.trigramOK = false
	if err := db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_extension WHERE extname='pg_trgm')`).Scan(&s.trigramOK); err != nil {
		log.Printf("petitions: could not check pg_trgm: %v", err)
		return
	}
	if !s.trigramOK {
		return
	}
	if _, err := db.Exec(ctx, `CREATE INDEX IF NOT EXISTS idx_proposals_title_trgm ON proposals USING gin (title gin_trgm_ops)`); err != nil {
		log.Printf("petitions: title trigram index skipped: %v", err)
	}
}

// ---- Reads ----

// Petition is the public shape of a petition. It never carries the author's id,
// full name, or anything about who signed.
type Petition struct {
	ID                  int    `json:"id"`
	Title               string `json:"title"`
	Body                string `json:"body"`
	DepartmentSlug      string `json:"departmentSlug,omitempty"`
	DepartmentName      string `json:"departmentName,omitempty"`
	DepartmentNameLocal string `json:"departmentNameLocal,omitempty"`
	Statewide           bool   `json:"statewide"`
	DistrictID          *int   `json:"districtId"`
	DistrictName        string `json:"districtName,omitempty"`
	DistrictNameLocal   string `json:"districtNameLocal,omitempty"`
	// Districts lists the districts of a petition across several of them
	// (statewide is then true); absent otherwise.
	Districts []PetitionDistrict `json:"districts,omitempty"`
	Area      string             `json:"area,omitempty"`
	// Topic is one of PetitionTopics, or "" when not set (set by an admin).
	Topic               string `json:"topic"`
	TopicName           string `json:"topicName,omitempty"`
	TopicNameLocal      string `json:"topicNameLocal,omitempty"`
	AuthorFirstName     string `json:"authorFirstName"`
	AuthorDistrict      string `json:"authorDistrict,omitempty"`
	AuthorDistrictLocal string `json:"authorDistrictLocal,omitempty"`
	AuthorName          string `json:"authorName"`
	SignatureCount      int    `json:"signatureCount"`
	Signed              bool   `json:"signed"`
	Mine                bool   `json:"mine"`
	DisplayStatus       string `json:"displayStatus"`
	NextMilestone       *int   `json:"nextMilestone"`
	// Goal is NextMilestone with what it still needs; null with it.
	Goal        *PetitionGoal `json:"goal"`
	MilestoneAt *time.Time    `json:"milestoneAt"`
	// OfficialMarks compare the count with G.O.(Ms) No.31; see PetitionOfficialMark.
	OfficialMarks  []PetitionOfficialMark `json:"officialMarks"`
	Response       string                 `json:"response,omitempty"`
	ResponderName  string                 `json:"responderName,omitempty"`
	ResponseSource string                 `json:"responseSource,omitempty"`
	ResponseURL    string                 `json:"responseUrl,omitempty"`
	RespondedAt    *time.Time             `json:"respondedAt"`
	HiddenReason   string                 `json:"hiddenReason,omitempty"`
	// ReviewReasons say why a post is held for review (hiddenReason
	// "review"); set for its author and admins only, and only while held.
	ReviewReasons []string `json:"reviewReasons,omitempty"`
	MergedIntoID  *int     `json:"mergedIntoId"`
	// MovedIssueID is the report a place-problem petition became.
	MovedIssueID *int      `json:"movedIssueId"`
	Indexable    bool      `json:"indexable"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
	// OpenFlags is set on the admin list only.
	OpenFlags *int `json:"openFlags,omitempty"`
	// ProposedLinks is the number of official links waiting for an admin;
	// admin list only.
	ProposedLinks *int `json:"proposedLinks,omitempty"`
}

// PetitionSummary counts all published petitions, whatever the filters say.
// ResponseRequested keeps its wire name for older clients: it counts petitions
// that reached a NammaTN community goal and have no reply or outcome yet.
type PetitionSummary struct {
	Petitions         int `json:"petitions"`
	Signatures        int `json:"signatures"`
	ResponseRequested int `json:"responseRequested"`
	Replied           int `json:"replied"`
	// Answered: a reply or an outcome (accepted, implemented, declined) is recorded.
	Answered int `json:"answered"`
	// ReachedGoal: at least one community goal reached (the "community" stage),
	// whatever happened since.
	ReachedGoal int `json:"reachedGoal"`
	// Districts with a published petition, counting each district of one
	// across several; statewide petitions add none.
	Districts int `json:"districts"`
}

type PetitionPage struct {
	Items    []Petition      `json:"items"`
	Total    int             `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"pageSize"`
	Summary  PetitionSummary `json:"summary"`
	// Held is the number of posts waiting for review; admin list only.
	Held *int `json:"held,omitempty"`
	// LinksToReview is the number of petitions with proposed official links;
	// admin list only.
	LinksToReview *int `json:"linksToReview,omitempty"`
}

type PetitionFilter struct {
	Query      string
	Status     string // a derived status
	Department string
	Topic      string // one of PetitionTopics
	Stage      string // below_goal | community | official_10k | official_5l
	DistrictID int
	Statewide  bool
	Mine       bool // the viewer's own, including hidden ones
	ViewerID   string
	Sort       string // top (default) | new | near
	Page       int
	PageSize   int // 12 (default), 24 or 48

	// Admin lists every visibility; the filters below apply only with it.
	Admin    bool
	Flagged  bool // has open content reports
	Unplaced bool // no place, or no department
	Held     bool // held for review
	Links    bool // has proposed official links
}

// petitionResponderSQL is the public label of whoever replied. Only a label
// written together with a response_source is a role label; anything older could
// be an account's full name.
const petitionResponderSQL = `CASE WHEN p.response_source <> '' THEN p.responder_name
	WHEN p.responder_name <> '' THEN 'Department official' ELSE '' END`

const petitionSelect = `SELECT p.id, p.title, p.body,
	COALESCE(p.department_slug,''), COALESCE(d.name,''), COALESCE(d.name_local,''),
	p.statewide, p.district_id, COALESCE(pd.name,''), COALESCE(pd.name_local,''), p.area,
	COALESCE(p.author_user_id::text,''), COALESCE(u.display_name,''), COALESCE(ud.name,''), COALESCE(ud.name_local,''),
	p.upvotes, p.status, p.visibility, p.milestone_level, p.milestone_at,
	p.response, ` + petitionResponderSQL + `,
	p.response_source, p.response_url, p.responded_at,
	p.hidden_reason, p.review_reasons, p.merged_into_id, p.moved_issue_id, p.created_at, p.updated_at,
	p.topic, ` + petitionDistrictsSQL + `
	FROM proposals p
	LEFT JOIN departments d ON d.slug = p.department_slug
	LEFT JOIN districts pd ON pd.id = p.district_id
	LEFT JOIN users u ON u.id = p.author_user_id
	LEFT JOIN districts ud ON ud.id = u.district_id`

// petitionRow is a petition plus what decides its visibility, none of which is
// serialized.
type petitionRow struct {
	Petition
	authorID   string
	visibility string
}

func (s *ParticipationStore) scanPetition(row pgx.Row, viewerID string) (petitionRow, error) {
	var (
		r                       petitionRow
		p                       = &r.Petition
		displayName, status     string
		profile, profileLocal   string
		milestoneLevel          int
		title, body, visibility string
		districts               []byte
	)
	err := row.Scan(&p.ID, &title, &body, &p.DepartmentSlug, &p.DepartmentName, &p.DepartmentNameLocal,
		&p.Statewide, &p.DistrictID, &p.DistrictName, &p.DistrictNameLocal, &p.Area,
		&r.authorID, &displayName, &profile, &profileLocal,
		&p.SignatureCount, &status, &visibility, &milestoneLevel, &p.MilestoneAt,
		&p.Response, &p.ResponderName, &p.ResponseSource, &p.ResponseURL, &p.RespondedAt,
		&p.HiddenReason, &p.ReviewReasons, &p.MergedIntoID, &p.MovedIssueID, &p.CreatedAt, &p.UpdatedAt,
		&p.Topic, &districts)
	if err != nil {
		return r, err
	}
	if p.Districts, err = decodePetitionDistricts(districts); err != nil {
		return r, err
	}
	if t, ok := petitionTopic(p.Topic); ok {
		p.TopicName, p.TopicNameLocal = t.Name, t.NameLocal
	}
	r.visibility = visibility
	if visibility != "hidden" || p.HiddenReason != reviewHiddenReason || len(p.ReviewReasons) == 0 {
		p.ReviewReasons = nil
	}
	p.DisplayStatus = petitionDisplayStatus(visibility, status, p.Response, p.MilestoneAt)
	p.Indexable = petitionIndexable(visibility, title, body)
	p.Title = MaskContactDetails(title)
	p.Body = MaskContactDetails(body)
	p.Area = MaskContactDetails(p.Area)
	p.Response = MaskContactDetails(p.Response)
	p.ResponderName = MaskContactDetails(p.ResponderName)
	label := PublicAuthorLabel(displayName,
		LabelDistrict{profile, profileLocal}, LabelDistrict{p.DistrictName, p.DistrictNameLocal})
	p.AuthorFirstName, p.AuthorDistrict = label.FirstName, label.District
	p.AuthorDistrictLocal, p.AuthorName = label.DistrictLocal, label.Name
	p.Mine = viewerID != "" && r.authorID == viewerID
	p.OfficialMarks = petitionOfficialMarks(p.SignatureCount)
	if petitionSigningOpen(p.DisplayStatus) {
		p.NextMilestone = s.milestones.next(p.Statewide, milestoneLevel, p.SignatureCount)
		p.Goal = petitionGoal(p.NextMilestone, p.SignatureCount)
	}
	return r, nil
}

// signedSet returns which of these petitions the viewer has signed. It is asked
// only about the rows being shown.
func (s *ParticipationStore) signedSet(ctx context.Context, viewerID string, ids []int) (map[int]bool, error) {
	out := map[int]bool{}
	if viewerID == "" || len(ids) == 0 {
		return out, nil
	}
	rows, err := s.pool.Query(ctx, `SELECT proposal_id FROM proposal_votes WHERE user_id = $1 AND proposal_id = ANY($2)`, viewerID, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

// petitionSearchSQL is the text a search runs over. Addresses and long digit
// runs are cut out first, so searching cannot be used to recover a phone number
// or email that the response masks.
const petitionSearchSQL = `regexp_replace(regexp_replace(concat_ws(' ', p.title, p.body, p.area),
	'[A-Za-z0-9._%+-]+@[A-Za-z0-9-]+(\.[A-Za-z0-9-]+)+', ' ', 'g'),
	'\+?[0-9][0-9 -]{8,16}[0-9]', ' ', 'g')`

// petitionHeldSQL: held for review (petition_review.go).
const petitionHeldSQL = `(p.visibility = 'hidden' AND p.hidden_reason = 'review')`

// petitionLinksToReviewSQL: a petition (not merged) with official links the
// daily review proposed and no admin has decided yet.
const petitionLinksToReviewSQL = `(p.visibility <> 'merged' AND EXISTS (SELECT 1 FROM petition_links pl
	WHERE pl.proposal_id = p.id AND pl.status = 'proposed'))`

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// petitionWhere builds the list conditions; $n numbering starts at 1.
func petitionWhere(f PetitionFilter) (string, []any) {
	var args []any
	arg := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}
	conds := []string{`p.visibility = 'published'`}
	switch {
	case f.Admin:
		conds = []string{`TRUE`}
		if f.Flagged {
			conds = append(conds, `EXISTS (SELECT 1 FROM content_flags cf WHERE cf.target_type = 'proposal'
				AND cf.status = 'open' AND cf.target_id = p.id::text)`)
		}
		if f.Unplaced {
			conds = append(conds, `((p.district_id IS NULL AND NOT p.statewide) OR COALESCE(p.department_slug,'') = '')`)
		}
		if f.Held {
			conds = append(conds, petitionHeldSQL)
		}
		if f.Links {
			conds = append(conds, petitionLinksToReviewSQL)
		}
	case f.Mine:
		conds = []string{`p.visibility IN ('published','hidden')`, `p.author_user_id = ` + arg(f.ViewerID)}
	}
	if q := strings.TrimSpace(f.Query); q != "" {
		conds = append(conds, petitionSearchSQL+` ILIKE `+arg("%"+likeEscaper.Replace(q)+"%"))
	}
	if f.Status != "" {
		conds = append(conds, petitionDisplayStatusSQL+` = `+arg(f.Status))
	}
	if f.Department != "" {
		conds = append(conds, `p.department_slug = `+arg(f.Department))
	}
	if f.Topic != "" {
		conds = append(conds, `p.topic = `+arg(f.Topic))
	}
	if validPetitionStage(f.Stage) {
		conds = append(conds, petitionStageSQL(f.Stage, arg))
	}
	if f.DistrictID > 0 {
		// A petition across several districts is listed under each of them.
		d := arg(f.DistrictID)
		conds = append(conds, `(p.district_id = `+d+` OR EXISTS (SELECT 1 FROM proposal_districts x
			WHERE x.proposal_id = p.id AND x.district_id = `+d+`))`)
	}
	if f.Statewide {
		conds = append(conds, `p.statewide`)
	}
	return ` WHERE ` + strings.Join(conds, ` AND `), args
}

// ListPetitions returns one page of petitions and the platform-wide summary,
// which counts published petitions even on the admin list.
func (s *ParticipationStore) ListPetitions(ctx context.Context, f PetitionFilter) (*PetitionPage, error) {
	if f.Status != "" && !petitionStatuses[f.Status] {
		return nil, ErrInvalidPetitionStatus
	}
	if _, ok := petitionTopic(f.Topic); f.Topic != "" && !ok {
		return nil, ErrInvalidPetitionTopic
	}
	if f.Stage != "" && !validPetitionStage(f.Stage) {
		return nil, ErrInvalidPetitionStage
	}
	if f.PageSize != 24 && f.PageSize != 48 {
		f.PageSize = 12
	}
	f.Page = min(max(f.Page, 1), 100000)
	out := &PetitionPage{Items: []Petition{}, Page: f.Page, PageSize: f.PageSize}
	f.Mine = f.Mine && f.ViewerID != "" // the handler asks for a sign-in first

	if err := s.pool.QueryRow(ctx, `SELECT count(*), COALESCE(sum(p.upvotes),0),
		count(*) FILTER (WHERE `+petitionDisplayStatusSQL+` = 'response_requested'),
		count(*) FILTER (WHERE `+petitionDisplayStatusSQL+` = 'replied'),
		count(*) FILTER (WHERE `+petitionDisplayStatusSQL+` IN ('replied','accepted','implemented','declined')),
		count(*) FILTER (WHERE p.milestone_level > 0),
		(SELECT count(*) FROM (SELECT p2.district_id FROM proposals p2
			WHERE p2.visibility = 'published' AND p2.district_id IS NOT NULL
			UNION SELECT x.district_id FROM proposal_districts x
			JOIN proposals p3 ON p3.id = x.proposal_id AND p3.visibility = 'published') d)
		FROM proposals p WHERE p.visibility = 'published'`).Scan(
		&out.Summary.Petitions, &out.Summary.Signatures, &out.Summary.ResponseRequested, &out.Summary.Replied,
		&out.Summary.Answered, &out.Summary.ReachedGoal, &out.Summary.Districts); err != nil {
		return nil, err
	}

	where, args := petitionWhere(f)
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM proposals p`+where, args...).Scan(&out.Total); err != nil {
		return nil, err
	}

	order := ` ORDER BY p.upvotes DESC, p.created_at DESC, p.id DESC`
	switch f.Sort {
	case "new":
		order = ` ORDER BY p.created_at DESC, p.id DESC`
	case "near":
		// Smallest gap to the next milestone first; petitions with none left, or
		// closed for signing, go last.
		args = append(args, s.milestones.levels(true), s.milestones.levels(false))
		order = fmt.Sprintf(` ORDER BY (CASE WHEN %s IN ('gathering','response_requested','replied','accepted') THEN
			(SELECT min(m.level) FROM unnest(CASE WHEN p.statewide THEN $%d::int[] ELSE $%d::int[] END)
			 WITH ORDINALITY AS m(level, n) WHERE m.n > p.milestone_level AND m.level > p.upvotes) - p.upvotes
			END) ASC NULLS LAST, p.created_at DESC, p.id DESC`, petitionDisplayStatusSQL, len(args)-1, len(args))
	}
	args = append(args, f.PageSize, (f.Page-1)*f.PageSize)
	rows, err := s.pool.Query(ctx, petitionSelect+where+order+
		fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := []int{}
	for rows.Next() {
		r, err := s.scanPetition(rows, f.ViewerID)
		if err != nil {
			return nil, err
		}
		// The reason a post is hidden is for its author (and admins) only.
		if !r.Mine && !f.Admin {
			r.HiddenReason, r.ReviewReasons = "", nil
		}
		out.Items = append(out.Items, r.Petition)
		ids = append(ids, r.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	signed, err := s.signedSet(ctx, f.ViewerID, ids)
	if err != nil {
		return nil, err
	}
	for i := range out.Items {
		out.Items[i].Signed = signed[out.Items[i].ID]
	}
	if f.Admin {
		var held int
		if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM proposals p WHERE `+petitionHeldSQL).Scan(&held); err != nil {
			return nil, err
		}
		out.Held = &held
		flags, err := s.openFlagCounts(ctx, ids)
		if err != nil {
			return nil, err
		}
		for i := range out.Items {
			n := flags[out.Items[i].ID]
			out.Items[i].OpenFlags = &n
		}
		var linked int
		if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM proposals p WHERE `+petitionLinksToReviewSQL).Scan(&linked); err != nil {
			return nil, err
		}
		out.LinksToReview = &linked
		proposed, err := s.proposedLinkCounts(ctx, ids)
		if err != nil {
			return nil, err
		}
		for i := range out.Items {
			n := proposed[out.Items[i].ID]
			out.Items[i].ProposedLinks = &n
		}
	}
	return out, nil
}

// openFlagCounts is the number of unresolved content reports per petition.
func (s *ParticipationStore) openFlagCounts(ctx context.Context, ids []int) (map[int]int, error) {
	out := map[int]int{}
	if len(ids) == 0 {
		return out, nil
	}
	targets := make([]string, len(ids))
	for i, id := range ids {
		targets[i] = strconv.Itoa(id)
	}
	rows, err := s.pool.Query(ctx, `SELECT target_id::int, count(*) FROM content_flags
		WHERE target_type = 'proposal' AND status = 'open' AND target_id = ANY($1) GROUP BY target_id`, targets)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, n int
		if err := rows.Scan(&id, &n); err != nil {
			return nil, err
		}
		out[id] = n
	}
	return out, rows.Err()
}

// GetPetition returns one petition. A hidden one exists only for its author and
// admins; a merged one is just a pointer to where its signatures went.
func (s *ParticipationStore) GetPetition(ctx context.Context, id int, viewerID string, admin bool) (*Petition, error) {
	r, err := s.scanPetition(s.pool.QueryRow(ctx, petitionSelect+` WHERE p.id = $1`, id), viewerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if r.visibility == "hidden" && !r.Mine && !admin {
		return nil, ErrNotFound
	}
	if !r.Mine && !admin {
		r.HiddenReason, r.ReviewReasons = "", nil
	}
	if r.visibility == "merged" {
		r.Title, r.Body, r.Area, r.Response = "", "", "", ""
	}
	signed, err := s.signedSet(ctx, viewerID, []int{id})
	if err != nil {
		return nil, err
	}
	r.Signed = signed[id]
	return &r.Petition, nil
}

// ---- Signing ----

// PetitionSignResult is what changes when someone signs or withdraws.
type PetitionSignResult struct {
	ID             int           `json:"id"`
	SignatureCount int           `json:"signatureCount"`
	Signed         bool          `json:"signed"`
	DisplayStatus  string        `json:"displayStatus"`
	NextMilestone  *int          `json:"nextMilestone"`
	Goal           *PetitionGoal `json:"goal"`
	// MilestoneReached is true only for the signature that crossed a new level.
	MilestoneReached bool `json:"milestoneReached"`
}

// SetSignature signs or withdraws; repeating either changes nothing.
func (s *ParticipationStore) SetSignature(ctx context.Context, id int, userID string, signed bool) (*PetitionSignResult, error) {
	return s.writeSignature(ctx, id, userID, func(bool) bool { return signed })
}

// writeSignature applies want(currently signed) under a lock on the petition,
// so concurrent signers are counted one at a time and a milestone is crossed
// exactly once. A new signature over the account's quota is refused with a
// PetitionQuotaError (petition_quota.go). Locks: the petition row, then the
// account.
func (s *ParticipationStore) writeSignature(ctx context.Context, id int, userID string, want func(has bool) bool) (*PetitionSignResult, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var (
		visibility, status, response string
		authorID                     *string
		statewide                    bool
		level                        int
		milestoneAt                  *time.Time
	)
	err = tx.QueryRow(ctx, `SELECT visibility, status, response, author_user_id::text, statewide, milestone_level, milestone_at
		FROM proposals WHERE id = $1 FOR UPDATE`, id).Scan(&visibility, &status, &response, &authorID, &statewide, &level, &milestoneAt)
	if errors.Is(err, pgx.ErrNoRows) || visibility == "hidden" {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if !petitionSigningOpen(petitionDisplayStatus(visibility, status, response, milestoneAt)) {
		return nil, ErrPetitionClosed
	}

	var has bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM proposal_votes WHERE proposal_id=$1 AND user_id=$2)`, id, userID).Scan(&has); err != nil {
		return nil, err
	}
	signed := want(has)
	// Only a new signature counts against the account's quota: a repeat adds
	// nothing, withdrawing is never blocked, and an author re-signing their
	// own petition is not support from someone else.
	if signed && !has && (authorID == nil || *authorID != userID) {
		if err := s.checkSignQuota(ctx, tx, userID); err != nil {
			return nil, err
		}
	}
	switch {
	case signed && !has:
		_, err = tx.Exec(ctx, `INSERT INTO proposal_votes (proposal_id, user_id) VALUES ($1,$2) ON CONFLICT DO NOTHING`, id, userID)
	case !signed && has:
		_, err = tx.Exec(ctx, `DELETE FROM proposal_votes WHERE proposal_id=$1 AND user_id=$2`, id, userID)
	}
	if err != nil {
		return nil, err
	}
	// Recounted rather than incremented: it also repairs counts left high when a
	// deleted account's votes cascaded away.
	var count int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM proposal_votes WHERE proposal_id = $1`, id).Scan(&count); err != nil {
		return nil, err
	}

	reached := level
	if signed && !has {
		reached = max(level, s.milestones.reached(statewide, count))
	}
	// updated_at feeds the sitemap, so only a milestone moves it, not a signature.
	if reached > level {
		err = tx.QueryRow(ctx, `UPDATE proposals SET upvotes = $2, milestone_level = $3,
			milestone_at = COALESCE(milestone_at, now()), updated_at = now()
			WHERE id = $1 RETURNING milestone_at`, id, count, reached).Scan(&milestoneAt)
	} else {
		_, err = tx.Exec(ctx, `UPDATE proposals SET upvotes = $2 WHERE id = $1`, id, count)
	}
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	if reached > level {
		s.notifyMilestone(ctx, id)
	}
	next := s.milestones.next(statewide, reached, count)
	return &PetitionSignResult{
		ID: id, SignatureCount: count, Signed: signed,
		DisplayStatus:    petitionDisplayStatus(visibility, status, response, milestoneAt),
		NextMilestone:    next,
		Goal:             petitionGoal(next, count),
		MilestoneReached: reached > level,
	}, nil
}
