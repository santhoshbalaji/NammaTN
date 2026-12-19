package store

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"nammatn/backend/internal/deptdata"
	"nammatn/backend/internal/xsocial"
)

//go:embed social_schema.sql
var socialSchema string

var (
	ErrSocialConflict    = errors.New("this record changed; reload it before continuing")
	ErrXIneligible       = errors.New("this report can't be shared on X: only public, non-confidential reports without open moderation flags or disputes can be")
	ErrXDuplicate        = errors.New("this X post is already linked to a report")
	ErrXUnrelated        = errors.New("this post doesn't link to this report; post it with the report link so people can follow it")
	ErrXNotOfficial      = errors.New("only replies from a known official X account can be recorded as a response")
	ErrXNoThread         = errors.New("post this report on X first; official responses attach to its posts")
	ErrXForbidden        = errors.New("only the person who added this post, or an administrator, can remove it")
	ErrXWrongAuthor      = errors.New("the link's account doesn't match the post's author")
	ErrXStageUnavailable = errors.New("that stage isn't open for this report yet")
	ErrXCardInvalid      = errors.New("the share image must be an image you uploaded to NammaTN")
	ErrXCardForbidden    = errors.New("only the person who reported this issue can set its share image")
)

// Escalation schedule (days since the report was filed).
var xStageDays = []struct {
	Stage string
	Days  int
}{
	{xsocial.StageInitial, 0},
	{xsocial.StageFollowup, 7},
	{xsocial.StageEscalationMinister, 14},
	{xsocial.StageEscalationCM, 30},
}

// PostFetcher is the oEmbed client (swappable in tests).
type PostFetcher interface {
	Fetch(ctx context.Context, id string) (xsocial.PostInfo, error)
	ReferencesIssue(ctx context.Context, p xsocial.PostInfo, base string, issueID int) bool
}

type SocialStore struct {
	pool   *pgxpool.Pool
	base   string
	posts  PostFetcher
	notify *NotificationStore
	now    func() time.Time
	// mediaURL maps an upload key to its public URL (nil when storage is off).
	mediaURL func(key string) string
}

// SetMediaURL enables share-card registration against our own media bucket.
func (s *SocialStore) SetMediaURL(fn func(key string) string) { s.mediaURL = fn }

func NewSocialStore(pool *pgxpool.Pool, publicBase string, posts PostFetcher, notify *NotificationStore) *SocialStore {
	if publicBase == "" {
		publicBase = "https://nammatn.in"
	}
	return &SocialStore{pool: pool, base: strings.TrimRight(publicBase, "/"), posts: posts, notify: notify, now: time.Now}
}

func (s *SocialStore) PublicBase() string { return s.base }

func (s *SocialStore) EnsureSchema(ctx context.Context) error {
	if _, err := s.pool.Exec(ctx, socialSchema); err != nil {
		return err
	}
	_, err := s.pool.Exec(ctx, socialDirectorySchema)
	return err
}

// ── Issue context ──────────────────────────────────────────────────────────

type xIssue struct {
	ID                                        int
	Title, Category, DepartmentSlug, DeptName string
	DistrictName, LocalBodyName, ACName       string
	Reporter, FixStatus, ReportStatus         string
	DistrictID, LocalBodyID, ACNumber         int
	Public, Confidential, Flagged             bool
	// Petition asks one office for a statewide or district change: it tags one
	// institution — the department's own account, else a body reporting directly
	// to the Government of Tamil Nadu — and never a Union body or the Governor.
	Petition  bool
	CreatedAt time.Time
	FixedAt   *time.Time
}

func (i xIssue) eligible() bool {
	return i.Public && !i.Confidential && !SensitiveCategory(i.Category) && !i.Flagged && i.ReportStatus != "disputed"
}
func (i xIssue) resolved() bool { return i.FixStatus == "verified" }
func (i xIssue) place() string {
	parts := []string{}
	for _, p := range []string{i.LocalBodyName, i.DistrictName} {
		if p != "" && (len(parts) == 0 || !strings.EqualFold(parts[len(parts)-1], p)) {
			parts = append(parts, p)
		}
	}
	return strings.Join(parts, ", ")
}

func (s *SocialStore) issue(ctx context.Context, id int) (xIssue, error) {
	var i xIssue
	err := s.pool.QueryRow(ctx, `
	  SELECT i.id, i.title, COALESCE(c.slug,''), COALESCE(i.department_slug,''), COALESCE(dep.name,''),
	         COALESCE(d.name,''), COALESCE(lb.name,''), COALESCE(ac.name,''),
	         COALESCE(i.reporter_user_id::text,''), i.fix_status, i.report_status,
	         COALESCE(i.district_id,0), COALESCE(i.local_body_id,0), COALESCE(ac.ac_number,0),
	         i.is_public, COALESCE(c.confidential,false),
	         EXISTS(SELECT 1 FROM content_flags f WHERE f.target_type='issue' AND f.target_id=i.id::text AND f.status='open'),
	         i.created_at, i.fixed_at
	  FROM issues i
	  LEFT JOIN issue_categories c ON c.id=i.category_id
	  LEFT JOIN departments dep ON dep.slug=i.department_slug
	  LEFT JOIN districts d ON d.id=i.district_id
	  LEFT JOIN local_bodies lb ON lb.id=i.local_body_id
	  LEFT JOIN assembly_constituencies ac ON ac.id=i.ac_id
	  WHERE i.id=$1`, id).Scan(&i.ID, &i.Title, &i.Category, &i.DepartmentSlug, &i.DeptName,
		&i.DistrictName, &i.LocalBodyName, &i.ACName, &i.Reporter, &i.FixStatus, &i.ReportStatus,
		&i.DistrictID, &i.LocalBodyID, &i.ACNumber, &i.Public, &i.Confidential, &i.Flagged, &i.CreatedAt, &i.FixedAt)
	return i, err
}

// ── Recipients ─────────────────────────────────────────────────────────────

// XRecipient is a suggested tag. Only primary-source verified handles are
// tagged; offices without one are listed so citizens see who *should* answer.
type XRecipient struct {
	Role      string `json:"role"` // institution | district | mla | minister | chief_minister | cm_office
	Label     string `json:"label"`
	Handle    string `json:"handle,omitempty"`
	SourceURL string `json:"sourceUrl,omitempty"`
}

