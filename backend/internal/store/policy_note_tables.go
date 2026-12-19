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
	"nammatn/backend/internal/budgetyear"
)

// PolicyNoteStore holds tables read from departments' annual Policy Notes
// (tn.gov.in). Every table enters as a pending candidate and is public only
// after a staff member compares it with the PDF page and approves it — the
// owner's rule for Policy Note figures. A candidate whose content changes
// after review goes back to pending; nothing is ever published unchecked.
type PolicyNoteStore struct {
	pool *pgxpool.Pool
}

func NewPolicyNoteStore(pool *pgxpool.Pool) *PolicyNoteStore { return &PolicyNoteStore{pool: pool} }

// PolicyNoteCandidate is one extracted table, as imported (see budgetdata).
type PolicyNoteCandidate = budgetdata.PolicyNoteCandidate

// PolicyNoteTable is one table with its review state (the admin view).
type PolicyNoteTable struct {
	ID int64 `json:"id"`
	PolicyNoteCandidate
	Status     string     `json:"status"`
	ReviewNote string     `json:"reviewNote"`
	ReviewedBy string     `json:"reviewedBy"`
	ReviewedAt *time.Time `json:"reviewedAt"`
	CreatedAt  time.Time  `json:"createdAt"`
	// Resubmitted is true when the content changed after an earlier review.
	Resubmitted bool `json:"resubmitted"`
}

// PublishedPolicyNoteTable is an approved table as the public sees it (no
// reviewer identity, no extraction internals).
type PublishedPolicyNoteTable struct {
	ID                 int64      `json:"id"`
	NoteURL            string     `json:"noteUrl"`
	NoteYear           string     `json:"noteYear"`
	PDFPage            int        `json:"pdfPage"`
	PDFPageEnd         int        `json:"pdfPageEnd"`
	PrintedPage        string     `json:"printedPage"`
	Title              string     `json:"title"`
	TitleIsDescriptive bool       `json:"titleIsDescriptive"`
	Unit               string     `json:"unit"`
	Period             string     `json:"period"`
	Scope              string     `json:"scope"`
	Columns            []string   `json:"columns"`
	Rows               [][]string `json:"rows"`
	Notes              string     `json:"notes"`
	ReviewedAt         time.Time  `json:"reviewedAt"`
}

// ErrPolicyNoteNotPending is returned when a table was already reviewed or does not exist.
var ErrPolicyNoteNotPending = errors.New("policy note table is not pending")

