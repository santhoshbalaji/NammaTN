package store

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"nammatn/backend/internal/xsocial"
)

var (
	ErrXBadHandle       = errors.New("an X handle has 1–15 letters, numbers or underscores")
	ErrXBadSuggestion   = errors.New("choose the office this handle belongs to")
	ErrXTooManyReports  = errors.New("thanks — you've sent a lot of suggestions today; please try again tomorrow")
	ErrXUnknownTag      = errors.New("that account isn't one of the tags suggested for this report")
	ErrXDuplicateReport = errors.New("you've already sent this suggestion")
)

// tagsFor returns the handles NammaTN suggests for a stage (supporters get the
// current stage's tags), for comparing against what a citizen actually used.
func (s *SocialStore) tagsFor(ctx context.Context, i xIssue, stage string) ([]XRecipient, error) {
	rec, err := s.recipients(ctx, i)
	if err != nil {
		return nil, err
	}
	if stage == xsocial.StageSupporter || !xsocial.ValidStage(stage) {
		posts, _, err := s.timeline(ctx, i.ID, "", false)
		if err != nil {
			return nil, err
		}
		due, _, _, _ := s.plan(i, posts)
		stage = due
		if stage == "" {
			stage = xsocial.StageInitial
		}
	}
	return rec.forStage(stage), nil
}

func handlesOf(rs []XRecipient) []string {
	out := make([]string, 0, len(rs))
	for _, r := range rs {
		out = append(out, r.Handle)
	}
	return out
}

func cleanHandles(in []string, max int) ([]string, error) {
	seen := map[string]bool{}
	out := []string{}
	for _, h := range in {
		h = strings.TrimPrefix(strings.TrimSpace(h), "@")
		if h == "" {
			continue
		}
		if !xsocial.HandlePattern.MatchString(h) {
			return nil, ErrXBadHandle
		}
		if !seen[strings.ToLower(h)] {
			seen[strings.ToLower(h)] = true
			out = append(out, h)
		}
		if len(out) == max {
			break
		}
	}
	return out, nil
}