type xRecipients struct {
	Institutions []XRecipient // most specific first
	District     *XRecipient
	MLA          *XRecipient
	Ministers    []XRecipient
	CMOffice     *XRecipient
	Missing      []XRecipient // offices with no verified handle
}

func (s *SocialStore) recipients(ctx context.Context, i xIssue) (xRecipients, error) {
	// Missing is sent to clients as-is, so it must encode as [] (never null).
	r := xRecipients{Missing: []XRecipient{}}
	if i.DepartmentSlug != "" {
		limit := 2
		if i.Petition {
			limit = 1
		}
		rows, err := s.pool.Query(ctx, `
		  SELECT h.handle, h.label, h.source_url FROM social_x_handles h
		  LEFT JOIN social_x_agencies a ON a.id = h.agency_id
		  WHERE h.active AND h.department_slug=$1
		    AND (h.district_id IS NULL OR h.district_id=$2) AND (h.local_body_id IS NULL OR h.local_body_id=$3)
		    AND (cardinality(h.category_slugs)=0 OR $4=ANY(h.category_slugs))
		    AND (NOT $5 OR (COALESCE(a.data->>'kind','') NOT IN ('ministry','constitutional_body')
		      AND COALESCE(a.data->>'governmentLevel','') <> 'union'))
		  ORDER BY ($5 AND COALESCE(a.data->>'kind','')='department') DESC,
		    ($5 AND COALESCE(a.data->>'parentName','')='Government of Tamil Nadu') DESC,
		    (h.local_body_id IS NOT NULL) DESC, (h.district_id IS NOT NULL) DESC, (cardinality(h.category_slugs)>0) DESC, h.id`,
			i.DepartmentSlug, i.DistrictID, i.LocalBodyID, i.Category, i.Petition)
		if err != nil {
			return r, err
		}
		seen := map[string]bool{}
		for rows.Next() {
			var x XRecipient
			if err := rows.Scan(&x.Handle, &x.Label, &x.SourceURL); err != nil {
				rows.Close()
				return r, err
			}
			if seen[strings.ToLower(x.Handle)] || len(r.Institutions) == limit {
				continue
			}
			seen[strings.ToLower(x.Handle)] = true
			x.Role = "institution"
			r.Institutions = append(r.Institutions, x)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return r, err
		}
	}
	if len(r.Institutions) == 0 {
		label := i.DeptName
		if label == "" {
			label = "Responsible department"
		}
		r.Missing = append(r.Missing, XRecipient{Role: "institution", Label: label})
	}
	if i.DistrictID > 0 {
		var x XRecipient
		err := s.pool.QueryRow(ctx, `
		  SELECT data->>'handle', data->>'name', COALESCE(data->'sourceUrls'->>0,'') FROM social_x_agencies
		  WHERE data->>'kind'='district' AND (data->>'districtId')::int=$1 AND data->>'verificationStatus'='verified'
		    AND COALESCE((data->>'active')::bool,true) AND COALESCE(data->>'handle','')<>'' ORDER BY id LIMIT 1`, i.DistrictID).Scan(&x.Handle, &x.Label, &x.SourceURL)
		switch {
		case err == nil:
			x.Role = "district"
			r.District = &x
		case errors.Is(err, pgx.ErrNoRows):
			if i.DistrictName != "" {
				r.Missing = append(r.Missing, XRecipient{Role: "district", Label: "District Collector, " + i.DistrictName})
			}
		default:
			return r, err
		}
	}
	official := func(kinds []string, name string, ac int) (*XRecipient, error) {
		var x XRecipient
		var src []string
		err := s.pool.QueryRow(ctx, `
		  SELECT handle, name, ARRAY(SELECT jsonb_array_elements_text(source_urls)) FROM x_official_handles
		  WHERE active AND status='verified' AND kind = ANY($1)
		    AND ($2='' OR lower(name)=lower($2)) AND ($3=0 OR ac_number=$3)
		  ORDER BY id LIMIT 1`, kinds, name, ac).Scan(&x.Handle, &x.Label, &src)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		if len(src) > 0 {
			x.SourceURL = src[0]
		}
		return &x, nil
	}
	// A vacant seat has no MLA to tag (or to ask citizens to find a handle for);
	// a former member's account must not be tagged as the seat's MLA.
	vacant := false
	if i.ACNumber > 0 {
		if err := s.pool.QueryRow(ctx, `SELECT lower(COALESCE(mla_name,''))='vacant' FROM assembly_constituencies WHERE ac_number=$1`, i.ACNumber).Scan(&vacant); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return r, err
		}
	}
	if i.ACNumber > 0 && !vacant {
		// A minister or the CM is also their constituency's MLA.
		x, err := official([]string{"mla", "minister", "chief_minister"}, "", i.ACNumber)
		if err != nil {
			return r, err
		}
		if x != nil {
			x.Role = "mla"
			x.Label = "MLA, " + i.ACName + " (" + x.Label + ")"
			r.MLA = x
		} else {
			r.Missing = append(r.Missing, XRecipient{Role: "mla", Label: "MLA, " + i.ACName})
		}
	}
	for _, name := range ministersForDepartment(i.DepartmentSlug) {
		x, err := official([]string{"minister", "chief_minister"}, name, 0)
		if err != nil {
			return r, err
		}
		if x != nil {
			x.Role = "minister"
			r.Ministers = append(r.Ministers, *x)
		} else {
			r.Missing = append(r.Missing, XRecipient{Role: "minister", Label: "Minister " + name})
		}
		if len(r.Ministers) == 2 {
			break
		}
	}
	x, err := official([]string{"cm_office"}, "", 0)
	if err != nil {
		return r, err
	}
	if x != nil {
		x.Role = "cm_office"
		r.CMOffice = x
	} else {
		r.Missing = append(r.Missing, XRecipient{Role: "cm_office", Label: "Chief Minister's Office"})
	}
	return r, nil
}

// ministersForDepartment inverts the canonical portfolio map so a department
// resolves to every minister the government directory lists for it.
func ministersForDepartment(slug string) []string {
	if slug == "" {
		return nil
	}
	out := []string{}
	for _, m := range deptdata.Ministers() {
		for _, d := range publicMinisterDepartmentSlugs(m.Name) {
			if d == slug {
				out = append(out, m.Name)
				break
			}
		}
	}
	return out
}

