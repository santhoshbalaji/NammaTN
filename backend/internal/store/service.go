package store

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ServiceStore adds the government-side "Right to Service" workflow on top of the
// citizen issue: a department official moves an issue through a service lifecycle
// (received → acknowledged → in_progress → resolved/rejected) under a per-category
// SLA, with breach escalation — running ALONGSIDE the community verification, not
// replacing it.
type ServiceStore struct {
	pool *pgxpool.Pool
}

func NewServiceStore(pool *pgxpool.Pool) *ServiceStore { return &ServiceStore{pool: pool} }

var ErrInvalidServiceStatus = errors.New("invalid service status")

var validServiceStatus = map[string]bool{
	"received": true, "acknowledged": true, "in_progress": true, "resolved": true, "rejected": true,
	// action_taken is the police-track stage between in_progress and resolved,
	// folded into the canonical service track in Phase 3 so police act through the
	// same workflow as every other department (with FIR/audit/women-safety as
	// extensions handled by the service handler).
	"action_taken": true,
}

// slaDaysByCategory is the Right-to-Service deadline (in days) per issue category,
// with a sensible default. These mirror typical TN service deadlines.
var slaDaysByCategory = map[string]int{
	"streetlights": 7, "garbage-sanitation": 7, "water-supply": 15, "drainage-sewage": 21,
	"roads-potholes": 21, "potholes": 21, "electricity": 7, "public-safety-hazards": 7,
	"women-safety": 3, "corruption-bribery": 60, "stray-animals": 14, "encroachment": 30,
	// Highways & Minor Ports / Public Works taxonomy. Flooding is seasonal-urgent;
	// dam/canal faults are safety-critical; the rest follow the 30-day default but
	// are listed explicitly so the pledge is deliberate, not a fallback.
	"flooding-drainage": 7, "road-safety": 14, "dams-canals": 15,
	"bridges-flyovers": 30, "water-bodies": 30, "govt-buildings": 30, "port-facilities": 30,
	// Natural Resources. Illegal mining / riverbed sand extraction is time-sensitive
	// (evidence and the material both vanish fast), so enforcement is pledged short.
	"mining-quarrying": 7,
}

func slaForCategory(slug string) int {
	if d, ok := slaDaysByCategory[slug]; ok {
		return d
	}
	return 30
}

// ServiceState is the government-side status of one issue.
type ServiceState struct {
	IssueID          int        `json:"issueId"`
	ServiceStatus    string     `json:"serviceStatus"`
	ServiceNote      string     `json:"serviceNote,omitempty"`
	AcknowledgedAt   *time.Time `json:"acknowledgedAt,omitempty"`
	SLADays          *int       `json:"slaDays,omitempty"`
	SLADueAt         *time.Time `json:"slaDueAt,omitempty"`
	ResolvedAt       *time.Time `json:"resolvedAt,omitempty"`
	EscalatedAt      *time.Time `json:"escalatedAt,omitempty"`
	ServiceUpdatedBy string     `json:"serviceUpdatedBy,omitempty"`
	CitizenRating    *int       `json:"citizenRating,omitempty"`
	SLAState         string     `json:"slaState"`           // open|on_time|due_soon|breached|resolved|rejected
	DaysLeft         *int       `json:"daysLeft,omitempty"` // negative when breached
}

