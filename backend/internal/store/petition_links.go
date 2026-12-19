package store

// Official links under a petition (petition_links): a record in NammaTN's
// official data (a hospital, police station, local body, scheme, commitment or
// approved Policy Note table) or a bare official page, with the official
// source that ties it to the petition. The daily review proposes links; an
// admin approves or rejects them, or adds one (approved at once). Only
// approved links of a published petition are public, through
// GET /petitions/{id}/context.
//
// The rules that hold on every path:
//   - official sources only: every source URL is https on a host under
//     .tn.gov.in, .gov.in or .nic.in;
//   - no money: a link whose title, note or resolved label mentions money is
//     refused when it is added or approved, and dropped from public output if
//     one is ever stored; the label is read through a projection that never
//     selects an amount, allocation, description or budget table;
//   - no contacts: no phone, email, address or officer column is read.

import (
	"context"
	"errors"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Link target types.
const (
	LinkHospital      = "hospital"
	LinkPoliceStation = "police_station"
	LinkLocalBody     = "local_body"
	LinkScheme        = "scheme"
	LinkCommitment    = "commitment"
	LinkPolicyTable   = "policy_table"
	LinkSource        = "source" // a bare official page, no record
)

var petitionLinkTargets = map[string]bool{
	LinkHospital: true, LinkPoliceStation: true, LinkLocalBody: true, LinkScheme: true,
	LinkCommitment: true, LinkPolicyTable: true, LinkSource: true,
}

// Link relations: how the record bears on the petition.
var petitionLinkRelations = map[string]bool{
	"serves_area":        true, // a facility or local body that serves the petition's place
	"related_programme":  true, // a scheme, commitment or table on the same ask
	"official_statement": true, // an official page that says something about it
}

// Link statuses and origins.
const (
	LinkProposed = "proposed"
	LinkApproved = "approved"
	LinkRejected = "rejected"

	LinkOriginRule   = "rule" // reserved for an automatic rule; not accepted from the API
	LinkOriginReview = "review"
	LinkOriginAdmin  = "admin"
)

var (
	// ErrPetitionLinkExists: the same link is already on the petition (in any status).
	ErrPetitionLinkExists = errors.New("this link is already on the petition")
)

// linkMoney matches text that talks about money. It is PR6's serialized-JSON
// test (₹, Rs, crore, கோடி, ரூ not inside a Tamil word, ரூபா) together with
// moneyMention (rupees, lakh, INR, Rs and a figure, லட்சம், ரூ.). ரூ is the
// rupee only before a non-Tamil character: inside a word it is a syllable, as
// in கரூர் (Karur) and பேரூராட்சி (town panchayat).
var linkMoney = regexp.MustCompile(`₹|Rs\.?|crore|கோடி|ரூ(?:[^\p{Tamil}]|$)|ரூபா`)

// linkSpending matches titles about spending even without a figure, such as
// a Policy Note table "Budget Allocation under FC-XV". A petition never sits
// next to spending, so such records are not linked at all.
var linkSpending = regexp.MustCompile(`(?i)\b(?:budget|allocations?|expenditure|outlays?|grants?|funds?|funding)\b|ஒதுக்கீடு|செலவின|செலவு|பட்ஜெட்|வரவு`)

// MentionsMoney reports whether a title, note or label talks about money or
// spending.
func MentionsMoney(s string) bool {
	return linkMoney.MatchString(s) || moneyMention.MatchString(s) || linkSpending.MatchString(s)
}

// OfficialSourceURL reports whether u is an https URL on a government host:
// one ending in .tn.gov.in, .gov.in or .nic.in (never a look-alike such as
// gov.in.evil.com), with no user info.
func OfficialSourceURL(u string) bool {
	if len(u) > 1000 || !strings.HasPrefix(u, "https://") {
		return false
	}
	p, err := url.Parse(u)
	if err != nil || p.Scheme != "https" || p.User != nil || p.Opaque != "" {
		return false
	}
	host := strings.ToLower(p.Hostname())
	for _, r := range host {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '.' && r != '-' {
			return false
		}
	}
	if strings.Contains(host, "..") {
		return false
	}
	return strings.HasSuffix(host, ".gov.in") || strings.HasSuffix(host, ".nic.in")
}

// PetitionLinkInput is a link to add (POST /admin/petitions/{id}/links).
type PetitionLinkInput struct {
	TargetType  string `json:"targetType"`
	TargetID    string `json:"targetId"`
	Relation    string `json:"relation"`
	SourceURL   string `json:"sourceUrl"`
	SourceTitle string `json:"sourceTitle"`
	// SourceDate is YYYY-MM-DD, or empty.
	SourceDate string `json:"sourceDate"`
	SourcePage string `json:"sourcePage"`
	Note       string `json:"note"`
	// Origin is "admin" (added in Admin -> Petitions: approved at once) or
	// "review" (proposed by the daily review; an admin decides). Default review.
	Origin string `json:"origin"`
}

// PetitionLink is one stored link, as admins see it.
type PetitionLink struct {
	ID          int64  `json:"id"`
	PetitionID  int    `json:"petitionId"`
	TargetType  string `json:"targetType"`
	TargetID    string `json:"targetId"`
	Relation    string `json:"relation"`
	SourceURL   string `json:"sourceUrl"`
	SourceTitle string `json:"sourceTitle"`
	SourceDate  string `json:"sourceDate,omitempty"`
	SourcePage  string `json:"sourcePage,omitempty"`
	Status      string `json:"status"`
	Origin      string `json:"origin"`
	RuleVersion string `json:"ruleVersion,omitempty"`
	Note        string `json:"note,omitempty"`
	// Label is the record the link points to, as the public would see it;
	// empty with Problem set when it no longer resolves.
	Label      string     `json:"label"`
	Problem    string     `json:"problem,omitempty"`
	ReviewedAt *time.Time `json:"reviewedAt,omitempty"`
	CreatedAt  time.Time  `json:"createdAt"`
}

// validLinkInput checks and normalises a link to add.
func validLinkInput(in *PetitionLinkInput) error {
	in.TargetType = strings.TrimSpace(in.TargetType)
	in.TargetID = strings.TrimSpace(in.TargetID)
	in.Relation = strings.TrimSpace(in.Relation)
	in.SourceURL = strings.TrimSpace(in.SourceURL)
	in.SourceTitle = strings.TrimSpace(in.SourceTitle)
	in.SourceDate = strings.TrimSpace(in.SourceDate)
	in.SourcePage = strings.TrimSpace(in.SourcePage)
	in.Note = strings.TrimSpace(in.Note)
	in.Origin = strings.TrimSpace(in.Origin)
	if in.Origin == "" {
		in.Origin = LinkOriginReview
	}
	switch {
	case !petitionLinkTargets[in.TargetType]:
		return PetitionInputError("targetType must be hospital, police_station, local_body, scheme, commitment, policy_table or source")
	case !petitionLinkRelations[in.Relation]:
		return PetitionInputError("relation must be serves_area, related_programme or official_statement")
	case in.Origin != LinkOriginAdmin && in.Origin != LinkOriginReview:
		return PetitionInputError("origin must be admin or review")
	case !OfficialSourceURL(in.SourceURL):
		return PetitionInputError("sourceUrl must be an https link on a .tn.gov.in, .gov.in or .nic.in site")
	case len([]rune(in.SourceTitle)) > 300, len([]rune(in.SourcePage)) > 40, len([]rune(in.Note)) > 1000:
		return PetitionInputError("sourceTitle is at most 300 characters, sourcePage 40 and note 1,000")
	case MentionsMoney(in.SourceTitle) || MentionsMoney(in.Note) || MentionsMoney(in.SourcePage):
		return PetitionInputError("a link's title, page and note may not mention money")
	}
	if in.SourceDate != "" {
		if _, err := time.Parse("2006-01-02", in.SourceDate); err != nil {
			return PetitionInputError("sourceDate must be YYYY-MM-DD")
		}
	}
	if in.TargetType == LinkSource {
		if in.TargetID != "" {
			return PetitionInputError("a source link has no targetId")
		}
		if in.SourceTitle == "" {
			return PetitionInputError("a source link needs a sourceTitle")
		}
		return nil
	}
	n, err := strconv.Atoi(in.TargetID)
	if err != nil || n <= 0 || n > 1<<31-1 {
		return PetitionInputError("targetId must be the record's id")
	}
	in.TargetID = strconv.Itoa(n)
	return nil
}

// linkRecord is a link's stored fields, enough to resolve and check it.
type linkRecord struct {
	targetType, targetID, relation     string
	sourceURL, sourceTitle, sourcePage string
	note                               string
	sourceDate                         *time.Time
}

// resolveLink reads the record a link points to through a projection that
// never selects money or contacts, and returns the public link. ErrNotFound
// when the record is gone (or a Policy Note table is not approved).
func resolveLink(ctx context.Context, q pgx.Tx, r linkRecord) (PetitionContextLink, error) {
	out := PetitionContextLink{
		Kind: r.targetType, Relation: r.relation, SourceURL: r.sourceURL, SourceTitle: r.sourceTitle, Page: r.sourcePage,
	}
	if r.sourceDate != nil {
		out.AsOf = r.sourceDate.Format("2006-01-02")
	}
	var err error
	switch r.targetType {
	case LinkSource:
		out.Title, out.URL = r.sourceTitle, r.sourceURL
	case LinkHospital:
		var id int
		err = q.QueryRow(ctx, `SELECT h.id, h.name, COALESCE(h.name_local,''), COALESCE(d.name,''), COALESCE(d.name_local,'')
			FROM hospitals h LEFT JOIN districts d ON d.id = h.district_id WHERE h.id = $1::int`, r.targetID).
			Scan(&id, &out.Title, &out.TitleLocal, &out.Place, &out.PlaceLocal)
		out.URL = "/hospitals/" + strconv.Itoa(id)
	case LinkPoliceStation:
		var id int
		err = q.QueryRow(ctx, `SELECT ps.id, ps.name, COALESCE(ps.name_local,''), COALESCE(d.name,''), COALESCE(d.name_local,'')
			FROM police_stations ps LEFT JOIN districts d ON d.id = `+policeDistrictSQL+` WHERE ps.id = $1::int`, r.targetID).
			Scan(&id, &out.Title, &out.TitleLocal, &out.Place, &out.PlaceLocal)
		out.URL = "/police/stations/" + strconv.Itoa(id)
	case LinkLocalBody:
		var kind, slug string
		err = q.QueryRow(ctx, `SELECT lb.name, COALESCE(lb.name_local,''), lb.kind,
				COALESCE(d.name,''), COALESCE(d.name_local,''), COALESCE(`+slugExpr+`,'')
			FROM local_bodies lb LEFT JOIN districts d ON d.id = lb.district_id
			WHERE lb.id = $1::int AND lb.active`, r.targetID).
			Scan(&out.Title, &out.TitleLocal, &kind, &out.Place, &out.PlaceLocal, &slug)
		out.Status = kind
		if slug != "" {
			out.URL = "/districts/" + slug
		}
	case LinkScheme:
		// Name and status only: never the allocation, amount note or description.
		var dept string
		err = q.QueryRow(ctx, `SELECT s.name, s.status, s.department_slug FROM schemes s WHERE s.id = $1::int`, r.targetID).
			Scan(&out.Title, &out.Status, &dept)
		out.URL = "/announcements?type=scheme&department=" + url.QueryEscape(dept)
	case LinkCommitment:
		// Title, status and target only: never the description, evidence
		// summary or a budget link.
		var dept string
		err = q.QueryRow(ctx, `SELECT c.title, c.status, c.target, c.department_slug FROM commitments c WHERE c.id = $1::int`, r.targetID).
			Scan(&out.Title, &out.Status, &out.Target, &dept)
		out.URL = "/announcements?type=commitment&department=" + url.QueryEscape(dept)
	case LinkPolicyTable:
		// Title, page and the Policy Note link, and only once the table itself
		// was approved.
		var printed string
		var pdfPage int
		err = q.QueryRow(ctx, `SELECT t.title, t.printed_page, t.pdf_page, t.note_url FROM policy_note_tables t
			WHERE t.id = $1::bigint AND t.status = 'approved'`, r.targetID).Scan(&out.Title, &printed, &pdfPage, &out.URL)
		if err == nil && out.Page == "" {
			out.Page = printed
			if out.Page == "" && pdfPage > 0 {
				out.Page = strconv.Itoa(pdfPage)
			}
		}
		if err == nil && pdfPage > 0 && OfficialSourceURL(out.URL) && !strings.Contains(out.URL, "#") {
			out.URL += "#page=" + strconv.Itoa(pdfPage)
		}
		if err == nil && !OfficialSourceURL(out.URL) {
			out.URL = r.sourceURL
		}
	default:
		return out, ErrNotFound
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return out, ErrNotFound
	}
	if err != nil {
		return out, err
	}
	if out.Title == "" {
		out.Title = r.sourceTitle
	}
	return out, nil
}

// linkProblem is why a link cannot be public, or "": a source that is not
// official, or money anywhere in what would be shown.
func linkProblem(l PetitionContextLink, note string) string {
	if !OfficialSourceURL(l.SourceURL) {
		return "the source is not an official https link"
	}
	if strings.HasPrefix(l.URL, "https://") && !OfficialSourceURL(l.URL) {
		return "the record's link is not official"
	}
	for _, s := range []string{l.Title, l.TitleLocal, l.SourceTitle, l.Page, l.Status, l.Target, l.Place, l.PlaceLocal, note} {
		if MentionsMoney(s) {
			return "it mentions money"
		}
	}
	return ""
}

// AddPetitionLink stores a link. An admin's own link is approved at once; the
// review's is proposed. The target must exist, and nothing shown may mention
// money.
func (s *ParticipationStore) AddPetitionLink(ctx context.Context, petitionID int, in PetitionLinkInput, actorID string) (*PetitionLink, error) {
	if err := validLinkInput(&in); err != nil {
		return nil, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var visibility string
	err = tx.QueryRow(ctx, `SELECT visibility FROM proposals WHERE id = $1 FOR UPDATE`, petitionID).Scan(&visibility)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if visibility == "merged" {
		return nil, ErrPetitionMerged
	}
	rec := linkRecord{targetType: in.TargetType, targetID: in.TargetID, relation: in.Relation,
		sourceURL: in.SourceURL, sourceTitle: in.SourceTitle, sourcePage: in.SourcePage, note: in.Note}
	if in.SourceDate != "" {
		d, _ := time.Parse("2006-01-02", in.SourceDate)
		rec.sourceDate = &d
	}
	label, err := resolveLink(ctx, tx, rec)
	if errors.Is(err, ErrNotFound) {
		return nil, PetitionInputError("no " + strings.ReplaceAll(in.TargetType, "_", " ") + " has that id (a Policy Note table must be approved)")
	}
	if err != nil {
		return nil, err
	}
	if p := linkProblem(label, in.Note); p != "" {
		return nil, PetitionInputError("this link cannot be added: " + p)
	}
	status := LinkProposed
	var reviewer any
	var reviewedAt any
	if in.Origin == LinkOriginAdmin {
		status = LinkApproved
		if actorID != "" {
			reviewer = actorID
		}
		reviewedAt = time.Now()
	}
	var id int64
	err = tx.QueryRow(ctx, `INSERT INTO petition_links (proposal_id, target_type, target_id, relation, source_url,
			source_title, source_date, source_page, status, origin, note, reviewed_by, reviewed_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
		ON CONFLICT (proposal_id, target_type, target_id, relation, source_url) DO NOTHING RETURNING id`,
		petitionID, in.TargetType, in.TargetID, in.Relation, in.SourceURL, in.SourceTitle, rec.sourceDate,
		in.SourcePage, status, in.Origin, in.Note, reviewer, reviewedAt).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrPetitionLinkExists
	}
	if err != nil {
		return nil, err
	}
	action := "propose"
	if status == LinkApproved {
		action = "approve"
	}
	if err := logPetitionAction(ctx, tx, petitionID, "link", action, linkLogDetail(id, in.TargetType, in.TargetID, in.Relation, in.SourceURL, in.Origin), actorID); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.petitionLink(ctx, id)
}

func linkLogDetail(id int64, targetType, targetID, relation, sourceURL, origin string) map[string]any {
	return map[string]any{"linkId": id, "targetType": targetType, "targetId": targetID,
		"relation": relation, "sourceUrl": sourceURL, "origin": origin}
}

// ReviewPetitionLink approves or rejects a link (either way round: an
// approved link can be withdrawn). Approving re-checks the target, the source
// and money, since the record may have changed since it was proposed.
func (s *ParticipationStore) ReviewPetitionLink(ctx context.Context, linkID int64, status, actorID string) (*PetitionLink, error) {
	if status != LinkApproved && status != LinkRejected {
		return nil, PetitionInputError("status must be approved or rejected")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var (
		petitionID int
		origin     string
		rec        linkRecord
	)
	err = tx.QueryRow(ctx, `SELECT proposal_id, target_type, target_id, relation, source_url, source_title,
			source_page, note, source_date, origin
		FROM petition_links WHERE id = $1 FOR UPDATE`, linkID).Scan(&petitionID, &rec.targetType, &rec.targetID,
		&rec.relation, &rec.sourceURL, &rec.sourceTitle, &rec.sourcePage, &rec.note, &rec.sourceDate, &origin)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if status == LinkApproved {
		label, err := resolveLink(ctx, tx, rec)
		if errors.Is(err, ErrNotFound) {
			return nil, PetitionInputError("the linked record no longer exists (or its Policy Note table is not approved)")
		}
		if err != nil {
			return nil, err
		}
		if p := linkProblem(label, rec.note); p != "" {
			return nil, PetitionInputError("this link cannot be approved: " + p)
		}
	}
	var reviewer any
	if actorID != "" {
		reviewer = actorID
	}
	if _, err := tx.Exec(ctx, `UPDATE petition_links SET status = $2, reviewed_by = $3, reviewed_at = now() WHERE id = $1`,
		linkID, status, reviewer); err != nil {
		return nil, err
	}
	action := "approve"
	if status == LinkRejected {
		action = "reject"
	}
	if err := logPetitionAction(ctx, tx, petitionID, "link", action,
		linkLogDetail(linkID, rec.targetType, rec.targetID, rec.relation, rec.sourceURL, origin), actorID); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.petitionLink(ctx, linkID)
}

const petitionLinkSelect = `SELECT l.id, l.proposal_id, l.target_type, l.target_id, l.relation, l.source_url, l.source_title,
	l.source_date, l.source_page, l.status, l.origin, l.rule_version, l.note, l.reviewed_at, l.created_at
	FROM petition_links l`

func scanPetitionLinks(rows pgx.Rows) ([]PetitionLink, []linkRecord, error) {
	defer rows.Close()
	out := []PetitionLink{}
	recs := []linkRecord{}
	for rows.Next() {
		var l PetitionLink
		var r linkRecord
		if err := rows.Scan(&l.ID, &l.PetitionID, &l.TargetType, &l.TargetID, &l.Relation, &l.SourceURL, &l.SourceTitle,
			&r.sourceDate, &l.SourcePage, &l.Status, &l.Origin, &l.RuleVersion, &l.Note, &l.ReviewedAt, &l.CreatedAt); err != nil {
			return nil, nil, err
		}
		if r.sourceDate != nil {
			l.SourceDate = r.sourceDate.Format("2006-01-02")
		}
		r.targetType, r.targetID, r.relation = l.TargetType, l.TargetID, l.Relation
		r.sourceURL, r.sourceTitle, r.sourcePage, r.note = l.SourceURL, l.SourceTitle, l.SourcePage, l.Note
		out = append(out, l)
		recs = append(recs, r)
	}
	return out, recs, rows.Err()
}

// labelLinks fills each admin link's label, or the problem that keeps it from
// being shown.
func (s *ParticipationStore) labelLinks(ctx context.Context, links []PetitionLink, recs []linkRecord) error {
	if len(links) == 0 {
		return nil
	}
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	for i := range links {
		label, err := resolveLink(ctx, tx, recs[i])
		switch {
		case errors.Is(err, ErrNotFound):
			links[i].Problem = "the linked record no longer exists"
		case err != nil:
			return err
		default:
			links[i].Label = label.Title
			links[i].Problem = linkProblem(label, recs[i].note)
		}
	}
	return nil
}

func (s *ParticipationStore) petitionLink(ctx context.Context, id int64) (*PetitionLink, error) {
	rows, err := s.pool.Query(ctx, petitionLinkSelect+` WHERE l.id = $1`, id)
	if err != nil {
		return nil, err
	}
	links, recs, err := scanPetitionLinks(rows)
	if err != nil {
		return nil, err
	}
	if len(links) == 0 {
		return nil, ErrNotFound
	}
	if err := s.labelLinks(ctx, links, recs); err != nil {
		return nil, err
	}
	return &links[0], nil
}

// PetitionLinks lists every link of a petition, any status, proposed first
// (admins only).
func (s *ParticipationStore) PetitionLinks(ctx context.Context, petitionID int) ([]PetitionLink, error) {
	var exists bool
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM proposals WHERE id = $1)`, petitionID).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrNotFound
	}
	rows, err := s.pool.Query(ctx, petitionLinkSelect+` WHERE l.proposal_id = $1
		ORDER BY (l.status = 'proposed') DESC, (l.status = 'approved') DESC, l.created_at DESC, l.id DESC`, petitionID)
	if err != nil {
		return nil, err
	}
	links, recs, err := scanPetitionLinks(rows)
	if err != nil {
		return nil, err
	}
	return links, s.labelLinks(ctx, links, recs)
}

// petitionLinksMax bounds the public list.
const petitionLinksMax = 20

// contextLinks are the approved links of a published petition, as the public
// sees them. A link whose record is gone, whose source is not official, or
// that mentions money is left out.
func (s *ParticipationStore) contextLinks(ctx context.Context, petitionID int) ([]PetitionContextLink, error) {
	out := []PetitionContextLink{}
	rows, err := s.pool.Query(ctx, petitionLinkSelect+` JOIN proposals p ON p.id = l.proposal_id
		WHERE l.proposal_id = $1 AND l.status = 'approved' AND p.visibility = 'published'
		ORDER BY l.relation, l.target_type, l.id LIMIT $2`, petitionID, petitionLinksMax)
	if err != nil {
		return nil, err
	}
	links, recs, err := scanPetitionLinks(rows)
	if err != nil {
		return nil, err
	}
	if len(links) == 0 {
		return out, nil
	}
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	for i := range links {
		l, err := resolveLink(ctx, tx, recs[i])
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if linkProblem(l, recs[i].note) != "" {
			continue
		}
		l.ID = links[i].ID
		out = append(out, l)
	}
	return out, nil
}

// proposedLinkCounts is the number of proposed links per petition.
func (s *ParticipationStore) proposedLinkCounts(ctx context.Context, ids []int) (map[int]int, error) {
	out := map[int]int{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := s.pool.Query(ctx, `SELECT proposal_id, count(*)::int FROM petition_links
		WHERE status = 'proposed' AND proposal_id = ANY($1) GROUP BY proposal_id`, ids)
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