// forStage picks the tags for one stage, escalating up the chain. The order
// is the order they appear in the post.
func (r xRecipients) forStage(stage string) []XRecipient {
	out := []XRecipient{}
	add := func(xs ...*XRecipient) {
		for _, x := range xs {
			if x != nil && len(out) < xsocial.MaxMentions {
				out = append(out, *x)
			}
		}
	}
	inst := func(n int) {
		for k := 0; k < len(r.Institutions) && k < n; k++ {
			add(&r.Institutions[k])
		}
	}
	mins := func() {
		for k := range r.Ministers {
			add(&r.Ministers[k])
		}
	}
	switch stage {
	case xsocial.StageEscalationMinister:
		mins()
		add(r.District)
		inst(1)
		add(r.MLA)
	case xsocial.StageEscalationCM:
		add(r.CMOffice)
		mins()
		inst(1)
		add(r.MLA)
	default: // initial, followup, resolution, supporter
		inst(2)
		add(r.MLA)
	}
	seen := map[string]bool{}
	dedup := out[:0]
	for _, x := range out {
		if !seen[strings.ToLower(x.Handle)] {
			seen[strings.ToLower(x.Handle)] = true
			dedup = append(dedup, x)
		}
	}
	return dedup
}

func (r xRecipients) all() []XRecipient {
	out := append([]XRecipient{}, r.Institutions...)
	for _, x := range []*XRecipient{r.District, r.MLA, r.CMOffice} {
		if x != nil {
			out = append(out, *x)
		}
	}
	return append(out, r.Ministers...)
}

// ── Timeline ───────────────────────────────────────────────────────────────

type XPost struct {
	ID           int       `json:"id"`
	PostID       string    `json:"postId"`
	URL          string    `json:"url"`
	Stage        string    `json:"stage"`
	AuthorHandle string    `json:"authorHandle"`
	AuthorName   string    `json:"authorName"`
	Text         string    `json:"text"`
	Mentions     []string  `json:"mentions"`
	ByReporter   bool      `json:"byReporter"`
	Official     bool      `json:"official"`
	OfficialRole string    `json:"officialLabel,omitempty"`
	RecordedAt   time.Time `json:"recordedAt"`
	CanRemove    bool      `json:"canRemove"`
	recordedBy   string
}

type XStage struct {
	Stage  string    `json:"stage"`
	Days   int       `json:"days"`
	DueAt  time.Time `json:"dueAt"`
	Posted bool      `json:"posted"`
}

type XDraft struct {
	xsocial.Draft
	Recipients []XRecipient `json:"recipients"`
}

type XTracker struct {
	IssueID    int          `json:"issueId"`
	Eligible   bool         `json:"eligible"`
	Resolved   bool         `json:"resolved"`
	AgeDays    int          `json:"ageDays"`
	IsReporter bool         `json:"isReporter"`
	DueStage   string       `json:"dueStage,omitempty"`
	NextStage  *XStage      `json:"nextStage,omitempty"`
	Stages     []XStage     `json:"stages"`
	Draft      *XDraft      `json:"draft,omitempty"`
	Missing    []XRecipient `json:"missing"`
	// Authorities lists every verified official X account for this report
	// (institutions, district, MLA, ministers, CM's Office), whatever the
	// stage or eligibility, so the page can show them beside each office.
	Authorities []XRecipient `json:"authorities"`
	Posts       []XPost      `json:"posts"`
	Responses   []XPost      `json:"responses"`
	Hashtag     string       `json:"hashtag"`
	// CardStage is the stage the uploaded share card was rendered for ("" = none).
	CardStage string `json:"cardStage,omitempty"`
	CardURL   string `json:"cardUrl,omitempty"`
}

func (s *SocialStore) timeline(ctx context.Context, issueID int, viewer string, admin bool) ([]XPost, []XPost, error) {
	load := func(q string, official bool) ([]XPost, error) {
		rows, err := s.pool.Query(ctx, q, issueID)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		out := []XPost{}
		for rows.Next() {
			var p XPost
			if official {
				err = rows.Scan(&p.ID, &p.PostID, &p.AuthorHandle, &p.AuthorName, &p.Text, &p.Official, &p.OfficialRole, &p.recordedBy, &p.RecordedAt)
				p.Stage = "response"
			} else {
				err = rows.Scan(&p.ID, &p.PostID, &p.Stage, &p.AuthorHandle, &p.AuthorName, &p.Text, &p.Mentions, &p.ByReporter, &p.recordedBy, &p.RecordedAt)
			}
			if err != nil {
				return nil, err
			}
			p.URL = "https://x.com/" + p.AuthorHandle + "/status/" + p.PostID
			if p.Mentions == nil {
				p.Mentions = []string{}
			}
			p.CanRemove = admin || (viewer != "" && viewer == p.recordedBy)
			out = append(out, p)
		}
		return out, rows.Err()
	}
	posts, err := load(`SELECT id,post_id,stage,author_handle,author_name,text,mentions,by_reporter,COALESCE(recorded_by::text,''),recorded_at
	  FROM issue_x_posts WHERE issue_id=$1 AND removed_at IS NULL ORDER BY recorded_at, id`, false)
	if err != nil {
		return nil, nil, err
	}
	responses, err := load(`SELECT id,post_id,author_handle,author_name,text,official,official_label,COALESCE(recorded_by::text,''),recorded_at
	  FROM issue_x_responses WHERE issue_id=$1 AND removed_at IS NULL ORDER BY recorded_at, id`, true)
	return posts, responses, err
}

func (s *SocialStore) plan(i xIssue, posts []XPost) (due string, next *XStage, stages []XStage, age int) {
	now := s.now()
	age = int(math.Floor(now.Sub(i.CreatedAt).Hours() / 24))
	if age < 0 {
		age = 0
	}
	posted := map[string]bool{}
	for _, p := range posts {
		posted[p.Stage] = true
	}
	for _, st := range xStageDays {
		stages = append(stages, XStage{Stage: st.Stage, Days: st.Days, DueAt: i.CreatedAt.Add(time.Duration(st.Days) * 24 * time.Hour), Posted: posted[st.Stage]})
	}
	if i.resolved() {
		if len(posts) > 0 && !posted[xsocial.StageResolution] {
			due = xsocial.StageResolution
		}
		return
	}
	if !posted[xsocial.StageInitial] {
		due = xsocial.StageInitial
	} else {
		// The highest stage whose day has arrived; earlier missed stages are skipped.
		for k := len(xStageDays) - 1; k > 0; k-- {
			if age >= xStageDays[k].Days {
				if !posted[xStageDays[k].Stage] {
					due = xStageDays[k].Stage
				}
				break
			}
		}
	}
	for k := range stages {
		if !stages[k].Posted && stages[k].Stage != due && stages[k].DueAt.After(now) {
			n := stages[k]
			next = &n
			break
		}
	}
	return
}

