package store

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ParticipationStore backs "Makkal Arangam" — citizens as partners: ideas
// (proposals) they submit and upvote, and government consultations they respond
// to. Reuses the citizen identity + (loosely) the department routing.
type ParticipationStore struct {
	pool       *pgxpool.Pool
	milestones PetitionMilestones // zero value = the defaults
	trigramOK  bool               // pg_trgm is available for fuzzy title matching
	notifier   *NotificationStore // nil = no notices
	// newAccountWindow: a first post from an account younger than this is held
	// for review; 0 turns the rule off.
	newAccountWindow time.Duration
	quotas           PetitionQuotas // per-account limits (petition_quota.go)
}

func NewParticipationStore(pool *pgxpool.Pool) *ParticipationStore {
	return &ParticipationStore{pool: pool, newAccountWindow: defaultNewAccountWindow, quotas: DefaultPetitionQuotas()}
}

var (
	ErrInvalidProposalStatus = errors.New("invalid proposal status")
	ErrInvalidStance         = errors.New("invalid stance")
)

var validProposalStatus = map[string]bool{
	"under_review": true, "accepted": true, "implemented": true, "declined": true,
}
var validStance = map[string]bool{"support": true, "oppose": true, "neutral": true}

func (s *ParticipationStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS proposals (
			id              SERIAL PRIMARY KEY,
			title           TEXT NOT NULL,
			body            TEXT NOT NULL DEFAULT '',
			category_slug   TEXT,
			department_slug TEXT,
			author_user_id  UUID REFERENCES users (id) ON DELETE SET NULL,
			author_name     TEXT NOT NULL DEFAULT '',
			status          TEXT NOT NULL DEFAULT 'under_review',
			response        TEXT NOT NULL DEFAULT '',
			responder_name  TEXT NOT NULL DEFAULT '',
			upvotes         INTEGER NOT NULL DEFAULT 0,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE INDEX IF NOT EXISTS idx_proposals_status ON proposals (status);

		CREATE TABLE IF NOT EXISTS proposal_votes (
			proposal_id INTEGER NOT NULL REFERENCES proposals (id) ON DELETE CASCADE,
			user_id     UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
			PRIMARY KEY (proposal_id, user_id)
		);

		CREATE TABLE IF NOT EXISTS consultations (
			id              SERIAL PRIMARY KEY,
			title           TEXT NOT NULL,
			body            TEXT NOT NULL DEFAULT '',
			department_slug TEXT,
			commitment_id   INTEGER,
			closes_at       TIMESTAMPTZ,
			summary         TEXT NOT NULL DEFAULT '',
			created_by      UUID REFERENCES users (id) ON DELETE SET NULL,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		);

		CREATE TABLE IF NOT EXISTS consultation_responses (
			id              SERIAL PRIMARY KEY,
			consultation_id INTEGER NOT NULL REFERENCES consultations (id) ON DELETE CASCADE,
			user_id         UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
			stance          TEXT NOT NULL DEFAULT 'neutral',
			comment         TEXT NOT NULL DEFAULT '',
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			UNIQUE (consultation_id, user_id)
		);

		-- Petitions: the same rows, with a place, a visibility and milestones.
		-- visibility: published | hidden | merged. hidden_reason: vague |
		-- place_problem | personal_request | moderation, or review: held at
		-- creation until an admin publishes or hides it. Validated in Go.
		ALTER TABLE proposals ADD COLUMN IF NOT EXISTS visibility      TEXT NOT NULL DEFAULT 'published';
		ALTER TABLE proposals ADD COLUMN IF NOT EXISTS hidden_reason   TEXT NOT NULL DEFAULT '';
		ALTER TABLE proposals ADD COLUMN IF NOT EXISTS merged_into_id  INT REFERENCES proposals (id) ON DELETE SET NULL;
		-- The report a place-problem petition was moved to (admin "move to report").
		ALTER TABLE proposals ADD COLUMN IF NOT EXISTS moved_issue_id  INT REFERENCES issues (id) ON DELETE SET NULL;
		ALTER TABLE proposals ADD COLUMN IF NOT EXISTS statewide       BOOLEAN NOT NULL DEFAULT false;
		ALTER TABLE proposals ADD COLUMN IF NOT EXISTS district_id     INT REFERENCES districts (id) ON DELETE SET NULL;
		ALTER TABLE proposals ADD COLUMN IF NOT EXISTS area            TEXT NOT NULL DEFAULT '';
		ALTER TABLE proposals ADD COLUMN IF NOT EXISTS milestone_level INT NOT NULL DEFAULT 0;
		ALTER TABLE proposals ADD COLUMN IF NOT EXISTS milestone_at    TIMESTAMPTZ;
		ALTER TABLE proposals ADD COLUMN IF NOT EXISTS responded_at    TIMESTAMPTZ;
		ALTER TABLE proposals ADD COLUMN IF NOT EXISTS response_url    TEXT NOT NULL DEFAULT '';
		ALTER TABLE proposals ADD COLUMN IF NOT EXISTS response_source TEXT NOT NULL DEFAULT ''; -- official | recorded
		ALTER TABLE proposal_votes ADD COLUMN IF NOT EXISTS moved_from INT; -- undo a merge
		-- Why a post was held for review (petition_review.go), and when an admin
		-- decided. Kept after the decision as a record.
		ALTER TABLE proposals ADD COLUMN IF NOT EXISTS review_reasons TEXT[] NOT NULL DEFAULT '{}';
		ALTER TABLE proposals ADD COLUMN IF NOT EXISTS reviewed_at    TIMESTAMPTZ;
		-- A petition across several districts is statewide = true with 2 to 10
		-- rows here (petition_scope.go): older clients still see "statewide",
		-- and it uses the statewide milestone ladder. Set by an admin only.
		CREATE TABLE IF NOT EXISTS proposal_districts (
			proposal_id INT NOT NULL REFERENCES proposals (id) ON DELETE CASCADE,
			district_id INT NOT NULL REFERENCES districts (id) ON DELETE CASCADE,
			PRIMARY KEY (proposal_id, district_id)
		);
		CREATE INDEX IF NOT EXISTS idx_proposal_districts_district ON proposal_districts (district_id);
		-- One of petitionTopics (petition_scope.go), or '' when not set. Set by
		-- an admin or the daily review, never inferred.
		ALTER TABLE proposals ADD COLUMN IF NOT EXISTS topic TEXT NOT NULL DEFAULT '';
		-- What was done to a petition and by whom. notice_pending marks rows
		-- whose author still has to be told (used by bulk clean-ups).
		CREATE TABLE IF NOT EXISTS proposal_moderation_log (
			id             BIGSERIAL PRIMARY KEY,
			proposal_id    INT NOT NULL REFERENCES proposals (id) ON DELETE CASCADE,
			action         TEXT NOT NULL,              -- hold | hide | publish | merge | unmerge | edit | reply | link
			reason         TEXT NOT NULL DEFAULT '',
			detail         JSONB NOT NULL DEFAULT '{}',
			actor_id       UUID REFERENCES users (id) ON DELETE SET NULL,
			notice_pending BOOLEAN NOT NULL DEFAULT false,
			created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE INDEX IF NOT EXISTS idx_proposal_log_proposal ON proposal_moderation_log (proposal_id);
		-- Official links under a petition (petition_links.go): a record in the
		-- official data, or a bare official page, with its official source.
		-- The daily review proposes, an admin approves (or adds one, approved
		-- at once); only approved links of a published petition are public.
		-- target_type / relation are validated in Go, as is the source host.
		CREATE TABLE IF NOT EXISTS petition_links (
			id           BIGSERIAL PRIMARY KEY,
			proposal_id  INT NOT NULL REFERENCES proposals (id) ON DELETE CASCADE,
			target_type  TEXT NOT NULL,           -- hospital | police_station | local_body | scheme | commitment | policy_table | source
			target_id    TEXT NOT NULL DEFAULT '', -- the record's id; '' for a bare source
			relation     TEXT NOT NULL,           -- serves_area | related_programme | official_statement
			source_url   TEXT NOT NULL CHECK (source_url ~ '^https://'),
			source_title TEXT NOT NULL DEFAULT '',
			source_date  DATE,
			source_page  TEXT NOT NULL DEFAULT '',
			status       TEXT NOT NULL DEFAULT 'proposed' CHECK (status IN ('proposed','approved','rejected')),
			origin       TEXT NOT NULL CHECK (origin IN ('rule','review','admin')),
			rule_version TEXT NOT NULL DEFAULT '',
			note         TEXT NOT NULL DEFAULT '',
			reviewed_by  UUID REFERENCES users (id) ON DELETE SET NULL,
			reviewed_at  TIMESTAMPTZ,
			created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
			UNIQUE (proposal_id, target_type, target_id, relation, source_url)
		);
		CREATE INDEX IF NOT EXISTS idx_petition_links_status ON petition_links (status, proposal_id);
		CREATE INDEX IF NOT EXISTS idx_proposals_visible  ON proposals (visibility, created_at DESC);
		CREATE INDEX IF NOT EXISTS idx_proposals_district ON proposals (district_id);
		CREATE INDEX IF NOT EXISTS idx_proposal_votes_user ON proposal_votes (user_id);
		-- The per-account signing quota counts an account's recent signatures.
		CREATE INDEX IF NOT EXISTS idx_proposal_votes_user_created ON proposal_votes (user_id, created_at DESC);
		CREATE INDEX IF NOT EXISTS idx_proposals_author_created ON proposals (author_user_id, created_at DESC);

		-- Privacy: author_name / responder_name used to store the account
		-- email, which the public API returned. The author stays linked by
		-- author_user_id; the public label is derived at read time.
		UPDATE proposals SET author_name = '' WHERE author_name LIKE '%@%';
		UPDATE proposals SET responder_name = 'Department official' WHERE responder_name LIKE '%@%';`)
	if err != nil {
		return err
	}
	s.ensureTrigram(ctx, s.pool)
	return nil
}

// ---- Types ----

type Proposal struct {
	ID             int       `json:"id"`
	Title          string    `json:"title"`
	Body           string    `json:"body,omitempty"`
	CategorySlug   string    `json:"categorySlug,omitempty"`
	DepartmentSlug string    `json:"departmentSlug,omitempty"`
	DepartmentName string    `json:"departmentName,omitempty"`
	AuthorName     string    `json:"authorName,omitempty"`
	Status         string    `json:"status"`
	Response       string    `json:"response,omitempty"`
	ResponderName  string    `json:"responderName,omitempty"`
	Upvotes        int       `json:"upvotes"`
	Voted          bool      `json:"voted"`
	CreatedAt      time.Time `json:"createdAt"`
}

type Consultation struct {
	ID             int        `json:"id"`
	Title          string     `json:"title"`
	Body           string     `json:"body,omitempty"`
	DepartmentSlug string     `json:"departmentSlug,omitempty"`
	ClosesAt       *time.Time `json:"closesAt,omitempty"`
	Summary        string     `json:"summary,omitempty"`
	CreatedAt      time.Time  `json:"createdAt"`
	Responses      int        `json:"responses"`
	Support        int        `json:"support"`
	Oppose         int        `json:"oppose"`
	Neutral        int        `json:"neutral"`
	Closed         bool       `json:"closed"`
}

type ConsultationComment struct {
	UserName  string    `json:"userName"`
	Stance    string    `json:"stance"`
	Comment   string    `json:"comment"`
	CreatedAt time.Time `json:"createdAt"`
}

type ConsultationDetail struct {
	Consultation
	MyStance string                `json:"myStance,omitempty"`
	Comments []ConsultationComment `json:"comments"`
}

// ---- Proposals ----

// proposalSelect never returns an email address: the author is reduced to a
// first name and district (PublicAuthorLabel).
const proposalSelect = `SELECT p.id, p.title, p.body, COALESCE(p.category_slug,''),
	COALESCE(p.department_slug,''), COALESCE(d.name,''),
	COALESCE(u.display_name,''), COALESCE(ud.name,''), COALESCE(pd.name,''),
	p.status, COALESCE(p.response,''), ` + petitionResponderSQL + `,
	p.upvotes, p.created_at
	FROM proposals p LEFT JOIN departments d ON d.slug = p.department_slug
	LEFT JOIN users u ON u.id = p.author_user_id
	LEFT JOIN districts ud ON ud.id = u.district_id
	LEFT JOIN districts pd ON pd.id = p.district_id`

func scanProposal(row pgx.Row) (Proposal, error) {
	var p Proposal
	var displayName, profileDistrict, district string
	err := row.Scan(&p.ID, &p.Title, &p.Body, &p.CategorySlug,
		&p.DepartmentSlug, &p.DepartmentName, &displayName, &profileDistrict, &district,
		&p.Status, &p.Response, &p.ResponderName, &p.Upvotes, &p.CreatedAt)
	p.Title = MaskContactDetails(p.Title)
	p.Body = MaskContactDetails(p.Body)
	p.Response = MaskContactDetails(p.Response)
	p.ResponderName = MaskContactDetails(p.ResponderName)
	p.AuthorName = PublicAuthorLabel(displayName, LabelDistrict{Name: profileDistrict}, LabelDistrict{Name: district}).Name
	return p, err
}

// ListProposals is the original ideas list: published rows only, newest 100.
func (s *ParticipationStore) ListProposals(ctx context.Context, status, department, sort, viewerID string) ([]Proposal, error) {
	q := proposalSelect + ` WHERE p.visibility = 'published'`
	args := []any{}
	if status != "" {
		args = append(args, status)
		q += fmt.Sprintf(` AND p.status = $%d`, len(args))
	}
	if department != "" {
		args = append(args, department)
		q += fmt.Sprintf(` AND p.department_slug = $%d`, len(args))
	}
	if sort == "top" {
		q += ` ORDER BY p.upvotes DESC, p.created_at DESC`
	} else {
		q += ` ORDER BY p.created_at DESC`
	}
	q += ` LIMIT 100`
	rows, err := s.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Proposal{}
	for rows.Next() {
		p, err := scanProposal(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	ids := make([]int, len(out))
	for i := range out {
		ids[i] = out[i].ID
	}
	voted, err := s.signedSet(ctx, viewerID, ids)
	if err != nil {
		return nil, err
	}
	for i := range out {
		out[i].Voted = voted[out[i].ID]
	}
	return out, nil
}

type CreateProposalInput struct {
	Title          string
	Body           string
	CategorySlug   string
	DepartmentSlug string
	AuthorID       string
	AuthorName     string
}

func (s *ParticipationStore) CreateProposal(ctx context.Context, in CreateProposalInput) (*Proposal, error) {
	var id int
	var authorArg any
	if in.AuthorID != "" {
		authorArg = in.AuthorID
	}
	var catArg any
	if in.CategorySlug != "" {
		catArg = in.CategorySlug
	}
	var deptArg any
	if in.DepartmentSlug != "" {
		deptArg = in.DepartmentSlug
	}
	err := s.pool.QueryRow(ctx, `
		INSERT INTO proposals (title, body, category_slug, department_slug, author_user_id, author_name)
		VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`,
		in.Title, in.Body, catArg, deptArg, authorArg, in.AuthorName).Scan(&id)
	if err != nil {
		return nil, err
	}
	return s.GetProposal(ctx, id, in.AuthorID)
}

func (s *ParticipationStore) GetProposal(ctx context.Context, id int, viewerID string) (*Proposal, error) {
	p, err := scanProposal(s.pool.QueryRow(ctx, proposalSelect+` WHERE p.id = $1`, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if viewerID != "" {
		var voted bool
		_ = s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM proposal_votes WHERE proposal_id=$1 AND user_id=$2)`, id, viewerID).Scan(&voted)
		p.Voted = voted
	}
	return &p, nil
}