func (s *SocialStore) saveTagEdit(ctx context.Context, issueID int, user, stage, origin string, suggested, used []string) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO x_tag_edits(issue_id,user_id,stage,origin,suggested,used) VALUES($1,NULLIF($2,'')::uuid,$3,$4,$5,$6)
	  ON CONFLICT (issue_id, COALESCE(user_id,'00000000-0000-0000-0000-000000000000'::uuid), stage, origin)
	  DO UPDATE SET suggested=EXCLUDED.suggested, used=EXCLUDED.used, created_at=now()`, issueID, user, stage, origin, suggested, used)
	return err
}

// RecordTagEdit stores the tags a citizen chose in the composer when they
// pressed Post. The suggested side is recomputed server-side, never trusted.
func (s *SocialStore) RecordTagEdit(ctx context.Context, issueID int, user, stage string, used []string) error {
	i, err := s.issue(ctx, issueID)
	if err != nil {
		return err
	}
	if !i.eligible() {
		return ErrXIneligible
	}
	if user != i.Reporter || !xsocial.ValidStage(stage) {
		stage = xsocial.StageSupporter
	}
	used, err = cleanHandles(used, 10)
	if err != nil {
		return err
	}
	tags, err := s.tagsFor(ctx, i, stage)
	if err != nil {
		return err
	}
	return s.saveTagEdit(ctx, issueID, user, stage, "composer", handlesOf(tags), used)
}

type XHandleSuggestionInput struct {
	Kind          string `json:"kind"` // missing | wrong
	OfficeRole    string `json:"officeRole"`
	OfficeLabel   string `json:"officeLabel"`
	Handle        string `json:"handle"`
	CurrentHandle string `json:"currentHandle"`
	SourceURL     string `json:"sourceUrl"`
	Note          string `json:"note"`
}

// SuggestHandle records a citizen's report of a missing office handle or a
// wrong suggested tag, with the issue's jurisdiction for admin review.
func (s *SocialStore) SuggestHandle(ctx context.Context, issueID int, user string, in XHandleSuggestionInput) error {
	i, err := s.issue(ctx, issueID)
	if err != nil {
		return err
	}
	if !i.Public {
		return ErrXIneligible
	}
	in.Handle = strings.TrimPrefix(strings.TrimSpace(in.Handle), "@")
	in.CurrentHandle = strings.TrimPrefix(strings.TrimSpace(in.CurrentHandle), "@")
	in.OfficeLabel = strings.TrimSpace(in.OfficeLabel)
	in.SourceURL = strings.TrimSpace(in.SourceURL)
	in.Note = truncateText(strings.TrimSpace(in.Note), 500)
	if in.Handle != "" && !xsocial.HandlePattern.MatchString(in.Handle) {
		return ErrXBadHandle
	}
	if in.SourceURL != "" {
		if u, e := url.Parse(in.SourceURL); e != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || len(in.SourceURL) > 500 {
			return fmt.Errorf("the source must be a web link")
		}
	}
	rec, err := s.recipients(ctx, i)
	if err != nil {
		return err
	}
	switch in.Kind {
	case "missing":
		if in.Handle == "" {
			return ErrXBadHandle
		}
		found := false
		for _, m := range rec.Missing {
			if m.Role == in.OfficeRole && strings.EqualFold(m.Label, in.OfficeLabel) {
				found = true
			}
		}
		if !found {
			// "Someone else we should tag": free label, bounded.
			if in.OfficeRole != "other" || in.OfficeLabel == "" || len([]rune(in.OfficeLabel)) > 120 {
				return ErrXBadSuggestion
			}
		}
	case "wrong":
		found := false
		for _, r := range rec.all() {
			if strings.EqualFold(r.Handle, in.CurrentHandle) {
				found = true
				in.OfficeRole, in.OfficeLabel = r.Role, r.Label
			}
		}
		if !found {
			return ErrXUnknownTag
		}
		if strings.EqualFold(in.Handle, in.CurrentHandle) {
			in.Handle = ""
		}
	default:
		return ErrXBadSuggestion
	}
	var today int
	if err = s.pool.QueryRow(ctx, `SELECT count(*) FROM x_handle_suggestions WHERE user_id=$1::uuid AND created_at>now()-interval '24 hours'`, user).Scan(&today); err != nil {
		return err
	}
	if today >= 30 {
		return ErrXTooManyReports
	}
	var dist, lb, ac any
	if i.DistrictID > 0 {
		dist = i.DistrictID
	}
	if i.LocalBodyID > 0 {
		lb = i.LocalBodyID
	}
	if i.ACNumber > 0 {
		ac = i.ACNumber
	}
	tag, err := s.pool.Exec(ctx, `INSERT INTO x_handle_suggestions(issue_id,user_id,kind,office_role,office_label,handle,current_handle,source_url,note,department_slug,district_id,local_body_id,ac_number)
	  VALUES($1,$2::uuid,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13) ON CONFLICT DO NOTHING`,
		issueID, user, in.Kind, in.OfficeRole, in.OfficeLabel, in.Handle, in.CurrentHandle, in.SourceURL, in.Note, i.DepartmentSlug, dist, lb, ac)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrXDuplicateReport
	}
	return nil
}

// ── Admin: feedback summary ───────────────────────────────────────────────

type XFeedbackReport struct {
	IDs           []int     `json:"ids"`
	Kind          string    `json:"kind"`
	OfficeRole    string    `json:"officeRole"`
	OfficeLabel   string    `json:"officeLabel"`
	Handle        string    `json:"handle"`
	CurrentHandle string    `json:"currentHandle"`
	Reports       int       `json:"reports"`
	Users         int       `json:"users"`
	Issues        []int     `json:"issues"`
	SourceURLs    []string  `json:"sourceUrls"`
	Notes         []string  `json:"notes"`
	Status        string    `json:"status"`
	LastAt        time.Time `json:"lastAt"`
	KnownAs       string    `json:"knownAs,omitempty"`
}

type XFeedbackTag struct {
	Handle    string   `json:"handle"`
	Times     int      `json:"times"`
	Users     int      `json:"users"`
	Suggested int      `json:"suggested,omitempty"` // removals: how often it was suggested
	Issues    []int    `json:"issues"`
	Areas     []string `json:"areas"`
	KnownAs   string   `json:"knownAs,omitempty"`
}

type XFeedback struct {
	Reports []XFeedbackReport `json:"reports"`
	Added   []XFeedbackTag    `json:"added"`
	Removed []XFeedbackTag    `json:"removed"`
}

// knownAsSQL labels a handle already present in either directory.
const knownAsSQL = `CASE WHEN COALESCE(%[1]s,'')='' THEN '' ELSE COALESCE(
  (SELECT name||' ('||status||')' FROM x_official_handles o WHERE o.handle<>'' AND lower(o.handle)=lower(%[1]s) LIMIT 1),
  (SELECT (data->>'name')||' ('||(data->>'verificationStatus')||')' FROM social_x_agencies a WHERE COALESCE(a.data->>'handle','')<>'' AND lower(a.data->>'handle')=lower(%[1]s) LIMIT 1),'') END`

func (s *SocialStore) Feedback(ctx context.Context, status string) (XFeedback, error) {
	out := XFeedback{Reports: []XFeedbackReport{}, Added: []XFeedbackTag{}, Removed: []XFeedbackTag{}}
	if status != "accepted" && status != "rejected" {
		status = "new"
	}
	rows, err := s.pool.Query(ctx, `SELECT g.*, `+fmt.Sprintf(knownAsSQL, "g.handle")+` FROM (
	  SELECT array_agg(id ORDER BY id) ids, kind, office_role, office_label, max(handle) handle, max(current_handle) cur, count(*) n, count(DISTINCT user_id) users,
	         (array_agg(DISTINCT issue_id) FILTER (WHERE issue_id IS NOT NULL))[1:8] issues,
	         COALESCE((array_agg(DISTINCT source_url) FILTER (WHERE source_url<>''))[1:5], '{}') srcs,
	         COALESCE((array_agg(note ORDER BY created_at DESC) FILTER (WHERE note<>''))[1:5], '{}') notes,
	         max(created_at) last_at
	  FROM x_handle_suggestions WHERE status=$1
	  GROUP BY kind, office_role, office_label, lower(handle), lower(current_handle)) g
	  ORDER BY g.users DESC, g.last_at DESC LIMIT 300`, status)
	if err != nil {
		return out, err
	}
	for rows.Next() {
		r := XFeedbackReport{Status: status}
		if err := rows.Scan(&r.IDs, &r.Kind, &r.OfficeRole, &r.OfficeLabel, &r.Handle, &r.CurrentHandle, &r.Reports, &r.Users, &r.Issues, &r.SourceURLs, &r.Notes, &r.LastAt, &r.KnownAs); err != nil {
			rows.Close()
			return out, err
		}
		if r.Issues == nil {
			r.Issues = []int{}
		}
		out.Reports = append(out.Reports, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return out, err
	}
	// One row per issue/user/stage; a linked post overrides the composer.
	const latest = `WITH e AS (SELECT DISTINCT ON (issue_id, user_id, stage) * FROM x_tag_edits ORDER BY issue_id, user_id, stage, (origin='post') DESC, created_at DESC)`
	area := `COALESCE(NULLIF(lb.name,''), d.name, '')`
	scan := func(q string) ([]XFeedbackTag, error) {
		rows, err := s.pool.Query(ctx, q)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		res := []XFeedbackTag{}
		for rows.Next() {
			var t XFeedbackTag
			if err := rows.Scan(&t.Handle, &t.Times, &t.Users, &t.Suggested, &t.Issues, &t.Areas, &t.KnownAs); err != nil {
				return nil, err
			}
			if t.Areas == nil {
				t.Areas = []string{}
			}
			res = append(res, t)
		}
		return res, rows.Err()
	}
	out.Added, err = scan(latest + `SELECT g.*, ` + fmt.Sprintf(knownAsSQL, "g.handle") + ` FROM (
	  SELECT min(u) handle, count(*) times, count(DISTINCT e.user_id) users, 0 sug, (array_agg(DISTINCT e.issue_id))[1:8] issues,
	         COALESCE((array_agg(DISTINCT ` + area + `) FILTER (WHERE ` + area + `<>''))[1:5], '{}') areas
	  FROM e CROSS JOIN LATERAL unnest(e.used) u
	  JOIN issues i ON i.id=e.issue_id LEFT JOIN local_bodies lb ON lb.id=i.local_body_id LEFT JOIN districts d ON d.id=i.district_id
	  WHERE NOT EXISTS (SELECT 1 FROM unnest(e.suggested) sg WHERE lower(sg)=lower(u))
	  GROUP BY lower(u)) g ORDER BY g.users DESC, g.times DESC LIMIT 200`)
	if err != nil {
		return out, err
	}
	const dropped = `NOT EXISTS (SELECT 1 FROM unnest(e.used) u WHERE lower(u)=lower(sg))`
	out.Removed, err = scan(latest + `SELECT g.*, ` + fmt.Sprintf(knownAsSQL, "g.handle") + ` FROM (
	  SELECT min(sg) handle, count(*) FILTER (WHERE ` + dropped + `) times, count(DISTINCT e.user_id) FILTER (WHERE ` + dropped + `) users,
	         count(*) sug, (array_agg(DISTINCT e.issue_id) FILTER (WHERE ` + dropped + `))[1:8] issues,
	         COALESCE((array_agg(DISTINCT ` + area + `) FILTER (WHERE ` + area + `<>'' AND ` + dropped + `))[1:5], '{}') areas
	  FROM e CROSS JOIN LATERAL unnest(e.suggested) sg
	  JOIN issues i ON i.id=e.issue_id LEFT JOIN local_bodies lb ON lb.id=i.local_body_id LEFT JOIN districts d ON d.id=i.district_id
	  GROUP BY lower(sg)) g WHERE g.times > 0 ORDER BY g.times DESC LIMIT 200`)
	if out.Removed != nil {
		for k := range out.Removed {
			if out.Removed[k].Issues == nil {
				out.Removed[k].Issues = []int{}
			}
		}
	}
	return out, err
}

type XFeedbackReview struct {
	IDs              []int  `json:"ids"`
	Status           string `json:"status"` // accepted | rejected | new
	Note             string `json:"note"`
	ApplyAsCandidate bool   `json:"applyAsCandidate"`
}

// ReviewFeedback marks reports reviewed. Accepting a missing MLA / minister /
// CM's Office handle can fill that office's unresolved record as a *candidate*
// (never verified, never overwriting an existing handle).
func (s *SocialStore) ReviewFeedback(ctx context.Context, in XFeedbackReview, admin string) (applied bool, err error) {
	if len(in.IDs) == 0 || len(in.IDs) > 500 {
		return false, fmt.Errorf("select reports to review")
	}
	switch in.Status {
	case "accepted", "rejected", "new":
	default:
		return false, fmt.Errorf("choose accept or reject")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `UPDATE x_handle_suggestions SET status=$2, review_note=$3, reviewed_by=NULLIF($4,'')::uuid, reviewed_at=now() WHERE id=ANY($1)`,
		in.IDs, in.Status, truncateText(strings.TrimSpace(in.Note), 500), admin); err != nil {
		return false, err
	}
	if in.Status == "accepted" && in.ApplyAsCandidate {
		var role, label, handle string
		var ac *int
		var users int
		err = tx.QueryRow(ctx, `SELECT min(office_role), min(office_label), min(handle), min(ac_number), count(DISTINCT user_id) FROM x_handle_suggestions
		  WHERE id=ANY($1) AND kind='missing' AND handle<>'' HAVING count(DISTINCT lower(handle))=1 AND count(DISTINCT office_label)=1`, in.IDs).Scan(&role, &label, &handle, &ac, &users)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return false, err
		}
		if err == nil {
			note := fmt.Sprintf(" Handle suggested by %d citizen(s) via NammaTN feedback; accepted as candidate %s — verify before promoting.", users, time.Now().Format("2006-01-02"))
			var res interface{ RowsAffected() int64 }
			switch {
			case role == "mla" && ac != nil:
				res, err = tx.Exec(ctx, `UPDATE x_official_handles SET handle=$2,status='candidate',notes=notes||$3,admin_edited=true,updated_by=NULLIF($4,'')::uuid,updated_at=now()
				  WHERE kind='mla' AND ac_number=$1 AND status='unresolved' AND handle=''`, *ac, handle, note, admin)
			case role == "minister":
				res, err = tx.Exec(ctx, `UPDATE x_official_handles SET handle=$2,status='candidate',notes=notes||$3,admin_edited=true,updated_by=NULLIF($4,'')::uuid,updated_at=now()
				  WHERE kind IN ('minister','chief_minister') AND lower(name)=lower($1) AND status='unresolved' AND handle=''`, strings.TrimPrefix(label, "Minister "), handle, note, admin)
			case role == "cm_office":
				res, err = tx.Exec(ctx, `UPDATE x_official_handles SET handle=$1,status='candidate',notes=notes||$2,admin_edited=true,updated_by=NULLIF($3,'')::uuid,updated_at=now()
				  WHERE kind='cm_office' AND status='unresolved' AND handle=''`, handle, note, admin)
			}
			if err != nil {
				return false, err
			}
			applied = res != nil && res.RowsAffected() > 0
		}
	}
	return applied, tx.Commit(ctx)
}