// threadRoot is the post follow-ups reply under: the reporter's first
// initial post, else the earliest initial post.
func threadRoot(posts []XPost) string {
	root := ""
	for _, p := range posts {
		if p.Stage != xsocial.StageInitial {
			continue
		}
		if p.ByReporter {
			return p.PostID
		}
		if root == "" {
			root = p.PostID
		}
	}
	return root
}

func (s *SocialStore) Tracker(ctx context.Context, issueID int, viewer string, admin bool, lang string) (XTracker, error) {
	i, err := s.issue(ctx, issueID)
	if err != nil {
		return XTracker{}, err
	}
	t := XTracker{IssueID: i.ID, Eligible: i.eligible(), Resolved: i.resolved(), IsReporter: viewer != "" && viewer == i.Reporter, Hashtag: "NammaTN", Missing: []XRecipient{}, Authorities: []XRecipient{}}
	if !i.Public && !t.IsReporter && !admin {
		return XTracker{}, pgx.ErrNoRows
	}
	t.Posts, t.Responses, err = s.timeline(ctx, issueID, viewer, admin)
	if err != nil {
		return t, err
	}
	t.DueStage, t.NextStage, t.Stages, t.AgeDays = s.plan(i, t.Posts)
	if err = s.pool.QueryRow(ctx, `SELECT stage, image_url FROM issue_x_cards WHERE issue_id=$1`, issueID).Scan(&t.CardStage, &t.CardURL); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return t, err
	}
	rec, err := s.recipients(ctx, i)
	if err != nil {
		return t, err
	}
	t.Authorities = rec.all()
	if !t.Eligible {
		return t, nil
	}
	t.Missing = rec.Missing
	stage := t.DueStage
	if !t.IsReporter {
		// Others amplify the current stage's recipients as supporters.
		stage = xsocial.StageSupporter
	}
	tagStage := t.DueStage
	if tagStage == "" {
		tagStage = xsocial.StageInitial
		if i.resolved() {
			tagStage = xsocial.StageResolution
		}
	}
	if stage == "" {
		return t, nil
	}
	tags := rec.forStage(tagStage)
	handles := make([]string, 0, len(tags))
	for _, x := range tags {
		handles = append(handles, x.Handle)
	}
	reply := ""
	if stage != xsocial.StageInitial && stage != xsocial.StageSupporter {
		reply = threadRoot(t.Posts)
	}
	days := t.AgeDays
	if i.resolved() && i.FixedAt != nil {
		days = int(math.Max(0, math.Floor(i.FixedAt.Sub(i.CreatedAt).Hours()/24)))
	}
	d, err := xsocial.ComposeDraft(xsocial.DraftInput{Base: s.base, IssueID: i.ID, Stage: stage, CardStage: tagStage, Lang: lang, Title: i.Title, Place: i.place(), Days: days, Mentions: handles, InReplyTo: reply})
	if err != nil {
		return t, err
	}
	t.Draft = &XDraft{Draft: d, Recipients: tags}
	return t, nil
}

// ── Petitions ──────────────────────────────────────────────────────────────

// PetitionX is what a petition's page needs to post it on X. NammaTN never
// posts; nothing about the post is recorded.
type PetitionX struct {
	Eligible bool    `json:"eligible"`
	Draft    *XDraft `json:"draft"` // nil unless eligible
	// Recipients are the accounts tagged in the draft; Missing are the offices
	// that have no verified one.
	Recipients []XRecipient `json:"recipients"`
	Missing    []XRecipient `json:"missing"`
}

// PetitionDraft builds the post for a petition as GetPetition returned it, so
// only masked text reaches it. It is offered once the petition reached a NammaTN
// community goal, and like an issue's it is withheld while a report on it is
// open.
func (s *SocialStore) PetitionDraft(ctx context.Context, p *Petition, lang string) (PetitionX, error) {
	out := PetitionX{Recipients: []XRecipient{}, Missing: []XRecipient{}}
	if !petitionSigningOpen(p.DisplayStatus) {
		return out, nil
	}
	var level int
	var flagged bool
	if err := s.pool.QueryRow(ctx, `SELECT p.milestone_level,
		EXISTS(SELECT 1 FROM content_flags f WHERE f.target_type='proposal' AND f.target_id=p.id::text AND f.status='open')
		FROM proposals p WHERE p.id=$1`, p.ID).Scan(&level, &flagged); err != nil {
		return out, err
	}
	if level < 1 || flagged {
		return out, nil
	}

	// No category or constituency: general department handles only, and no MLA.
	i := xIssue{DepartmentSlug: p.DepartmentSlug, DeptName: p.DepartmentName, Petition: true}
	district := p.DistrictName
	if lang == "ta" && p.DistrictNameLocal != "" {
		district = p.DistrictNameLocal
	}
	if p.Statewide || p.DistrictID == nil {
		district = ""
	} else {
		i.DistrictID, i.DistrictName = *p.DistrictID, p.DistrictName
	}
	rec, err := s.recipients(ctx, i)
	if err != nil {
		return out, err
	}
	out.Recipients = rec.forPetition(level)
	for _, m := range rec.Missing {
		// A petition without a department has no office to find a handle for.
		if m.Role != "institution" || p.DepartmentSlug != "" {
			out.Missing = append(out.Missing, m)
		}
	}
	handles := make([]string, 0, len(out.Recipients))
	for _, x := range out.Recipients {
		handles = append(handles, x.Handle)
	}
	place := xIssue{DistrictName: district}
	if !p.Statewide {
		place.LocalBodyName = p.Area
	}
	d, err := xsocial.ComposePetitionDraft(xsocial.PetitionInput{
		Base: s.base, ID: p.ID, Lang: lang, Title: p.Title, Place: place.place(),
		Signatures: p.SignatureCount, Mentions: handles,
	})
	if err != nil {
		return out, err
	}
	out.Eligible = true
	out.Draft = &XDraft{Draft: d, Recipients: out.Recipients}
	return out, nil
}