func (s *ServiceStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS service_status      TEXT NOT NULL DEFAULT 'received';
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS service_note        TEXT NOT NULL DEFAULT '';
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS acknowledged_at     TIMESTAMPTZ;
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS sla_days            INTEGER;
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS sla_due_at          TIMESTAMPTZ;
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS service_resolved_at TIMESTAMPTZ;
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS escalated_at        TIMESTAMPTZ;
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS service_updated_by  TEXT NOT NULL DEFAULT '';
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS citizen_rating      INTEGER;

		-- Phase 3 convergence: fold the historical police_status track onto the
		-- canonical service_status. police_status values (acknowledged | in_progress |
		-- action_taken | resolved) are all valid service statuses; copy them (plus the
		-- first-transition timestamps) where the service track was never set. Runs once
		-- and is idempotent (after the copy, service_status is no longer 'received').
		-- The police_* columns are created earlier by IssueStore.EnsureSchema.
		UPDATE issues SET
			service_status      = police_status,
			acknowledged_at     = COALESCE(acknowledged_at, police_acknowledged_at),
			service_resolved_at = COALESCE(service_resolved_at, police_resolved_at)
		WHERE COALESCE(police_status, '') <> '' AND service_status = 'received';

		-- issue_status_events is the append-only journal of every canonical
		-- service-status transition (mirrors the police_action_log pattern), so
		-- future analytics can compute time-in-state, reopens, and per-actor
		-- attribution instead of relying on the overwritten current-state columns.
		CREATE TABLE IF NOT EXISTS issue_status_events (
			id             BIGSERIAL PRIMARY KEY,
			issue_id       INTEGER NOT NULL REFERENCES issues(id) ON DELETE CASCADE,
			from_status    TEXT NOT NULL DEFAULT '',
			to_status      TEXT NOT NULL,
			actor_user_id  UUID,
			actor_channel  TEXT NOT NULL DEFAULT 'department',
			note           TEXT NOT NULL DEFAULT '',
			created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE INDEX IF NOT EXISTS idx_ise_issue ON issue_status_events(issue_id, created_at);
		CREATE INDEX IF NOT EXISTS idx_ise_actor ON issue_status_events(actor_user_id);

		-- Phase 4: speeds any "open issues by SLA due date" scan (Portal/Official
		-- insights, hotspots, breach checks) without indexing rows that will never
		-- be queried by sla_due_at again once resolved/rejected.
		CREATE INDEX IF NOT EXISTS idx_issues_sla_open ON issues (sla_due_at)
			WHERE service_status NOT IN ('resolved','rejected');`)
	if err != nil {
		return err
	}
	s.backfillStatusEvents(ctx)
	return nil
}

// backfillStatusEvents seeds issue_status_events from existing state columns the
// first time this boots against data that predates the journal, so history isn't
// empty. It is guarded so it only ever runs once (the table starts empty) and is
// defensive: a failure here must never fail boot, since the journal is additive
// analytics, not the source of truth for current state.
func (s *ServiceStore) backfillStatusEvents(ctx context.Context) {
	var alreadySeeded bool
	if err := s.pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM issue_status_events)`).Scan(&alreadySeeded); err != nil {
		log.Printf("issue_status_events backfill: could not check seed state: %v", err)
		return
	}
	if alreadySeeded {
		return
	}
	if _, err := s.pool.Exec(ctx, `
		INSERT INTO issue_status_events (issue_id, from_status, to_status, actor_channel, created_at)
		SELECT id, 'received', 'acknowledged', 'department', acknowledged_at
		FROM issues WHERE acknowledged_at IS NOT NULL;`); err != nil {
		log.Printf("issue_status_events backfill (acknowledged): %v", err)
	}
	if _, err := s.pool.Exec(ctx, `
		INSERT INTO issue_status_events (issue_id, from_status, to_status, actor_channel, created_at)
		SELECT id, COALESCE(NULLIF(service_status, 'resolved'), 'in_progress'), 'resolved', 'department', service_resolved_at
		FROM issues WHERE service_resolved_at IS NOT NULL;`); err != nil {
		log.Printf("issue_status_events backfill (resolved): %v", err)
	}
	// police_action_log is owned by PoliceActionLogStore, which boots after this
	// store — on a fresh database the table may not exist yet this run, so a plain
	// SELECT would fail to even plan. Guard with a dynamic DO block keyed off
	// to_regclass so a first boot is a harmless no-op; a later reboot (once the
	// table exists) picks it up — unless alreadySeeded is already true by then,
	// in which case this whole backfill short-circuits before reaching here.
	if _, err := s.pool.Exec(ctx, `
		DO $$
		BEGIN
			IF to_regclass('police_action_log') IS NOT NULL THEN
				INSERT INTO issue_status_events (issue_id, to_status, actor_user_id, actor_channel, note, created_at)
				SELECT issue_id, action, user_id, 'police', note, created_at
				FROM police_action_log;
			END IF;
		END $$;`); err != nil {
		log.Printf("issue_status_events backfill (police_action_log): %v", err)
	}
}

func deriveSLA(status string, due *time.Time, now time.Time) (string, *int) {
	switch status {
	case "resolved":
		return "resolved", nil
	case "rejected":
		return "rejected", nil
	}
	if due == nil {
		return "open", nil
	}
	days := int(due.Sub(now).Hours() / 24)
	if now.After(*due) {
		return "breached", &days
	}
	if due.Sub(now) < 72*time.Hour {
		return "due_soon", &days
	}
	return "on_time", &days
}

