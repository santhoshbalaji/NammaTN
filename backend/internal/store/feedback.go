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

// ProductFeedbackStore keeps feedback about NammaTN separate from civic issue
// reports and from the UGC moderation queue. Feedback is private to the NammaTN
// team; it is never published or routed to a government office.
type ProductFeedbackStore struct {
	pool *pgxpool.Pool
}

func NewProductFeedbackStore(pool *pgxpool.Pool) *ProductFeedbackStore {
	return &ProductFeedbackStore{pool: pool}
}

var ErrFeedbackNotFound = errors.New("feedback not found")

func (s *ProductFeedbackStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS product_feedback (
			id              BIGSERIAL PRIMARY KEY,
			reference_code  TEXT NOT NULL UNIQUE,
			idempotency_key UUID NOT NULL UNIQUE,
			user_id         UUID REFERENCES users (id) ON DELETE SET NULL,
			category        TEXT NOT NULL CHECK (category IN ('bug','suggestion','content_correction','accessibility','other')),
			rating          SMALLINT NOT NULL CHECK (rating BETWEEN 1 AND 5),
			message         TEXT NOT NULL,
			page_path       TEXT NOT NULL DEFAULT '/',
			locale          TEXT NOT NULL DEFAULT 'en' CHECK (locale IN ('en','ta')),
			allow_contact   BOOLEAN NOT NULL DEFAULT false,
			status          TEXT NOT NULL DEFAULT 'new' CHECK (status IN ('new','reviewing','planned','resolved','closed')),
			priority        TEXT NOT NULL DEFAULT 'normal' CHECK (priority IN ('low','normal','high')),
			admin_response  TEXT NOT NULL DEFAULT '',
			admin_note      TEXT NOT NULL DEFAULT '',
			reviewed_by     UUID REFERENCES users (id) ON DELETE SET NULL,
			reviewed_at     TIMESTAMPTZ,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE INDEX IF NOT EXISTS idx_product_feedback_status_created
			ON product_feedback (status, created_at DESC);
		CREATE INDEX IF NOT EXISTS idx_product_feedback_user_created
			ON product_feedback (user_id, created_at DESC) WHERE user_id IS NOT NULL;
	`)
	return err
}

type CreateProductFeedbackInput struct {
	ReferenceCode  string
	IdempotencyKey string
	UserID         string
	Category       string
	Rating         int
	Message        string
	PagePath       string
	Locale         string
	AllowContact   bool
}

type ProductFeedbackReceipt struct {
	ID            int64     `json:"id"`
	ReferenceCode string    `json:"referenceCode"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"createdAt"`
	SignedIn      bool      `json:"signedIn"`
}

// Create is idempotent on the client-supplied UUID. A retry returns the
// original receipt without duplicating the feedback or changing its contents.
func (s *ProductFeedbackStore) Create(ctx context.Context, in CreateProductFeedbackInput) (*ProductFeedbackReceipt, error) {
	var userID any
	if in.UserID != "" {
		userID = in.UserID
	}
	var out ProductFeedbackReceipt
	err := s.pool.QueryRow(ctx, `
		INSERT INTO product_feedback (
			reference_code, idempotency_key, user_id, category, rating,
			message, page_path, locale, allow_contact
		) VALUES ($1, $2::uuid, $3::uuid, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (idempotency_key) DO UPDATE
		SET idempotency_key = product_feedback.idempotency_key
		RETURNING id, reference_code, status, created_at, user_id IS NOT NULL`,
		in.ReferenceCode, in.IdempotencyKey, userID, in.Category, in.Rating,
		in.Message, in.PagePath, in.Locale, in.AllowContact,
	).Scan(&out.ID, &out.ReferenceCode, &out.Status, &out.CreatedAt, &out.SignedIn)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ProductFeedbackMine is the citizen-safe view. It intentionally excludes the
// private admin note and reviewer identity.
type ProductFeedbackMine struct {
	ID            int64     `json:"id"`
	ReferenceCode string    `json:"referenceCode"`
	Category      string    `json:"category"`
	Rating        int       `json:"rating"`
	Message       string    `json:"message"`
	PagePath      string    `json:"pagePath"`
	Locale        string    `json:"locale"`
	Status        string    `json:"status"`
	Priority      string    `json:"priority"`
	AdminResponse string    `json:"adminResponse,omitempty"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

func (s *ProductFeedbackStore) ListMine(ctx context.Context, userID string) ([]ProductFeedbackMine, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, reference_code, category, rating, message, page_path, locale,
		       status, priority, admin_response, created_at, updated_at
		FROM product_feedback
		WHERE user_id = $1::uuid
		ORDER BY created_at DESC
		LIMIT 50`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ProductFeedbackMine{}
	for rows.Next() {
		var item ProductFeedbackMine
		if err := rows.Scan(
			&item.ID, &item.ReferenceCode, &item.Category, &item.Rating,
			&item.Message, &item.PagePath, &item.Locale, &item.Status,
			&item.Priority, &item.AdminResponse, &item.CreatedAt, &item.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

type ProductFeedbackAdminItem struct {
	ID              int64      `json:"id"`
	ReferenceCode   string     `json:"referenceCode"`
	Category        string     `json:"category"`
	Rating          int        `json:"rating"`
	Message         string     `json:"message"`
	PagePath        string     `json:"pagePath"`
	Locale          string     `json:"locale"`
	AllowContact    bool       `json:"allowContact"`
	Status          string     `json:"status"`
	Priority        string     `json:"priority"`
	AdminResponse   string     `json:"adminResponse"`
	AdminNote       string     `json:"adminNote"`
	UserID          string     `json:"userId,omitempty"`
	UserDisplayName string     `json:"userDisplayName,omitempty"`
	UserEmail       string     `json:"userEmail,omitempty"`
	ReviewedBy      string     `json:"reviewedBy,omitempty"`
	ReviewerName    string     `json:"reviewerName,omitempty"`
	ReviewedAt      *time.Time `json:"reviewedAt,omitempty"`
	CreatedAt       time.Time  `json:"createdAt"`
	UpdatedAt       time.Time  `json:"updatedAt"`
}

const productFeedbackAdminSelect = `
	SELECT pf.id, pf.reference_code, pf.category, pf.rating, pf.message,
	       pf.page_path, pf.locale, pf.allow_contact, pf.status, pf.priority,
	       pf.admin_response, pf.admin_note, COALESCE(pf.user_id::text, ''),
	       COALESCE(u.display_name, ''),
	       CASE WHEN pf.allow_contact THEN COALESCE(u.email, '') ELSE '' END,
	       COALESCE(pf.reviewed_by::text, ''), COALESCE(reviewer.display_name, reviewer.email, ''),
	       pf.reviewed_at, pf.created_at, pf.updated_at
	FROM product_feedback pf
	LEFT JOIN users u ON u.id = pf.user_id
	LEFT JOIN users reviewer ON reviewer.id = pf.reviewed_by`

func scanProductFeedbackAdmin(row pgx.Row) (ProductFeedbackAdminItem, error) {
	var item ProductFeedbackAdminItem
	err := row.Scan(
		&item.ID, &item.ReferenceCode, &item.Category, &item.Rating, &item.Message,
		&item.PagePath, &item.Locale, &item.AllowContact, &item.Status, &item.Priority,
		&item.AdminResponse, &item.AdminNote, &item.UserID, &item.UserDisplayName,
		&item.UserEmail, &item.ReviewedBy, &item.ReviewerName, &item.ReviewedAt,
		&item.CreatedAt, &item.UpdatedAt,
	)
	return item, err
}

type ProductFeedbackAdminFilter struct {
	Status   string
	Category string
	Identity string
	Query    string
	Rating   int
	Limit    int
	Offset   int
}

type ProductFeedbackAdminPage struct {
	Items  []ProductFeedbackAdminItem `json:"items"`
	Total  int                        `json:"total"`
	Limit  int                        `json:"limit"`
	Offset int                        `json:"offset"`
}

func normalizeFeedbackPage(limit, offset int) (int, int) {
	if limit <= 0 {
		limit = 40
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}

func (s *ProductFeedbackStore) ListAdmin(ctx context.Context, filter ProductFeedbackAdminFilter) (*ProductFeedbackAdminPage, error) {
	limit, offset := normalizeFeedbackPage(filter.Limit, filter.Offset)
	identity := ""
	switch filter.Identity {
	case "signed_in", "anonymous":
		identity = filter.Identity
	}
	query := strings.TrimSpace(filter.Query)
	where := `
		WHERE ($1 = '' OR pf.status = $1)
		  AND ($2 = '' OR pf.category = $2)
		  AND ($3 = 0 OR pf.rating = $3)
		  AND ($4 = '' OR ($4 = 'signed_in' AND pf.user_id IS NOT NULL) OR ($4 = 'anonymous' AND pf.user_id IS NULL))
		  AND ($5 = '' OR pf.reference_code ILIKE '%' || $5 || '%' OR pf.message ILIKE '%' || $5 || '%'
		       OR COALESCE(u.display_name, '') ILIKE '%' || $5 || '%'
		       OR (pf.allow_contact AND COALESCE(u.email, '') ILIKE '%' || $5 || '%'))`
	args := []any{filter.Status, filter.Category, filter.Rating, identity, query}

	var total int
	countSQL := `SELECT COUNT(*) FROM product_feedback pf LEFT JOIN users u ON u.id = pf.user_id ` + where
	if err := s.pool.QueryRow(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, err
	}

	listArgs := append(args, limit, offset)
	rows, err := s.pool.Query(ctx, productFeedbackAdminSelect+where+`
		ORDER BY
		  CASE pf.priority WHEN 'high' THEN 0 WHEN 'normal' THEN 1 ELSE 2 END,
		  CASE pf.status WHEN 'new' THEN 0 WHEN 'reviewing' THEN 1 WHEN 'planned' THEN 2 ELSE 3 END,
		  pf.created_at DESC
		LIMIT $6 OFFSET $7`, listArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ProductFeedbackAdminItem{}
	for rows.Next() {
		item, err := scanProductFeedbackAdmin(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return &ProductFeedbackAdminPage{Items: items, Total: total, Limit: limit, Offset: offset}, nil
}

type ProductFeedbackSummary struct {
	Total         int     `json:"total"`
	New           int     `json:"new"`
	Reviewing     int     `json:"reviewing"`
	Planned       int     `json:"planned"`
	Resolved      int     `json:"resolved"`
	Closed        int     `json:"closed"`
	LastSevenDays int     `json:"lastSevenDays"`
	AverageRating float64 `json:"averageRating"`
}

func (s *ProductFeedbackStore) Summary(ctx context.Context) (*ProductFeedbackSummary, error) {
	var out ProductFeedbackSummary
	err := s.pool.QueryRow(ctx, `
		SELECT COUNT(*)::int,
		       COUNT(*) FILTER (WHERE status = 'new')::int,
		       COUNT(*) FILTER (WHERE status = 'reviewing')::int,
		       COUNT(*) FILTER (WHERE status = 'planned')::int,
		       COUNT(*) FILTER (WHERE status = 'resolved')::int,
		       COUNT(*) FILTER (WHERE status = 'closed')::int,
		       COUNT(*) FILTER (WHERE created_at >= now() - interval '7 days')::int,
		       COALESCE(ROUND(AVG(rating)::numeric, 1), 0)::float8
		FROM product_feedback`).Scan(
		&out.Total, &out.New, &out.Reviewing, &out.Planned,
		&out.Resolved, &out.Closed, &out.LastSevenDays, &out.AverageRating,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

type UpdateProductFeedbackInput struct {
	Status        *string
	Priority      *string
	AdminResponse *string
	AdminNote     *string
	ReviewedBy    string
}

type ProductFeedbackChange struct {
	Before ProductFeedbackAdminItem
	After  ProductFeedbackAdminItem
}

// UpdateAdmin locks the record while merging the PATCH fields, ensuring the
// caller can reliably decide whether a citizen notification is needed.
func (s *ProductFeedbackStore) UpdateAdmin(ctx context.Context, id int64, in UpdateProductFeedbackInput) (*ProductFeedbackChange, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	before, err := scanProductFeedbackAdmin(tx.QueryRow(ctx,
		productFeedbackAdminSelect+` WHERE pf.id = $1 FOR UPDATE OF pf`, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrFeedbackNotFound
		}
		return nil, err
	}

	status, priority := before.Status, before.Priority
	response, note := before.AdminResponse, before.AdminNote
	if in.Status != nil {
		status = strings.TrimSpace(*in.Status)
	}
	if in.Priority != nil {
		priority = strings.TrimSpace(*in.Priority)
	}
	if in.AdminResponse != nil {
		response = strings.TrimSpace(*in.AdminResponse)
	}
	if in.AdminNote != nil {
		note = strings.TrimSpace(*in.AdminNote)
	}

	if _, err := tx.Exec(ctx, `
		UPDATE product_feedback
		SET status = $2, priority = $3, admin_response = $4, admin_note = $5,
		    reviewed_by = $6::uuid, reviewed_at = now(), updated_at = now()
		WHERE id = $1`, id, status, priority, response, note, in.ReviewedBy); err != nil {
		return nil, fmt.Errorf("update product feedback: %w", err)
	}
	after, err := scanProductFeedbackAdmin(tx.QueryRow(ctx, productFeedbackAdminSelect+` WHERE pf.id = $1`, id))
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &ProductFeedbackChange{Before: before, After: after}, nil
}