// forPetition picks a petition's tags. The first milestone asks the ministers,
// the department and the district; later ones put the CM's Office first. The
// CM's Office is also the fallback when there is nobody else to ask.
func (r xRecipients) forPetition(level int) []XRecipient {
	out := []XRecipient{}
	seen := map[string]bool{}
	add := func(x *XRecipient) {
		if x != nil && len(out) < xsocial.MaxMentions && !seen[strings.ToLower(x.Handle)] {
			seen[strings.ToLower(x.Handle)] = true
			out = append(out, *x)
		}
	}
	if level > 1 {
		add(r.CMOffice)
	}
	for k := range r.Ministers {
		add(&r.Ministers[k])
	}
	for k := range min(len(r.Institutions), 2) {
		add(&r.Institutions[k])
	}
	add(r.District)
	if len(out) == 0 {
		add(r.CMOffice)
	}
	return out
}

// ── Recording ──────────────────────────────────────────────────────────────

var mentionPattern = regexp.MustCompile(`@([A-Za-z0-9_]{1,15})`)

func extractMentions(text string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, m := range mentionPattern.FindAllStringSubmatch(text, -1) {
		if !seen[strings.ToLower(m[1])] {
			seen[strings.ToLower(m[1])] = true
			out = append(out, m[1])
		}
	}
	return out
}

func (s *SocialStore) fetch(ctx context.Context, rawURL string) (xsocial.PostInfo, error) {
	urlHandle, id, err := xsocial.ParsePostURL(rawURL)
	if err != nil {
		return xsocial.PostInfo{}, err
	}
	p, err := s.posts.Fetch(ctx, id)
	if err != nil {
		return p, err
	}
	if urlHandle != "" && !strings.EqualFold(urlHandle, p.AuthorHandle) {
		return p, ErrXWrongAuthor
	}
	return p, nil
}

// RecordPost links a citizen's X post to the issue after confirming through
// oEmbed that it is public and links to this report.
func (s *SocialStore) RecordPost(ctx context.Context, issueID int, user, rawURL, stage string) (XPost, error) {
	i, err := s.issue(ctx, issueID)
	if err != nil {
		return XPost{}, err
	}
	if !i.eligible() {
		return XPost{}, ErrXIneligible
	}
	byReporter := user == i.Reporter
	if !byReporter {
		stage = xsocial.StageSupporter
	} else if !xsocial.ValidStage(stage) || stage == xsocial.StageSupporter {
		stage = xsocial.StageInitial
	}
	if stage == xsocial.StageResolution && !i.resolved() {
		return XPost{}, ErrXStageUnavailable
	}
	p, err := s.fetch(ctx, rawURL)
	if err != nil {
		return XPost{}, err
	}
	if !s.posts.ReferencesIssue(ctx, p, s.base, issueID) {
		return XPost{}, ErrXUnrelated
	}
	out := XPost{PostID: p.ID, Stage: stage, AuthorHandle: p.AuthorHandle, AuthorName: p.AuthorName, Text: p.Text, Mentions: extractMentions(p.Text), ByReporter: byReporter, CanRemove: true}
	err = s.pool.QueryRow(ctx, `INSERT INTO issue_x_posts(issue_id,post_id,stage,author_handle,author_name,text,mentions,by_reporter,recorded_by)
	  VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9::uuid) ON CONFLICT (post_id) DO NOTHING RETURNING id, recorded_at`,
		issueID, p.ID, stage, p.AuthorHandle, p.AuthorName, p.Text, out.Mentions, byReporter, user).Scan(&out.ID, &out.RecordedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return XPost{}, ErrXDuplicate
	}
	if err != nil {
		return XPost{}, err
	}
	out.URL = "https://x.com/" + out.AuthorHandle + "/status/" + out.PostID
	// What we suggested vs what the citizen actually tagged (authoritative,
	// includes edits made inside X's composer) — studied by admins.
	if tags, e := s.tagsFor(ctx, i, stage); e == nil {
		used, _ := cleanHandles(out.Mentions, 10)
		if e = s.saveTagEdit(ctx, issueID, user, stage, "post", handlesOf(tags), used); e != nil {
			log.Printf("x tag edit: %v", e)
		}
	}
	return out, nil
}

// officialFor matches an author against every known verified account: the
// issue's own recipients first (most relevant label), then the directories.
func (s *SocialStore) officialFor(ctx context.Context, i xIssue, handle string) (string, error) {
	rec, err := s.recipients(ctx, i)
	if err != nil {
		return "", err
	}
	for _, x := range rec.all() {
		if strings.EqualFold(x.Handle, handle) {
			return x.Label, nil
		}
	}
	var label string
	err = s.pool.QueryRow(ctx, `
	  SELECT label FROM (
	    SELECT name AS label, 1 AS o FROM x_official_handles WHERE active AND status IN ('verified','candidate') AND lower(handle)=lower($1)
	    UNION ALL
	    SELECT data->>'name', 2 FROM social_x_agencies WHERE COALESCE((data->>'active')::bool,true)
	      AND data->>'verificationStatus' IN ('verified','candidate') AND lower(data->>'handle')=lower($1)
	  ) m ORDER BY o LIMIT 1`, handle).Scan(&label)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return label, err
}

