package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"nammatn/backend/internal/budgetdata"
)

// AnnouncementCandidateStore is the staff review queue for announcements
// drafted from a budget speech. A candidate enters as pending and reaches the
// public register (budget_announcements_registry) only when a staff member
// approves it; a candidate whose content later changes is withdrawn from the
// register and goes back to pending. The queue never touches
// budgetdata.SeededAnnouncementYear, whose announcements are Go seeds.
type AnnouncementCandidateStore struct {
	pool *pgxpool.Pool
}

func NewAnnouncementCandidateStore(pool *pgxpool.Pool) *AnnouncementCandidateStore {
	return &AnnouncementCandidateStore{pool: pool}
}

// AnnouncementCandidateRow is one candidate with its review state (admin view).
type AnnouncementCandidateRow struct {
	ID int64 `json:"id"`
	budgetdata.AnnouncementCandidate
	Status     string     `json:"status"`
	ReviewNote string     `json:"reviewNote"`
	ReviewedBy string     `json:"reviewedBy"`
	ReviewedAt *time.Time `json:"reviewedAt"`
	CreatedAt  time.Time  `json:"createdAt"`
	// Resubmitted is true when the content changed after an earlier review.
	Resubmitted bool `json:"resubmitted"`
}

var (
	// ErrAnnouncementCandidateNotPending is returned when a candidate was
	// already reviewed or does not exist.
	ErrAnnouncementCandidateNotPending = errors.New("announcement candidate is not pending")
	// ErrAnnouncementCandidateUnpublishable is returned when approving would
	// publish something wrong (unknown department, id already in use).
	ErrAnnouncementCandidateUnpublishable = errors.New("announcement candidate cannot be published")
)

// EnsureSchema creates the queue table. The register it publishes into is
// created by BudgetTransparencyStore.EnsureSchema, which must run first.
func (s *AnnouncementCandidateStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS budget_announcement_candidates (
			id           BIGSERIAL PRIMARY KEY,
			fiscal_year  TEXT NOT NULL,
			registry_id  TEXT NOT NULL,
			content_hash TEXT NOT NULL,
			candidate    JSONB NOT NULL,
			status       TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected')),
			resubmitted  BOOLEAN NOT NULL DEFAULT false,
			review_note  TEXT NOT NULL DEFAULT '',
			reviewed_by  TEXT NOT NULL DEFAULT '',
			reviewed_at  TIMESTAMPTZ,
			created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
			UNIQUE (fiscal_year, registry_id)
		);`)
	return err
}

// ImportCandidates adds new candidates as pending. A changed candidate goes
// back to pending and, if it had been published, leaves the public register
// in the same transaction. Unchanged rows are left alone.
func (s *AnnouncementCandidateStore) ImportCandidates(ctx context.Context, cs []budgetdata.AnnouncementCandidate) (added, resubmitted int, err error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, 0, err
	}
	defer tx.Rollback(ctx)
	for _, c := range cs {
		if err := c.Validate(); err != nil {
			return 0, 0, err
		}
		body, err := json.Marshal(c)
		if err != nil {
			return 0, 0, err
		}
		hash := c.Hash()
		var prevHash, prevStatus string
		err = tx.QueryRow(ctx, `SELECT content_hash, status FROM budget_announcement_candidates
			WHERE fiscal_year=$1 AND registry_id=$2 FOR UPDATE`, c.FiscalYear, c.RegistryID).Scan(&prevHash, &prevStatus)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			if _, err := tx.Exec(ctx, `INSERT INTO budget_announcement_candidates (fiscal_year, registry_id, content_hash, candidate)
				VALUES ($1,$2,$3,$4)`, c.FiscalYear, c.RegistryID, hash, body); err != nil {
				return 0, 0, fmt.Errorf("import %s %s: %w", c.FiscalYear, c.RegistryID, err)
			}
			added++
		case err != nil:
			return 0, 0, err
		case prevHash != hash:
			if prevStatus == "approved" {
				if err := withdrawAnnouncement(ctx, tx, c.FiscalYear, c.RegistryID); err != nil {
					return 0, 0, err
				}
			}
			if _, err := tx.Exec(ctx, `UPDATE budget_announcement_candidates SET content_hash=$3, candidate=$4,
				resubmitted = resubmitted OR status <> 'pending', status='pending', review_note='', reviewed_by='',
				reviewed_at=NULL, updated_at=now() WHERE fiscal_year=$1 AND registry_id=$2`, c.FiscalYear, c.RegistryID, hash, body); err != nil {
				return 0, 0, fmt.Errorf("import %s %s: %w", c.FiscalYear, c.RegistryID, err)
			}
			resubmitted++
		}
	}
	return added, resubmitted, tx.Commit(ctx)
}

// withdrawAnnouncement removes a queue-published announcement from the public
// register. Dated delivery evidence is kept and reattaches on re-approval.
func withdrawAnnouncement(ctx context.Context, tx pgx.Tx, fy, registryID string) error {
	if fy == budgetdata.SeededAnnouncementYear {
		return fmt.Errorf("%s announcements are seeded in code", fy)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM budget_delivery_updates WHERE fiscal_year=$1 AND entity_type='announcement' AND entity_id=$2`, fy, registryID); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `DELETE FROM budget_announcements_registry WHERE fiscal_year=$1 AND registry_id=$2`, fy, registryID)
	return err
}