// IssueContext is the minimal routing info a status change needs.
type IssueContext struct {
	DepartmentSlug string
	CategorySlug   string
	ReporterUserID string
}

func (s *ServiceStore) issueContext(ctx context.Context, issueID int) (*IssueContext, error) {
	var c IssueContext
	var dept, cat, reporter *string
	err := s.pool.QueryRow(ctx, `
		SELECT i.department_slug, cat.slug, i.reporter_user_id::text
		FROM issues i LEFT JOIN issue_categories cat ON cat.id = i.category_id
		WHERE i.id = $1`, issueID).Scan(&dept, &cat, &reporter)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if dept != nil {
		c.DepartmentSlug = *dept
	}
	if cat != nil {
		c.CategorySlug = *cat
	}
	if reporter != nil {
		c.ReporterUserID = *reporter
	}
	return &c, nil
}

// SetStatus transitions an issue's service status. On first acknowledgement it
// starts the SLA clock from the category deadline; on resolution it stamps the
// resolved time; if the deadline has already passed it flags an escalation.
// Authorization (department scope) is enforced by the caller. actorChannel
// records which workspace drove the transition (department | health | police |
// admin) and is journaled alongside the transition in issue_status_events.
func (s *ServiceStore) SetStatus(ctx context.Context, issueID int, status, note, actorUserID, actorChannel string) (*ServiceState, *IssueContext, bool, error) {
	if !validServiceStatus[status] {
		return nil, nil, false, ErrInvalidServiceStatus
	}
	ictx, err := s.issueContext(ctx, issueID)
	if err != nil {
		return nil, nil, false, err
	}

	var fromStatus string
	var ackAt, slaDue, esc *time.Time
	var slaDays *int
	if err := s.pool.QueryRow(ctx,
		`SELECT COALESCE(service_status,'received'), acknowledged_at, sla_days, sla_due_at, escalated_at FROM issues WHERE id = $1`, issueID).
		Scan(&fromStatus, &ackAt, &slaDays, &slaDue, &esc); err != nil {
		return nil, nil, false, err
	}

	now := time.Now()
	if status == "acknowledged" && ackAt == nil {
		ackAt = &now
		d := slaForCategory(ictx.CategorySlug)
		slaDays = &d
		due := now.AddDate(0, 0, d)
		slaDue = &due
	}
	var resolvedAt *time.Time
	if status == "resolved" {
		resolvedAt = &now
	}
	newlyEscalated := false
	if esc == nil && slaDue != nil && now.After(*slaDue) && status != "resolved" && status != "rejected" {
		esc = &now
		newlyEscalated = true
	}

	var actorArg any
	if actorUserID != "" {
		actorArg = actorUserID
	}
	_, err = s.pool.Exec(ctx, `
		UPDATE issues SET
			service_status = $2,
			service_note = $3,
			acknowledged_at = $4,
			sla_days = $5,
			sla_due_at = $6,
			service_resolved_at = COALESCE($7, service_resolved_at),
			escalated_at = $8,
			service_updated_by = COALESCE((SELECT display_name FROM users WHERE id = $9::uuid), service_updated_by),
			updated_at = now()
		WHERE id = $1`,
		issueID, status, note, ackAt, slaDays, slaDue, resolvedAt, esc, actorArg)
	if err != nil {
		return nil, nil, false, err
	}

	if actorChannel == "" {
		actorChannel = "department"
	}
	if _, jerr := s.pool.Exec(ctx, `
		INSERT INTO issue_status_events (issue_id, from_status, to_status, actor_user_id, actor_channel, note)
		VALUES ($1, $2, $3, $4::uuid, $5, $6)`,
		issueID, fromStatus, status, actorArg, actorChannel, note); jerr != nil {
		// The journal is additive analytics, not the source of truth for current
		// state (that's the issues row, already committed above) — log and continue
		// rather than fail the whole status change on a journaling hiccup.
		log.Printf("issue_status_events insert (issue %d): %v", issueID, jerr)
	}

	st, err := s.GetState(ctx, issueID)
	return st, ictx, newlyEscalated, err
}