func (s *SocialStore) RecordResponse(ctx context.Context, issueID int, user, rawURL string) (XPost, error) {
	i, err := s.issue(ctx, issueID)
	if err != nil {
		return XPost{}, err
	}
	if !i.eligible() {
		return XPost{}, ErrXIneligible
	}
	var hasThread bool
	if err = s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM issue_x_posts WHERE issue_id=$1 AND removed_at IS NULL)`, issueID).Scan(&hasThread); err != nil {
		return XPost{}, err
	}
	if !hasThread {
		return XPost{}, ErrXNoThread
	}
	p, err := s.fetch(ctx, rawURL)
	if err != nil {
		return XPost{}, err
	}
	label, err := s.officialFor(ctx, i, p.AuthorHandle)
	if err != nil {
		return XPost{}, err
	}
	if label == "" {
		return XPost{}, ErrXNotOfficial
	}
	out := XPost{PostID: p.ID, Stage: "response", AuthorHandle: p.AuthorHandle, AuthorName: p.AuthorName, Text: p.Text, Mentions: []string{}, Official: true, OfficialRole: label, CanRemove: true}
	err = s.pool.QueryRow(ctx, `INSERT INTO issue_x_responses(issue_id,post_id,author_handle,author_name,text,official,official_label,recorded_by)
	  VALUES($1,$2,$3,$4,$5,true,$6,$7::uuid) ON CONFLICT (post_id) DO NOTHING RETURNING id, recorded_at`,
		issueID, p.ID, p.AuthorHandle, p.AuthorName, p.Text, label, user).Scan(&out.ID, &out.RecordedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return XPost{}, ErrXDuplicate
	}
	if err != nil {
		return XPost{}, err
	}
	out.URL = "https://x.com/" + out.AuthorHandle + "/status/" + out.PostID
	if s.notify != nil && i.Reporter != "" {
		if e := s.notify.Emit(ctx, NotifyInput{RecipientID: i.Reporter, ActorID: user, Type: "x_official_response", IssueID: i.ID,
			Title: "An official responded on X", Body: label + " replied about “" + i.Title + "”.",
			TitleTa: "X-இல் ஒரு அதிகாரி பதிலளித்தார்", BodyTa: "“" + i.Title + "” குறித்து " + label + " பதிலளித்துள்ளார்."}); e != nil {
			log.Printf("x response notification: %v", e)
		}
	}
	return out, nil
}

// Remove hides a recorded post or response (kind "posts" | "responses").
func (s *SocialStore) Remove(ctx context.Context, issueID int, kind string, id int, user string, admin bool, reason string) error {
	table := "issue_x_posts"
	if kind == "responses" {
		table = "issue_x_responses"
	}
	var owner string
	err := s.pool.QueryRow(ctx, `SELECT COALESCE(recorded_by::text,'') FROM `+table+` WHERE id=$1 AND issue_id=$2 AND removed_at IS NULL`, id, issueID).Scan(&owner)
	if err != nil {
		return err
	}
	if !admin && owner != user {
		return ErrXForbidden
	}
	if reason = strings.TrimSpace(reason); reason == "" {
		reason = "removed by the contributor"
		if admin && owner != user {
			reason = "removed by moderation"
		}
	}
	_, err = s.pool.Exec(ctx, `UPDATE `+table+` SET removed_at=now(), removed_reason=$2 WHERE id=$1`, id, truncateText(reason, 300))
	return err
}

func truncateText(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n])
	}
	return s
}

// ── Escalation reminders ───────────────────────────────────────────────────

// RunReminders nudges reporters when the next escalation stage (or the
// resolution post) comes due on an issue they've already posted on X.
func (s *SocialStore) RunReminders(ctx context.Context) {
	if s.notify == nil {
		return
	}
	tick := time.NewTicker(time.Hour)
	defer tick.Stop()
	for {
		if n, err := s.SendReminders(ctx); err != nil && ctx.Err() == nil {
			log.Printf("x reminders: %v", err)
		} else if n > 0 {
			log.Printf("x reminders: sent %d", n)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func (s *SocialStore) SendReminders(ctx context.Context) (int, error) {
	rows, err := s.pool.Query(ctx, `
	  SELECT DISTINCT p.issue_id FROM issue_x_posts p JOIN issues i ON i.id=p.issue_id
	  WHERE p.removed_at IS NULL AND p.by_reporter AND i.reporter_user_id IS NOT NULL AND i.is_public
	    AND (i.fix_status<>'verified' OR i.fixed_at > now()-interval '30 days')
	  ORDER BY p.issue_id LIMIT 2000`)
	if err != nil {
		return 0, err
	}
	ids := []int{}
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return 0, err
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	sent := 0
	for _, id := range ids {
		if ctx.Err() != nil {
			return sent, ctx.Err()
		}
		i, err := s.issue(ctx, id)
		if err != nil || !i.eligible() || i.Reporter == "" {
			continue
		}
		posts, _, err := s.timeline(ctx, id, "", false)
		if err != nil {
			return sent, err
		}
		due, _, _, age := s.plan(i, posts)
		if due == "" || due == xsocial.StageInitial {
			continue
		}
		tag, err := s.pool.Exec(ctx, `INSERT INTO issue_x_reminders(issue_id,stage) VALUES($1,$2) ON CONFLICT DO NOTHING`, id, due)
		if err != nil {
			return sent, err
		}
		if tag.RowsAffected() == 0 {
			continue
		}
		title, body := reminderCopy(due, age, i.Title)
		titleTa, bodyTa := reminderCopyTa(due, age, i.Title)
		if err := s.notify.Emit(ctx, NotifyInput{RecipientID: i.Reporter, Type: "x_escalation_due", IssueID: id, Title: title, Body: body, TitleTa: titleTa, BodyTa: bodyTa}); err != nil {
			log.Printf("x reminder %d: %v", id, err)
			continue
		}
		sent++
	}
	return sent, nil
}

func reminderCopy(stage string, age int, title string) (string, string) {
	switch stage {
	case xsocial.StageResolution:
		return "Resolved — share it on X", "“" + title + "” is resolved. Close the loop on X and thank the officials who acted."
	case xsocial.StageFollowup:
		return fmt.Sprintf("Day %d: post a follow-up on X", age), "“" + title + "” is still unresolved. A follow-up on your X thread keeps the officials accountable."
	case xsocial.StageEscalationMinister:
		return fmt.Sprintf("Day %d: escalate to the minister on X", age), "“" + title + "” is still unresolved. Escalate to the department minister and district administration."
	default:
		return fmt.Sprintf("Day %d: escalate to the CM's office on X", age), "“" + title + "” is still unresolved after a month. Escalate it to the Chief Minister's Office."
	}
}

// reminderCopyTa is the Tamil counterpart of reminderCopy (same stages).
func reminderCopyTa(stage string, age int, title string) (string, string) {
	switch stage {
	case xsocial.StageResolution:
		return "தீர்க்கப்பட்டது — X-இல் பகிருங்கள்", "“" + title + "” தீர்க்கப்பட்டது. X-இல் தகவலைப் பகிர்ந்து, நடவடிக்கை எடுத்த அதிகாரிகளுக்கு நன்றி தெரிவியுங்கள்."
	case xsocial.StageFollowup:
		return fmt.Sprintf("நாள் %d: X-இல் தொடர் பதிவு இடுங்கள்", age), "“" + title + "” இன்னும் தீர்க்கப்படவில்லை. உங்கள் X பதிவில் ஒரு தொடர் பதிவு அதிகாரிகளைப் பொறுப்பேற்க வைக்கும்."
	case xsocial.StageEscalationMinister:
		return fmt.Sprintf("நாள் %d: X-இல் அமைச்சரிடம் முறையிடுங்கள்", age), "“" + title + "” இன்னும் தீர்க்கப்படவில்லை. துறை அமைச்சர் மற்றும் மாவட்ட நிர்வாகத்திடம் முறையிடுங்கள்."
	default:
		return fmt.Sprintf("நாள் %d: X-இல் முதலமைச்சர் அலுவலகத்திடம் முறையிடுங்கள்", age), "“" + title + "” ஒரு மாதமாகியும் தீர்க்கப்படவில்லை. முதலமைச்சரின் அலுவலகத்திடம் முறையிடுங்கள்."
	}
}

// ── Official handles (CMO, CM, ministers, MLAs) ────────────────────────────

type XOfficialHandle struct {
	ID         int       `json:"id"`
	Kind       string    `json:"kind"`
	Name       string    `json:"name"`
	ACNumber   int       `json:"acNumber"`
	Party      string    `json:"party"`
	Handle     string    `json:"handle"`
	Status     string    `json:"status"`
	SourceURLs []string  `json:"sourceUrls"`
	Evidence   string    `json:"evidence"`
	Notes      string    `json:"notes"`
	Active     bool      `json:"active"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

