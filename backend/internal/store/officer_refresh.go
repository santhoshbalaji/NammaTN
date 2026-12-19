package store

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Weekly officer refresh: who holds which post (police roster, district
// collectors, secretaries and department officers, heads of department,
// constitutional heads) is re-read every week from the same official public
// pages the manual syncs use. Each run records what changed so staff can
// check it. Phone numbers are not part of this: they are never stored and are
// fetched live from the official pages (6-hour cache).

// OfficerRefreshStore keeps the runs and their change lists.
type OfficerRefreshStore struct{ pool *pgxpool.Pool }

func NewOfficerRefreshStore(pool *pgxpool.Pool) *OfficerRefreshStore {
	return &OfficerRefreshStore{pool: pool}
}

func (s *OfficerRefreshStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS officer_refresh_runs (
			id          SERIAL PRIMARY KEY,
			trigger     TEXT NOT NULL DEFAULT 'weekly',
			started_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
			finished_at TIMESTAMPTZ,
			status      TEXT NOT NULL DEFAULT 'running', -- running | ok | partial | failed
			summary     JSONB NOT NULL DEFAULT '{}',
			error       TEXT NOT NULL DEFAULT '',
			changes     INTEGER NOT NULL DEFAULT 0,
			reviewed_at TIMESTAMPTZ,
			reviewed_by UUID REFERENCES users (id) ON DELETE SET NULL
		);
		CREATE TABLE IF NOT EXISTS officer_changes (
			id       SERIAL PRIMARY KEY,
			run_id   INTEGER NOT NULL REFERENCES officer_refresh_runs (id) ON DELETE CASCADE,
			source   TEXT NOT NULL,
			scope    TEXT NOT NULL,
			post     TEXT NOT NULL,
			change   TEXT NOT NULL, -- changed | added | removed
			old_name TEXT NOT NULL DEFAULT '',
			new_name TEXT NOT NULL DEFAULT ''
		);
		CREATE INDEX IF NOT EXISTS idx_officer_changes_run ON officer_changes (run_id);`)
	return err
}

// Roster sources, in display order.
const (
	RosterPolice         = "police"
	RosterCollector      = "collector"
	RosterDepartment     = "department"
	RosterHOD            = "hod"
	RosterConstitutional = "constitutional"
)

// RosterEntry is one person in one post.
type RosterEntry struct {
	Source string
	Scope  string // police office, district, or department
	Post   string
	Name   string
}

// OfficerChange is one difference between two roster snapshots.
type OfficerChange struct {
	Source  string `json:"source"`
	Scope   string `json:"scope"`
	Post    string `json:"post"`
	Change  string `json:"change"` // changed | added | removed
	OldName string `json:"oldName,omitempty"`
	NewName string `json:"newName,omitempty"`
}

// RosterSnapshot reads who currently holds which post.
func (s *OfficerRefreshStore) RosterSnapshot(ctx context.Context) ([]RosterEntry, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT 'police', pu.name,
		       po.designation || CASE WHEN COALESCE(po.station,'') NOT IN ('', pu.name) THEN ' · ' || po.station ELSE '' END,
		       po.name
		  FROM police_officers po JOIN police_units pu ON pu.id = po.unit_id
		UNION ALL
		SELECT 'collector', dc.district, dc.designation, dc.name FROM district_collectors dc
		UNION ALL
		SELECT 'department', d.name,
		       om.designation || CASE WHEN COALESCE(om.office,'') <> '' THEN ' · ' || om.office ELSE '' END,
		       om.name
		  FROM org_members om JOIN departments d ON d.id = om.department_id
		 WHERE COALESCE(TRIM(om.name),'') <> ''
		UNION ALL
		SELECT 'hod', d.name,
		       TRIM(BOTH ' ·' FROM COALESCE(h.designation,'') || ' · ' || COALESCE(h.organisation,'')),
		       h.name
		  FROM department_hods h JOIN departments d ON d.id = h.department_id
		UNION ALL
		SELECT 'constitutional', ch.office, COALESCE(ch.title,''), ch.name FROM constitutional_heads ch`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RosterEntry
	for rows.Next() {
		var e RosterEntry
		if err := rows.Scan(&e.Source, &e.Scope, &e.Post, &e.Name); err != nil {
			return nil, err
		}
		e.Name = strings.TrimSpace(e.Name)
		if e.Name != "" {
			out = append(out, e)
		}
	}
	return out, rows.Err()
}

func rosterNameKey(n string) string {
	return strings.Join(strings.Fields(strings.ToUpper(strings.ReplaceAll(n, ".", " "))), " ")
}

// DiffRoster compares two snapshots post by post. A post whose one holder was
// replaced by one new holder is "changed"; otherwise people who left a post are
// "removed" and people who joined it are "added". Names are compared ignoring
// case, dots and spacing, so a reformatted name is not a change.
func DiffRoster(before, after []RosterEntry) []OfficerChange {
	type postKey struct{ source, scope, post string }
	group := func(es []RosterEntry) map[postKey]map[string]string {
		m := map[postKey]map[string]string{}
		for _, e := range es {
			k := postKey{e.Source, e.Scope, e.Post}
			if m[k] == nil {
				m[k] = map[string]string{}
			}
			m[k][rosterNameKey(e.Name)] = e.Name
		}
		return m
	}
	b, a := group(before), group(after)
	keys := map[postKey]bool{}
	for k := range b {
		keys[k] = true
	}
	for k := range a {
		keys[k] = true
	}
	var out []OfficerChange
	for k := range keys {
		var gone, came []string
		for nk, n := range b[k] {
			if _, ok := a[k][nk]; !ok {
				gone = append(gone, n)
			}
		}
		for nk, n := range a[k] {
			if _, ok := b[k][nk]; !ok {
				came = append(came, n)
			}
		}
		sort.Strings(gone)
		sort.Strings(came)
		if len(gone) == 1 && len(came) == 1 {
			out = append(out, OfficerChange{k.source, k.scope, k.post, "changed", gone[0], came[0]})
			continue
		}
		for _, n := range gone {
			out = append(out, OfficerChange{Source: k.source, Scope: k.scope, Post: k.post, Change: "removed", OldName: n})
		}
		for _, n := range came {
			out = append(out, OfficerChange{Source: k.source, Scope: k.scope, Post: k.post, Change: "added", NewName: n})
		}
	}
	order := map[string]int{RosterPolice: 0, RosterCollector: 1, RosterDepartment: 2, RosterHOD: 3, RosterConstitutional: 4}
	// Within one post the order built above stays: removed, then added.
	sort.SliceStable(out, func(i, j int) bool {
		x, y := out[i], out[j]
		if x.Source != y.Source {
			return order[x.Source] < order[y.Source]
		}
		if x.Scope != y.Scope {
			return x.Scope < y.Scope
		}
		return x.Post < y.Post
	})
	return out
}

// OfficerRefreshRun is one refresh, newest first in listings.
type OfficerRefreshRun struct {
	ID         int            `json:"id"`
	Trigger    string         `json:"trigger"`
	StartedAt  time.Time      `json:"startedAt"`
	FinishedAt *time.Time     `json:"finishedAt,omitempty"`
	Status     string         `json:"status"`
	Summary    map[string]any `json:"summary"`
	Error      string         `json:"error,omitempty"`
	Changes    int            `json:"changes"`
	ReviewedAt *time.Time     `json:"reviewedAt,omitempty"`
}

// StartRun records a run as running and returns its id.
func (s *OfficerRefreshStore) StartRun(ctx context.Context, trigger string) (int, error) {
	var id int
	err := s.pool.QueryRow(ctx, `INSERT INTO officer_refresh_runs (trigger) VALUES ($1) RETURNING id`, trigger).Scan(&id)
	return id, err
}

// FinishRun stores the outcome and the change list. A run with nothing to
// review is marked reviewed at once.
func (s *OfficerRefreshStore) FinishRun(ctx context.Context, id int, status string, summary map[string]any, runErr string, changes []OfficerChange) error {
	js, err := json.Marshal(summary)
	if err != nil {
		return err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `
		UPDATE officer_refresh_runs SET finished_at = now(), status = $2, summary = $3::jsonb, error = $4, changes = $5,
		       reviewed_at = CASE WHEN $5 = 0 THEN now() ELSE NULL END
		 WHERE id = $1`, id, status, string(js), runErr, len(changes)); err != nil {
		return err
	}
	if len(changes) > 0 {
		rows := make([][]any, len(changes))
		for i, c := range changes {
			rows[i] = []any{id, c.Source, c.Scope, c.Post, c.Change, c.OldName, c.NewName}
		}
		if _, err := tx.CopyFrom(ctx, pgx.Identifier{"officer_changes"},
			[]string{"run_id", "source", "scope", "post", "change", "old_name", "new_name"}, pgx.CopyFromRows(rows)); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// AbandonRunning marks runs left "running" by a restart as failed.
func (s *OfficerRefreshStore) AbandonRunning(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `UPDATE officer_refresh_runs SET status = 'failed', finished_at = now(),
		error = 'interrupted by a restart' WHERE status = 'running'`)
	return err
}

// LastCompleted is when the newest run that read the sources finished (ok or
// partial); zero when none has.
func (s *OfficerRefreshStore) LastCompleted(ctx context.Context) (time.Time, error) {
	var t *time.Time
	err := s.pool.QueryRow(ctx, `SELECT max(finished_at) FROM officer_refresh_runs WHERE status IN ('ok','partial')`).Scan(&t)
	if err != nil || t == nil {
		return time.Time{}, err
	}
	return *t, nil
}

// Runs lists the newest runs.
func (s *OfficerRefreshStore) Runs(ctx context.Context, limit int) ([]OfficerRefreshRun, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, trigger, started_at, finished_at, status, summary::text, error, changes, reviewed_at
		  FROM officer_refresh_runs ORDER BY id DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []OfficerRefreshRun{}
	for rows.Next() {
		var r OfficerRefreshRun
		var js string
		if err := rows.Scan(&r.ID, &r.Trigger, &r.StartedAt, &r.FinishedAt, &r.Status, &js, &r.Error, &r.Changes, &r.ReviewedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(js), &r.Summary)
		out = append(out, r)
	}
	return out, rows.Err()
}

// Changes lists one run's changes in display order.
func (s *OfficerRefreshStore) Changes(ctx context.Context, runID int) ([]OfficerChange, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT source, scope, post, change, old_name, new_name FROM officer_changes WHERE run_id = $1
		 ORDER BY CASE source WHEN 'police' THEN 0 WHEN 'collector' THEN 1 WHEN 'department' THEN 2 WHEN 'hod' THEN 3 ELSE 4 END,
		          scope, post, id`, runID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []OfficerChange{}
	for rows.Next() {
		var c OfficerChange
		if err := rows.Scan(&c.Source, &c.Scope, &c.Post, &c.Change, &c.OldName, &c.NewName); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// ErrRunNotFound is returned for an unknown run id.
var ErrRunNotFound = errors.New("refresh run not found")

// MarkReviewed records that staff checked a run's changes.
func (s *OfficerRefreshStore) MarkReviewed(ctx context.Context, runID int, userID string) error {
	var uid any
	if userID != "" {
		uid = userID
	}
	tag, err := s.pool.Exec(ctx, `UPDATE officer_refresh_runs SET reviewed_at = now(), reviewed_by = $2
		WHERE id = $1 AND status <> 'running'`, runID, uid)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrRunNotFound
	}
	return nil
}