// publishAnnouncement writes an approved candidate into the public register
// with the same meanings the seeded rows use. An amount provided in the year
// is a current-year State provision; a project cost alone is a programme
// total with no provision; nothing is inferred beyond that.
func publishAnnouncement(ctx context.Context, tx pgx.Tx, c budgetdata.AnnouncementCandidate) error {
	if err := c.Validate(); err != nil {
		return fmt.Errorf("%w: %v", ErrAnnouncementCandidateUnpublishable, err)
	}
	var known bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM departments WHERE slug=$1)`, c.DepartmentSlug).Scan(&known); err != nil {
		return err
	}
	if !known {
		return fmt.Errorf("%w: there is no department %q", ErrAnnouncementCandidateUnpublishable, c.DepartmentSlug)
	}
	current, total := c.CurrentYearAmount.Crore(), c.TotalProjectCost.Crore()
	amountType, fundingSource, fundingStatus := "not_stated", "not_stated", "not_stated"
	switch {
	case current != nil:
		amountType, fundingSource, fundingStatus = "current_year_rbe", "state_rbe", "confirmed"
	case total != nil:
		amountType = "programme_total"
	}
	reconciliation := "aligned"
	if c.ReconciliationNote != "" {
		reconciliation = "reconciliation_required"
	}
	districts := c.DistrictSlugs
	if districts == nil {
		districts = []string{}
	}
	district := ""
	if len(districts) == 1 {
		district = districts[0]
	}
	source := fmt.Sprintf("%s#page=%d", c.SourceURL, c.Page)
	reference := c.SpeechReference
	if reference == "" {
		reference = fmt.Sprintf("PDF page %d", c.Page)
	}
	tag, err := tx.Exec(ctx, `
		INSERT INTO budget_announcements_registry (registry_id, fiscal_year, department_group, department_slug, demand_no, title,
			rbe_amount, total_project_cost, target_scope, geography, district_slug, district_slugs, district_mapping_note,
			district_mapping_basis, geography_scope, amount_type, funding_source, funding_status, programme_period,
			current_year_provision, non_additive, reconciliation_status, reconciliation_note, announcement_type,
			speech_reference, source_url)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,$26)
		ON CONFLICT (fiscal_year, registry_id) DO NOTHING`,
		c.RegistryID, c.FiscalYear, c.DepartmentGroup, c.DepartmentSlug, nullableInt(c.DemandNo), c.Title,
		current, total, c.TargetScope, c.Geography, district, districts, c.DistrictMappingNote,
		defaultDistrictMappingBasis(c.DistrictMappingBasis, districts), announcementGeographyScope(c.Geography, districts),
		amountType, fundingSource, fundingStatus, c.FiscalYear,
		current, c.NonAdditive, reconciliation, c.ReconciliationNote, c.AnnouncementType, reference, source)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%w: %s %s is already in the register", ErrAnnouncementCandidateUnpublishable, c.FiscalYear, c.RegistryID)
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO budget_delivery_updates (fiscal_year, entity_type, entity_id, stage, status, target_text, source_url, note)
		VALUES ($1,'announcement',$2,'announced','announced',$3,$4,$5)
		ON CONFLICT (fiscal_year, entity_type, entity_id) DO UPDATE SET stage=EXCLUDED.stage, status=EXCLUDED.status,
			target_text=EXCLUDED.target_text, source_url=EXCLUDED.source_url, note=EXCLUDED.note, updated_at=now()`,
		c.FiscalYear, c.RegistryID, c.TargetScope, source,
		"From the budget speech; delivery evidence is blank until an official update is linked.")
	return err
}

// List returns candidates by status (and budget year when given), newest year
// first, in speech order.
func (s *AnnouncementCandidateStore) List(ctx context.Context, status, fy string) ([]AnnouncementCandidateRow, error) {
	rs, err := s.pool.Query(ctx, `SELECT id, candidate, status, review_note, reviewed_by, reviewed_at, created_at, resubmitted
		FROM budget_announcement_candidates WHERE status = $1 AND ($2 = '' OR fiscal_year = $2)
		ORDER BY fiscal_year DESC, registry_id`, status, fy)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	out := []AnnouncementCandidateRow{}
	for rs.Next() {
		var r AnnouncementCandidateRow
		var body []byte
		if err := rs.Scan(&r.ID, &body, &r.Status, &r.ReviewNote, &r.ReviewedBy, &r.ReviewedAt, &r.CreatedAt, &r.Resubmitted); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(body, &r.AnnouncementCandidate); err != nil {
			return nil, err
		}
		if r.DistrictSlugs == nil {
			r.DistrictSlugs = []string{}
		}
		out = append(out, r)
	}
	return out, rs.Err()
}

// Counts returns the number of candidates per status.
func (s *AnnouncementCandidateStore) Counts(ctx context.Context) (map[string]int, error) {
	out := map[string]int{"pending": 0, "approved": 0, "rejected": 0}
	rs, err := s.pool.Query(ctx, `SELECT status, count(*) FROM budget_announcement_candidates GROUP BY status`)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	for rs.Next() {
		var st string
		var n int
		if err := rs.Scan(&st, &n); err != nil {
			return nil, err
		}
		out[st] = n
	}
	return out, rs.Err()
}

// Review approves (publishes) or rejects a pending candidate.
func (s *AnnouncementCandidateStore) Review(ctx context.Context, id int64, approve bool, note, reviewer string) error {
	status := "rejected"
	if approve {
		status = "approved"
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var body []byte
	err = tx.QueryRow(ctx, `UPDATE budget_announcement_candidates SET status = $2, review_note = $3, reviewed_by = $4, reviewed_at = now(), updated_at = now()
		WHERE id = $1 AND status = 'pending' RETURNING candidate`, id, status, truncate(strings.TrimSpace(note), 500), reviewer).Scan(&body)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrAnnouncementCandidateNotPending
	}
	if err != nil {
		return err
	}
	if approve {
		var c budgetdata.AnnouncementCandidate
		if err := json.Unmarshal(body, &c); err != nil {
			return err
		}
		if err := publishAnnouncement(ctx, tx, c); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