func (s *SocialStore) OfficialHandles(ctx context.Context) ([]XOfficialHandle, error) {
	rows, err := s.pool.Query(ctx, `SELECT id,kind,name,COALESCE(ac_number,0),party,handle,status,
	  ARRAY(SELECT jsonb_array_elements_text(source_urls)),evidence,notes,active,updated_at
	  FROM x_official_handles ORDER BY array_position(ARRAY['cm_office','chief_minister','minister','mla'],kind), ac_number NULLS FIRST, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []XOfficialHandle{}
	for rows.Next() {
		var h XOfficialHandle
		if err := rows.Scan(&h.ID, &h.Kind, &h.Name, &h.ACNumber, &h.Party, &h.Handle, &h.Status, &h.SourceURLs, &h.Evidence, &h.Notes, &h.Active, &h.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

func validateOfficialHandle(h *XOfficialHandle) error {
	h.Name = strings.TrimSpace(h.Name)
	h.Handle = strings.TrimPrefix(strings.TrimSpace(h.Handle), "@")
	switch h.Kind {
	case "cm_office", "chief_minister", "minister", "mla":
	default:
		return fmt.Errorf("choose CM's office, Chief Minister, minister or MLA")
	}
	if h.Name == "" || len(h.Name) > 160 {
		return fmt.Errorf("a name is required")
	}
	if h.Kind == "mla" && (h.ACNumber < 1 || h.ACNumber > 234) {
		return fmt.Errorf("an MLA needs an assembly constituency number from 1 to 234")
	}
	if h.Handle != "" && !xsocial.HandlePattern.MatchString(h.Handle) {
		return fmt.Errorf("an X handle has 1–15 letters, numbers or underscores")
	}
	clean := []string{}
	for _, u := range h.SourceURLs {
		if u = strings.TrimSpace(u); u != "" {
			if !validSocialHTTPS(u) {
				return fmt.Errorf("evidence links must be HTTPS URLs")
			}
			clean = append(clean, u)
		}
	}
	h.SourceURLs = clean
	h.Evidence = strings.TrimSpace(h.Evidence)
	switch h.Status {
	case "unresolved":
		if h.Handle != "" {
			return fmt.Errorf("use candidate or verified when a handle is entered")
		}
	case "candidate":
		if h.Handle == "" {
			return fmt.Errorf("a candidate needs a handle; use unresolved when it is unknown")
		}
	case "verified":
		if h.Handle == "" || len(h.SourceURLs) == 0 || h.Evidence == "" {
			return fmt.Errorf("a verified handle needs a primary-source link and an evidence note")
		}
	default:
		return fmt.Errorf("select a verification status")
	}
	return nil
}

func (s *SocialStore) SaveOfficialHandle(ctx context.Context, h XOfficialHandle, admin string) (XOfficialHandle, error) {
	if err := validateOfficialHandle(&h); err != nil {
		return h, err
	}
	var ac any
	if h.ACNumber > 0 {
		ac = h.ACNumber
	}
	urls := h.SourceURLs
	var err error
	if h.ID == 0 {
		err = s.pool.QueryRow(ctx, `INSERT INTO x_official_handles(kind,name,ac_number,party,handle,status,source_urls,evidence,notes,active,admin_edited,updated_by)
		  VALUES($1,$2,$3,$4,$5,$6,to_jsonb($7::text[]),$8,$9,$10,true,NULLIF($11,'')::uuid) RETURNING id,updated_at`,
			h.Kind, h.Name, ac, h.Party, h.Handle, h.Status, urls, h.Evidence, h.Notes, h.Active, admin).Scan(&h.ID, &h.UpdatedAt)
	} else {
		err = s.pool.QueryRow(ctx, `UPDATE x_official_handles SET kind=$2,name=$3,ac_number=$4,party=$5,handle=$6,status=$7,source_urls=to_jsonb($8::text[]),
		  evidence=$9,notes=$10,active=$11,admin_edited=true,updated_by=NULLIF($12,'')::uuid,updated_at=now() WHERE id=$1 RETURNING updated_at`,
			h.ID, h.Kind, h.Name, ac, h.Party, h.Handle, h.Status, urls, h.Evidence, h.Notes, h.Active, admin).Scan(&h.UpdatedAt)
	}
	if err != nil && strings.Contains(err.Error(), "x_official_handles_office") {
		return h, fmt.Errorf("this office already has a record")
	}
	return h, err
}

// SeedOfficialHandles imports researched records without overwriting rows an
// administrator has edited. Unchanged research rows are skipped by hash.
func (s *SocialStore) SeedOfficialHandles(ctx context.Context, records []XOfficialHandle) (int, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(748271902)`); err != nil {
		return 0, err
	}
	sort.SliceStable(records, func(a, b int) bool { return records[a].Kind < records[b].Kind })
	n := 0
	for _, r := range records {
		r.Active = true
		if err := validateOfficialHandle(&r); err != nil {
			log.Printf("x official seed skipped %q: %v", r.Name, err)
			continue
		}
		hash := fmt.Sprintf("%s|%d|%s|%s|%s|%v|%s", r.Kind, r.ACNumber, r.Name, r.Handle, r.Status, r.SourceURLs, r.Evidence)
		var ac any
		if r.ACNumber > 0 {
			ac = r.ACNumber
		}
		tag, err := tx.Exec(ctx, `INSERT INTO x_official_handles(kind,name,ac_number,party,handle,status,source_urls,evidence,notes,seed_hash)
		  VALUES($1,$2,$3,$4,$5,$6,to_jsonb($7::text[]),$8,$9,md5($10))
		  ON CONFLICT (kind, (COALESCE(ac_number,0)), (lower(name))) DO UPDATE SET party=EXCLUDED.party,handle=EXCLUDED.handle,status=EXCLUDED.status,
		    source_urls=EXCLUDED.source_urls,evidence=EXCLUDED.evidence,notes=EXCLUDED.notes,seed_hash=EXCLUDED.seed_hash,updated_at=now()
		  WHERE NOT x_official_handles.admin_edited AND x_official_handles.seed_hash<>EXCLUDED.seed_hash`,
			r.Kind, r.Name, ac, r.Party, r.Handle, r.Status, r.SourceURLs, r.Evidence, r.Notes, hash)
		if err != nil {
			return n, err
		}
		n += int(tag.RowsAffected())
	}
	return n, tx.Commit(ctx)
}