func (s *PolicyNoteStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS policy_note_tables (
			id                   BIGSERIAL PRIMARY KEY,
			source_key           TEXT NOT NULL UNIQUE,
			content_hash         TEXT NOT NULL,
			department_slug      TEXT NOT NULL,
			note_url             TEXT NOT NULL,
			note_year            TEXT NOT NULL,
			pdf_page             INT NOT NULL,
			pdf_page_end         INT NOT NULL DEFAULT 0,
			printed_page         TEXT NOT NULL DEFAULT '',
			title                TEXT NOT NULL,
			title_is_descriptive BOOLEAN NOT NULL DEFAULT false,
			unit                 TEXT NOT NULL DEFAULT '',
			period               TEXT NOT NULL DEFAULT '',
			scope                TEXT NOT NULL DEFAULT '',
			columns              JSONB NOT NULL,
			rows                 JSONB NOT NULL,
			notes                TEXT NOT NULL DEFAULT '',
			source_text          TEXT NOT NULL DEFAULT '',
			checks               TEXT NOT NULL DEFAULT '',
			status               TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected')),
			resubmitted          BOOLEAN NOT NULL DEFAULT false,
			review_note          TEXT NOT NULL DEFAULT '',
			reviewed_by          TEXT NOT NULL DEFAULT '',
			reviewed_at          TIMESTAMPTZ,
			created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at           TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE INDEX IF NOT EXISTS policy_note_tables_dept_status ON policy_note_tables (department_slug, status);`)
	return err
}

// ImportCandidates adds new candidates as pending and sends a reviewed table
// back to pending when its content changed. Unchanged rows are left alone.
func (s *PolicyNoteStore) ImportCandidates(ctx context.Context, cs []PolicyNoteCandidate) (added, resubmitted int, err error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, 0, err
	}
	defer tx.Rollback(ctx)
	for _, c := range cs {
		if err := c.Validate(); err != nil {
			return 0, 0, err
		}
		cols, _ := json.Marshal(c.Columns)
		rows, _ := json.Marshal(c.Rows)
		var inserted, changed bool
		err := tx.QueryRow(ctx, `
			WITH prev AS (SELECT content_hash, status FROM policy_note_tables WHERE source_key = $1)
			INSERT INTO policy_note_tables (source_key, content_hash, department_slug, note_url, note_year, pdf_page, pdf_page_end,
				printed_page, title, title_is_descriptive, unit, period, scope, columns, rows, notes, source_text, checks)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18)
			ON CONFLICT (source_key) DO UPDATE SET
				content_hash = EXCLUDED.content_hash, department_slug = EXCLUDED.department_slug, note_url = EXCLUDED.note_url,
				note_year = EXCLUDED.note_year, pdf_page = EXCLUDED.pdf_page, pdf_page_end = EXCLUDED.pdf_page_end,
				printed_page = EXCLUDED.printed_page, title = EXCLUDED.title, title_is_descriptive = EXCLUDED.title_is_descriptive,
				unit = EXCLUDED.unit, period = EXCLUDED.period, scope = EXCLUDED.scope, columns = EXCLUDED.columns,
				rows = EXCLUDED.rows, notes = EXCLUDED.notes, source_text = EXCLUDED.source_text, checks = EXCLUDED.checks,
				resubmitted = policy_note_tables.resubmitted OR policy_note_tables.status <> 'pending', status = 'pending',
				review_note = '', reviewed_by = '', reviewed_at = NULL, updated_at = now()
			WHERE policy_note_tables.content_hash <> EXCLUDED.content_hash
			RETURNING (SELECT count(*) = 0 FROM prev), (SELECT count(*) = 1 FROM prev)`,
			c.Key(), c.Hash(), c.DepartmentSlug, c.NoteURL, c.NoteYear, c.PDFPage, c.PDFPageEnd, c.PrintedPage, c.Title,
			c.TitleIsDescriptive, c.Unit, c.Period, c.Scope, cols, rows, c.Notes, c.SourceText, c.Checks).Scan(&inserted, &changed)
		switch {
		case errors.Is(err, pgx.ErrNoRows): // unchanged
		case err != nil:
			return 0, 0, fmt.Errorf("import %q: %w", c.Title, err)
		case inserted:
			added++
		case changed:
			resubmitted++
		}
	}
	return added, resubmitted, tx.Commit(ctx)
}

const policyNoteCols = `id, department_slug, note_url, note_year, pdf_page, pdf_page_end, printed_page, title, title_is_descriptive,
	unit, period, scope, columns, rows, notes, source_text, checks, status, review_note, reviewed_by, reviewed_at, created_at, resubmitted`

func scanPolicyNote(row pgx.Row) (PolicyNoteTable, error) {
	var t PolicyNoteTable
	var cols, rows []byte
	err := row.Scan(&t.ID, &t.DepartmentSlug, &t.NoteURL, &t.NoteYear, &t.PDFPage, &t.PDFPageEnd, &t.PrintedPage, &t.Title,
		&t.TitleIsDescriptive, &t.Unit, &t.Period, &t.Scope, &cols, &rows, &t.Notes, &t.SourceText, &t.Checks, &t.Status,
		&t.ReviewNote, &t.ReviewedBy, &t.ReviewedAt, &t.CreatedAt, &t.Resubmitted)
	if err != nil {
		return t, err
	}
	if err := json.Unmarshal(cols, &t.Columns); err != nil {
		return t, err
	}
	return t, json.Unmarshal(rows, &t.Rows)
}

// List returns tables by status (and department when given), in note and
// page order — the order a reviewer reads them in.
func (s *PolicyNoteStore) List(ctx context.Context, status, department string) ([]PolicyNoteTable, error) {
	rs, err := s.pool.Query(ctx, `SELECT `+policyNoteCols+` FROM policy_note_tables
		WHERE status = $1 AND ($2 = '' OR department_slug = $2)
		ORDER BY department_slug, note_url, pdf_page, id`, status, department)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	out := []PolicyNoteTable{}
	for rs.Next() {
		t, err := scanPolicyNote(rs)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rs.Err()
}

// Counts returns the number of tables per status.
func (s *PolicyNoteStore) Counts(ctx context.Context) (map[string]int, error) {
	out := map[string]int{"pending": 0, "approved": 0, "rejected": 0}
	rs, err := s.pool.Query(ctx, `SELECT status, count(*) FROM policy_note_tables GROUP BY status`)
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

// Review approves or rejects a pending table.
func (s *PolicyNoteStore) Review(ctx context.Context, id int64, approve bool, note, reviewer string) error {
	status := "rejected"
	if approve {
		status = "approved"
	}
	tag, err := s.pool.Exec(ctx, `UPDATE policy_note_tables SET status = $2, review_note = $3, reviewed_by = $4, reviewed_at = now(), updated_at = now()
		WHERE id = $1 AND status = 'pending'`, id, status, truncate(strings.TrimSpace(note), 500), reviewer)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrPolicyNoteNotPending
	}
	return nil
}

// ApprovedForYear returns the approved tables that belong to budget year fy
// (every department when department is ""), in List order.
func (s *PolicyNoteStore) ApprovedForYear(ctx context.Context, department, fy string) ([]PolicyNoteTable, error) {
	ts, err := s.List(ctx, "approved", department)
	if err != nil {
		return nil, err
	}
	return policyNotesForYear(ts, fy), nil
}

// policyNotesForYear keeps, for each note (department and note code), the
// tables of its newest edition among budget year fy and the year before it. A
// note not yet tabled again therefore stays visible, labelled with its own
// year, for one year; once the new edition has an approved table the old one
// is dropped. An fy that is not a fiscal year matches nothing.
func policyNotesForYear(ts []PolicyNoteTable, fy string) []PolicyNoteTable {
	out := []PolicyNoteTable{}
	previous, err := budgetyear.Previous(fy)
	if err != nil {
		return out
	}
	series := func(t PolicyNoteTable) string { return t.DepartmentSlug + "|" + budgetdata.PolicyNoteCode(t.NoteURL) }
	newest := map[string]string{}
	for _, t := range ts {
		// "YYYY-YY" years order as strings.
		if (t.NoteYear == fy || t.NoteYear == previous) && t.NoteYear > newest[series(t)] {
			newest[series(t)] = t.NoteYear
		}
	}
	for _, t := range ts {
		if t.NoteYear == newest[series(t)] {
			out = append(out, t)
		}
	}
	return out
}

// Published returns a department's approved tables for budget year fy.
func (s *PolicyNoteStore) Published(ctx context.Context, department, fy string) ([]PublishedPolicyNoteTable, error) {
	ts, err := s.ApprovedForYear(ctx, department, fy)
	if err != nil {
		return nil, err
	}
	out := make([]PublishedPolicyNoteTable, 0, len(ts))
	for _, t := range ts {
		p := PublishedPolicyNoteTable{
			ID: t.ID, NoteURL: t.NoteURL, NoteYear: t.NoteYear, PDFPage: t.PDFPage, PDFPageEnd: t.PDFPageEnd,
			PrintedPage: t.PrintedPage, Title: t.Title, TitleIsDescriptive: t.TitleIsDescriptive, Unit: t.Unit,
			Period: t.Period, Scope: t.Scope, Columns: t.Columns, Rows: t.Rows, Notes: t.Notes,
		}
		if t.ReviewedAt != nil {
			p.ReviewedAt = *t.ReviewedAt
		}
		out = append(out, p)
	}
	return out, nil
}