func (s *ServiceStore) GetState(ctx context.Context, issueID int) (*ServiceState, error) {
	var st ServiceState
	st.IssueID = issueID
	err := s.pool.QueryRow(ctx, `
		SELECT COALESCE(service_status,'received'), COALESCE(service_note,''),
		       acknowledged_at, sla_days, sla_due_at, service_resolved_at, escalated_at,
		       COALESCE(service_updated_by,''), citizen_rating
		FROM issues WHERE id = $1`, issueID).Scan(
		&st.ServiceStatus, &st.ServiceNote, &st.AcknowledgedAt, &st.SLADays, &st.SLADueAt,
		&st.ResolvedAt, &st.EscalatedAt, &st.ServiceUpdatedBy, &st.CitizenRating)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	st.SLAState, st.DaysLeft = deriveSLA(st.ServiceStatus, st.SLADueAt, time.Now())
	return &st, nil
}

// SubmitFeedback records the reporter's satisfaction rating (1–5) once the
// department marks the issue resolved.
func (s *ServiceStore) SubmitFeedback(ctx context.Context, issueID, rating int, userID string) (*ServiceState, error) {
	if rating < 1 || rating > 5 {
		return nil, errors.New("rating must be between 1 and 5")
	}
	// Only the reporter may rate their own grievance.
	tag, err := s.pool.Exec(ctx,
		`UPDATE issues SET citizen_rating = $2 WHERE id = $1 AND reporter_user_id = $3::uuid`, issueID, rating, userID)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrNotFound
	}
	return s.GetState(ctx, issueID)
}

// SLASummary aggregates the Right-to-Service position across all grievances —
// used by the restricted CM dashboard.
type SLASummary struct {
	Total     int     `json:"total"`
	Open      int     `json:"open"` // received, not yet acknowledged
	OnTime    int     `json:"onTime"`
	DueSoon   int     `json:"dueSoon"`
	Breached  int     `json:"breached"`
	Resolved  int     `json:"resolved"`
	Rejected  int     `json:"rejected"`
	AvgRating float64 `json:"avgRating"`
}

func (s *ServiceStore) SLASummary(ctx context.Context) (*SLASummary, error) {
	var sm SLASummary
	err := s.pool.QueryRow(ctx, `
		SELECT
			COUNT(*),
			COUNT(*) FILTER (WHERE service_status NOT IN ('resolved','rejected') AND sla_due_at IS NULL),
			COUNT(*) FILTER (WHERE service_status NOT IN ('resolved','rejected') AND sla_due_at IS NOT NULL AND sla_due_at >= now() + interval '3 days'),
			COUNT(*) FILTER (WHERE service_status NOT IN ('resolved','rejected') AND sla_due_at IS NOT NULL AND sla_due_at >= now() AND sla_due_at < now() + interval '3 days'),
			COUNT(*) FILTER (WHERE service_status NOT IN ('resolved','rejected') AND sla_due_at IS NOT NULL AND sla_due_at < now()),
			COUNT(*) FILTER (WHERE service_status = 'resolved'),
			COUNT(*) FILTER (WHERE service_status = 'rejected'),
			COALESCE(AVG(citizen_rating), 0)
		FROM issues`).Scan(
		&sm.Total, &sm.Open, &sm.OnTime, &sm.DueSoon, &sm.Breached, &sm.Resolved, &sm.Rejected, &sm.AvgRating)
	if err != nil {
		return nil, err
	}
	return &sm, nil
}

// Breach is one overdue issue surfaced by a sweep.
type Breach struct {
	IssueID        int
	DepartmentSlug string
	CategorySlug   string
	ReporterUserID string
}

// SweepBreaches flags every overdue, unresolved issue as escalated and returns
// the freshly-escalated ones so the caller can notify the department leads.
func (s *ServiceStore) SweepBreaches(ctx context.Context) ([]Breach, error) {
	// Category is looked up via a correlated subquery, not a FROM-join: an inner
	// join silently drops overdue issues whose category_id is NULL or dangling, so
	// those breaches would never escalate. The subquery escalates every overdue,
	// unresolved issue and leaves the category slug empty when there is no match.
	rows, err := s.pool.Query(ctx, `
		UPDATE issues i SET escalated_at = now()
		WHERE i.escalated_at IS NULL AND i.sla_due_at IS NOT NULL AND i.sla_due_at < now()
		  AND i.service_status NOT IN ('resolved','rejected')
		RETURNING i.id, COALESCE(i.department_slug,''),
			COALESCE((SELECT slug FROM issue_categories cat WHERE cat.id = i.category_id), ''),
			COALESCE(i.reporter_user_id::text,'')`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Breach
	for rows.Next() {
		var b Breach
		if err := rows.Scan(&b.IssueID, &b.DepartmentSlug, &b.CategorySlug, &b.ReporterUserID); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}