// SocialHandle is one routable projection row (directory agency × department).
type SocialHandle struct {
	ID             int    `json:"id"`
	Handle         string `json:"handle"`
	Label          string `json:"label"`
	DepartmentSlug string `json:"departmentSlug"`
	DistrictID     int    `json:"districtId"`
	LocalBodyID    int    `json:"localBodyId"`
	SourceURL      string `json:"sourceUrl"`
	Active         bool   `json:"active"`
}

func (s *SocialStore) Handles(ctx context.Context) ([]SocialHandle, error) {
	rows, err := s.pool.Query(ctx, `SELECT id,handle,label,department_slug,COALESCE(district_id,0),COALESCE(local_body_id,0),source_url,active FROM social_x_handles ORDER BY label,id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []SocialHandle{}
	for rows.Next() {
		var h SocialHandle
		if err := rows.Scan(&h.ID, &h.Handle, &h.Label, &h.DepartmentSlug, &h.DistrictID, &h.LocalBodyID, &h.SourceURL, &h.Active); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

// ShareCard is the public Open Graph data behind the short /i/{id} link.
// Private, sensitive or flagged reports get a generic card (Found=false).
type ShareCard struct {
	Found       bool
	Title       string
	Description string
	Image       string
	Place       string
	Branded     bool // Image is the NammaTN share card, not the raw report photo
}

func (s *SocialStore) ShareCard(ctx context.Context, id int) (ShareCard, error) {
	i, err := s.issue(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ShareCard{}, nil
	}
	if err != nil {
		return ShareCard{}, err
	}
	if !i.eligible() {
		return ShareCard{}, nil
	}
	c := ShareCard{Found: true, Title: i.Title, Place: i.place()}
	err = s.pool.QueryRow(ctx, `SELECT COALESCE(description,''), COALESCE(photo_url,'') FROM issues WHERE id=$1`, id).Scan(&c.Description, &c.Image)
	if err != nil {
		return ShareCard{}, err
	}
	var card string
	if err = s.pool.QueryRow(ctx, `SELECT image_url FROM issue_x_cards WHERE issue_id=$1`, id).Scan(&card); err == nil && strings.HasPrefix(card, "https://") {
		c.Image, c.Branded = card, true
	} else if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return ShareCard{}, err
	}
	if !strings.HasPrefix(c.Image, "https://") {
		c.Image = ""
	}
	return c, nil
}

//go:embed data/x-official-handles.json
var officialHandleSeed []byte

// SeedResearchedOfficialHandles imports the bundled, source-evidenced research
// (CM's office, CM, ministers, MLAs). Admin edits always win.
func (s *SocialStore) SeedResearchedOfficialHandles(ctx context.Context) (int, error) {
	var seed struct {
		CheckedOn string            `json:"checkedOn"`
		Records   []XOfficialHandle `json:"records"`
	}
	if err := json.Unmarshal(officialHandleSeed, &seed); err != nil {
		return 0, fmt.Errorf("official handle seed: %w", err)
	}
	if len(seed.Records) == 0 {
		return 0, nil
	}
	for k := range seed.Records {
		if seed.Records[k].Notes == "" && seed.CheckedOn != "" {
			seed.Records[k].Notes = "Researched " + seed.CheckedOn + "."
		}
	}
	return s.SeedOfficialHandles(ctx, seed.Records)
}

var cardKeyPattern = regexp.MustCompile(`^[0-9a-f]{32}\.(png|jpg|webp)$`)

// SetCard registers the reporter's freshly uploaded share card for the issue.
// The URL must be the reporter's own upload in our media bucket.
func (s *SocialStore) SetCard(ctx context.Context, issueID int, user string, admin bool, rawURL, stage string) error {
	if s.mediaURL == nil {
		return ErrXCardInvalid
	}
	i, err := s.issue(ctx, issueID)
	if err != nil {
		return err
	}
	if !i.eligible() {
		return ErrXIneligible
	}
	if user != i.Reporter && !admin {
		return ErrXCardForbidden
	}
	if !xsocial.ValidStage(stage) || stage == xsocial.StageSupporter {
		return ErrXStageUnavailable
	}
	prefix := s.mediaURL("issues/" + user + "/")
	if !strings.HasPrefix(rawURL, prefix) || !cardKeyPattern.MatchString(strings.TrimPrefix(rawURL, prefix)) {
		return ErrXCardInvalid
	}
	_, err = s.pool.Exec(ctx, `INSERT INTO issue_x_cards(issue_id,image_url,stage,updated_by) VALUES($1,$2,$3,$4::uuid)
	  ON CONFLICT (issue_id) DO UPDATE SET image_url=EXCLUDED.image_url, stage=EXCLUDED.stage, updated_by=EXCLUDED.updated_by, updated_at=now()`, issueID, rawURL, stage, user)
	return err
}