// ToggleUpvote signs or withdraws, whichever the viewer has not done, and
// returns the refreshed proposal.
func (s *ParticipationStore) ToggleUpvote(ctx context.Context, proposalID int, userID string) (*Proposal, error) {
	if _, err := s.writeSignature(ctx, proposalID, userID, func(has bool) bool { return !has }); err != nil {
		return nil, err
	}
	return s.GetProposal(ctx, proposalID, userID)
}

// RespondProposal is the original reply route: the same record as
// ReplyPetition, but the text is optional and no source link is asked for.
func (s *ParticipationStore) RespondProposal(ctx context.Context, proposalID int, status, response, actorID string, admin bool) (*Proposal, error) {
	if !validProposalStatus[status] {
		return nil, ErrInvalidProposalStatus
	}
	if err := s.recordReply(ctx, proposalID, actorID, admin, status, response, ""); err != nil {
		return nil, err
	}
	return s.GetProposal(ctx, proposalID, "")
}

// ---- Consultations ----

func (s *ParticipationStore) tally(c *Consultation) {
	c.Closed = c.ClosesAt != nil && c.ClosesAt.Before(time.Now())
}

func (s *ParticipationStore) ListConsultations(ctx context.Context) ([]Consultation, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT c.id, c.title, c.body, COALESCE(c.department_slug,''), c.closes_at, COALESCE(c.summary,''), c.created_at,
		       COUNT(r.id),
		       COUNT(r.id) FILTER (WHERE r.stance='support'),
		       COUNT(r.id) FILTER (WHERE r.stance='oppose'),
		       COUNT(r.id) FILTER (WHERE r.stance='neutral')
		FROM consultations c LEFT JOIN consultation_responses r ON r.consultation_id = c.id
		GROUP BY c.id ORDER BY c.created_at DESC LIMIT 100`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Consultation{}
	for rows.Next() {
		var c Consultation
		if err := rows.Scan(&c.ID, &c.Title, &c.Body, &c.DepartmentSlug, &c.ClosesAt, &c.Summary, &c.CreatedAt,
			&c.Responses, &c.Support, &c.Oppose, &c.Neutral); err != nil {
			return nil, err
		}
		s.tally(&c)
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *ParticipationStore) GetConsultation(ctx context.Context, id int, viewerID string) (*ConsultationDetail, error) {
	var c Consultation
	err := s.pool.QueryRow(ctx, `
		SELECT c.id, c.title, c.body, COALESCE(c.department_slug,''), c.closes_at, COALESCE(c.summary,''), c.created_at,
		       COUNT(r.id),
		       COUNT(r.id) FILTER (WHERE r.stance='support'),
		       COUNT(r.id) FILTER (WHERE r.stance='oppose'),
		       COUNT(r.id) FILTER (WHERE r.stance='neutral')
		FROM consultations c LEFT JOIN consultation_responses r ON r.consultation_id = c.id
		WHERE c.id = $1 GROUP BY c.id`, id).Scan(
		&c.ID, &c.Title, &c.Body, &c.DepartmentSlug, &c.ClosesAt, &c.Summary, &c.CreatedAt,
		&c.Responses, &c.Support, &c.Oppose, &c.Neutral)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	s.tally(&c)
	d := &ConsultationDetail{Consultation: c, Comments: []ConsultationComment{}}

	crows, err := s.pool.Query(ctx, `
		SELECT COALESCE(u.display_name,''), r.stance, r.comment, r.created_at
		FROM consultation_responses r LEFT JOIN users u ON u.id = r.user_id
		WHERE r.consultation_id=$1 AND r.comment <> '' ORDER BY r.created_at DESC LIMIT 50`, id)
	if err == nil {
		defer crows.Close()
		for crows.Next() {
			var cm ConsultationComment
			if crows.Scan(&cm.UserName, &cm.Stance, &cm.Comment, &cm.CreatedAt) == nil {
				cm.UserName = PublicAuthorLabel(cm.UserName, LabelDistrict{}, LabelDistrict{}).FirstName
				cm.Comment = MaskContactDetails(cm.Comment)
				d.Comments = append(d.Comments, cm)
			}
		}
	}
	if viewerID != "" {
		var st string
		_ = s.pool.QueryRow(ctx, `SELECT stance FROM consultation_responses WHERE consultation_id=$1 AND user_id=$2`, id, viewerID).Scan(&st)
		d.MyStance = st
	}
	return d, nil
}

type CreateConsultationInput struct {
	Title          string
	Body           string
	DepartmentSlug string
	ClosesAt       string // RFC3339 or ""
	CreatedBy      string
}

func (s *ParticipationStore) CreateConsultation(ctx context.Context, in CreateConsultationInput) (*ConsultationDetail, error) {
	var closesArg any
	if in.ClosesAt != "" {
		if t, err := time.Parse(time.RFC3339, in.ClosesAt); err == nil {
			closesArg = t
		}
	}
	var deptArg, byArg any
	if in.DepartmentSlug != "" {
		deptArg = in.DepartmentSlug
	}
	if in.CreatedBy != "" {
		byArg = in.CreatedBy
	}
	var id int
	err := s.pool.QueryRow(ctx, `
		INSERT INTO consultations (title, body, department_slug, closes_at, created_by)
		VALUES ($1,$2,$3,$4,$5) RETURNING id`,
		in.Title, in.Body, deptArg, closesArg, byArg).Scan(&id)
	if err != nil {
		return nil, err
	}
	return s.GetConsultation(ctx, id, "")
}

func (s *ParticipationStore) RespondConsultation(ctx context.Context, consultationID int, userID, stance, comment string) (*ConsultationDetail, error) {
	if !validStance[stance] {
		return nil, ErrInvalidStance
	}
	// Reject responses to a closed consultation.
	var closesAt *time.Time
	if err := s.pool.QueryRow(ctx, `SELECT closes_at FROM consultations WHERE id=$1`, consultationID).Scan(&closesAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if closesAt != nil && closesAt.Before(time.Now()) {
		return nil, errors.New("this consultation has closed")
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO consultation_responses (consultation_id, user_id, stance, comment)
		VALUES ($1,$2,$3,$4)
		ON CONFLICT (consultation_id, user_id) DO UPDATE SET stance=EXCLUDED.stance, comment=EXCLUDED.comment, created_at=now()`,
		consultationID, userID, stance, strings.TrimSpace(comment))
	if err != nil {
		return nil, err
	}
	return s.GetConsultation(ctx, consultationID, userID)
}
