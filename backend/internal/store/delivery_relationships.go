package store

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DeliveryRecordRelationship is an editorially reviewed connection between two
// records in the commitments, budget-announcements and schemes registers. The
// records remain independent: this relationship must never be used to add their
// financial values together.
type DeliveryRecordRelationship struct {
	ID               int64      `json:"id"`
	FiscalYear       string     `json:"fiscalYear"`
	SourceType       string     `json:"sourceType"`
	SourceID         string     `json:"sourceId"`
	SourceLabel      string     `json:"sourceLabel,omitempty"`
	TargetType       string     `json:"targetType"`
	TargetID         string     `json:"targetId"`
	TargetLabel      string     `json:"targetLabel,omitempty"`
	RelationshipType string     `json:"relationshipType"`
	Confidence       string     `json:"confidence"`
	MatchBasis       string     `json:"matchBasis"`
	SourceURL        string     `json:"sourceUrl"`
	SourceReference  string     `json:"sourceReference,omitempty"`
	Note             string     `json:"note,omitempty"`
	ReviewedBy       string     `json:"reviewedBy,omitempty"`
	ReviewedAt       *time.Time `json:"reviewedAt,omitempty"`
	CreatedAt        time.Time  `json:"createdAt"`
	UpdatedAt        time.Time  `json:"updatedAt"`
}

type DeliveryRecordRelationshipInput struct {
	FiscalYear       string
	SourceType       string
	SourceID         string
	TargetType       string
	TargetID         string
	RelationshipType string
	Confidence       string
	MatchBasis       string
	SourceURL        string
	SourceReference  string
	Note             string
	ReviewedBy       string
}

type DeliveryRelationshipStore struct {
	pool *pgxpool.Pool
}

func NewDeliveryRelationshipStore(pool *pgxpool.Pool) *DeliveryRelationshipStore {
	return &DeliveryRelationshipStore{pool: pool}
}

func (s *DeliveryRelationshipStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS delivery_record_relationships (
			id                BIGSERIAL PRIMARY KEY,
			fiscal_year       TEXT NOT NULL,
			source_type       TEXT NOT NULL CHECK (source_type IN ('commitment','budget_announcement','scheme')),
			source_id         TEXT NOT NULL,
			target_type       TEXT NOT NULL CHECK (target_type IN ('commitment','budget_announcement','scheme')),
			target_id         TEXT NOT NULL,
			relationship_type TEXT NOT NULL CHECK (relationship_type IN ('funds','implements','continues','supersedes','related')),
			confidence        TEXT NOT NULL DEFAULT 'medium' CHECK (confidence IN ('high','medium')),
			match_basis       TEXT NOT NULL DEFAULT '',
			source_url        TEXT NOT NULL,
			source_reference  TEXT NOT NULL DEFAULT '',
			note              TEXT NOT NULL DEFAULT '',
			reviewed_by       TEXT NOT NULL DEFAULT '',
			reviewed_at       TIMESTAMPTZ,
			created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
			CHECK (source_type <> target_type OR source_id <> target_id),
			UNIQUE (fiscal_year, source_type, source_id, target_type, target_id, relationship_type)
		);
		CREATE INDEX IF NOT EXISTS idx_delivery_relationships_year ON delivery_record_relationships (fiscal_year);
		CREATE INDEX IF NOT EXISTS idx_delivery_relationships_source ON delivery_record_relationships (source_type, source_id);
		CREATE INDEX IF NOT EXISTS idx_delivery_relationships_target ON delivery_record_relationships (target_type, target_id);
		ALTER TABLE delivery_record_relationships ADD COLUMN IF NOT EXISTS confidence TEXT NOT NULL DEFAULT 'medium';
		ALTER TABLE delivery_record_relationships ADD COLUMN IF NOT EXISTS match_basis TEXT NOT NULL DEFAULT '';`)
	return err
}

func NormalizeDeliveryRelationshipInput(in DeliveryRecordRelationshipInput) DeliveryRecordRelationshipInput {
	in.FiscalYear = strings.TrimSpace(in.FiscalYear)
	in.SourceType = strings.TrimSpace(strings.ToLower(in.SourceType))
	in.SourceID = strings.TrimSpace(in.SourceID)
	in.TargetType = strings.TrimSpace(strings.ToLower(in.TargetType))
	in.TargetID = strings.TrimSpace(in.TargetID)
	in.RelationshipType = strings.TrimSpace(strings.ToLower(in.RelationshipType))
	in.Confidence = strings.TrimSpace(strings.ToLower(in.Confidence))
	in.MatchBasis = strings.TrimSpace(in.MatchBasis)
	in.SourceURL = strings.TrimSpace(in.SourceURL)
	in.SourceReference = strings.TrimSpace(in.SourceReference)
	in.Note = strings.TrimSpace(in.Note)
	in.ReviewedBy = strings.TrimSpace(in.ReviewedBy)
	return in
}

func ValidateDeliveryRelationshipInput(in DeliveryRecordRelationshipInput) error {
	in = NormalizeDeliveryRelationshipInput(in)
	if in.FiscalYear == "" {
		return errors.New("fiscalYear is required")
	}
	validType := func(value string) bool {
		return value == "commitment" || value == "budget_announcement" || value == "scheme"
	}
	if !validType(in.SourceType) || !validType(in.TargetType) {
		return errors.New("sourceType and targetType must be commitment, budget_announcement or scheme")
	}
	if in.SourceID == "" || in.TargetID == "" {
		return errors.New("sourceId and targetId are required")
	}
	if in.SourceType == in.TargetType && in.SourceID == in.TargetID {
		return errors.New("a record cannot be related to itself")
	}
	validRelationship := map[string]bool{
		"funds": true, "implements": true, "continues": true, "supersedes": true, "related": true,
	}
	if !validRelationship[in.RelationshipType] {
		return errors.New("relationshipType must be funds, implements, continues, supersedes or related")
	}
	if in.Confidence != "high" && in.Confidence != "medium" {
		return errors.New("confidence must be high or medium")
	}
	if in.MatchBasis == "" {
		return errors.New("matchBasis is required")
	}
	if !strings.HasPrefix(in.SourceURL, "https://") && !strings.HasPrefix(in.SourceURL, "http://") {
		return errors.New("sourceUrl must be an http(s) URL")
	}
	if in.ReviewedBy == "" {
		return errors.New("reviewedBy is required")
	}
	return nil
}

func (s *DeliveryRelationshipStore) recordExists(ctx context.Context, fiscalYear, entityType, entityID string) (bool, error) {
	var exists bool
	switch entityType {
	case "commitment":
		id, err := strconv.Atoi(entityID)
		if err != nil {
			return false, errors.New("commitment ids must be numeric")
		}
		err = s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM commitments WHERE id=$1)`, id).Scan(&exists)
		return exists, err
	case "budget_announcement":
		err := s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM budget_announcements_registry WHERE fiscal_year=$1 AND registry_id=$2)`, fiscalYear, entityID).Scan(&exists)
		return exists, err
	case "scheme":
		err := s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM schemes WHERE fiscal_year=$1 AND slug=$2)`, fiscalYear, entityID).Scan(&exists)
		return exists, err
	default:
		return false, errors.New("unsupported delivery record type")
	}
}

func (s *DeliveryRelationshipStore) validateReferences(ctx context.Context, in DeliveryRecordRelationshipInput) error {
	for _, endpoint := range []struct {
		label, entityType, entityID string
	}{
		{"source", in.SourceType, in.SourceID},
		{"target", in.TargetType, in.TargetID},
	} {
		exists, err := s.recordExists(ctx, in.FiscalYear, endpoint.entityType, endpoint.entityID)
		if err != nil {
			return err
		}
		if !exists {
			return fmt.Errorf("%s record does not exist", endpoint.label)
		}
	}
	return nil
}

const deliveryRelationshipCols = `id, fiscal_year, source_type, source_id, target_type, target_id,
	relationship_type, confidence, match_basis, source_url, source_reference, note, reviewed_by, reviewed_at, created_at, updated_at`

func scanDeliveryRelationship(row interface{ Scan(...any) error }) (DeliveryRecordRelationship, error) {
	var relationship DeliveryRecordRelationship
	err := row.Scan(&relationship.ID, &relationship.FiscalYear, &relationship.SourceType, &relationship.SourceID,
		&relationship.TargetType, &relationship.TargetID, &relationship.RelationshipType, &relationship.Confidence,
		&relationship.MatchBasis, &relationship.SourceURL,
		&relationship.SourceReference, &relationship.Note, &relationship.ReviewedBy, &relationship.ReviewedAt,
		&relationship.CreatedAt, &relationship.UpdatedAt)
	return relationship, err
}

func scanDeliveryRelationshipWithLabels(row interface{ Scan(...any) error }) (DeliveryRecordRelationship, error) {
	var relationship DeliveryRecordRelationship
	var sourceLabel, targetLabel *string
	err := row.Scan(&relationship.ID, &relationship.FiscalYear, &relationship.SourceType, &relationship.SourceID,
		&relationship.TargetType, &relationship.TargetID, &relationship.RelationshipType, &relationship.Confidence,
		&relationship.MatchBasis, &relationship.SourceURL, &relationship.SourceReference, &relationship.Note,
		&relationship.ReviewedBy, &relationship.ReviewedAt, &relationship.CreatedAt, &relationship.UpdatedAt,
		&sourceLabel, &targetLabel)
	if sourceLabel != nil {
		relationship.SourceLabel = *sourceLabel
	}
	if targetLabel != nil {
		relationship.TargetLabel = *targetLabel
	}
	return relationship, err
}

func (s *DeliveryRelationshipStore) List(ctx context.Context, fiscalYear string) ([]DeliveryRecordRelationship, error) {
	args := []any{}
	where := ""
	if fiscalYear = strings.TrimSpace(fiscalYear); fiscalYear != "" {
		args = append(args, fiscalYear)
		where = "WHERE fiscal_year=$1"
	}
	rows, err := s.pool.Query(ctx, `
		SELECT r.id, r.fiscal_year, r.source_type, r.source_id, r.target_type, r.target_id,
			r.relationship_type, r.confidence, r.match_basis, r.source_url, r.source_reference, r.note,
			r.reviewed_by, r.reviewed_at, r.created_at, r.updated_at,
			CASE r.source_type
				WHEN 'commitment' THEN (SELECT c.title FROM commitments c WHERE c.id::text=r.source_id)
				WHEN 'budget_announcement' THEN (SELECT b.registry_id || ' · ' || b.title FROM budget_announcements_registry b WHERE b.fiscal_year=r.fiscal_year AND b.registry_id=r.source_id)
				WHEN 'scheme' THEN (SELECT sc.name FROM schemes sc WHERE sc.fiscal_year=r.fiscal_year AND sc.slug=r.source_id)
			END,
			CASE r.target_type
				WHEN 'commitment' THEN (SELECT c.title FROM commitments c WHERE c.id::text=r.target_id)
				WHEN 'budget_announcement' THEN (SELECT b.registry_id || ' · ' || b.title FROM budget_announcements_registry b WHERE b.fiscal_year=r.fiscal_year AND b.registry_id=r.target_id)
				WHEN 'scheme' THEN (SELECT sc.name FROM schemes sc WHERE sc.fiscal_year=r.fiscal_year AND sc.slug=r.target_id)
			END
		FROM delivery_record_relationships r `+strings.Replace(where, "fiscal_year", "r.fiscal_year", 1)+`
		ORDER BY CASE WHEN r.relationship_type='funds' THEN 0 ELSE 1 END,
			CASE WHEN r.confidence='high' THEN 0 ELSE 1 END, r.id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []DeliveryRecordRelationship{}
	for rows.Next() {
		relationship, err := scanDeliveryRelationshipWithLabels(rows)
		if err != nil {
			return nil, err
		}
		// A referenced record can be retired after a relationship was reviewed.
		// Never publish an orphaned link or let its NULL display label take down
		// the entire public register; the curated seed removes these rows on boot.
		if relationship.SourceLabel == "" || relationship.TargetLabel == "" {
			continue
		}
		out = append(out, relationship)
	}
	return out, rows.Err()
}

func (s *DeliveryRelationshipStore) Create(ctx context.Context, raw DeliveryRecordRelationshipInput) (DeliveryRecordRelationship, error) {
	in := NormalizeDeliveryRelationshipInput(raw)
	if err := ValidateDeliveryRelationshipInput(in); err != nil {
		return DeliveryRecordRelationship{}, err
	}
	if err := s.validateReferences(ctx, in); err != nil {
		return DeliveryRecordRelationship{}, err
	}
	return scanDeliveryRelationship(s.pool.QueryRow(ctx, `
		INSERT INTO delivery_record_relationships
			(fiscal_year, source_type, source_id, target_type, target_id, relationship_type, confidence, match_basis, source_url, source_reference, note, reviewed_by, reviewed_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,now())
		RETURNING `+deliveryRelationshipCols,
		in.FiscalYear, in.SourceType, in.SourceID, in.TargetType, in.TargetID, in.RelationshipType,
		in.Confidence, in.MatchBasis, in.SourceURL, in.SourceReference, in.Note, in.ReviewedBy))
}

func (s *DeliveryRelationshipStore) Update(ctx context.Context, id int64, raw DeliveryRecordRelationshipInput) (DeliveryRecordRelationship, error) {
	in := NormalizeDeliveryRelationshipInput(raw)
	if err := ValidateDeliveryRelationshipInput(in); err != nil {
		return DeliveryRecordRelationship{}, err
	}
	if err := s.validateReferences(ctx, in); err != nil {
		return DeliveryRecordRelationship{}, err
	}
	return scanDeliveryRelationship(s.pool.QueryRow(ctx, `
		UPDATE delivery_record_relationships SET fiscal_year=$2, source_type=$3, source_id=$4,
			target_type=$5, target_id=$6, relationship_type=$7, confidence=$8, match_basis=$9,
			source_url=$10, source_reference=$11, note=$12, reviewed_by=$13, reviewed_at=now(), updated_at=now()
		WHERE id=$1 RETURNING `+deliveryRelationshipCols,
		id, in.FiscalYear, in.SourceType, in.SourceID, in.TargetType, in.TargetID, in.RelationshipType,
		in.Confidence, in.MatchBasis, in.SourceURL, in.SourceReference, in.Note, in.ReviewedBy))
}

func (s *DeliveryRelationshipStore) Delete(ctx context.Context, id int64) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM delivery_record_relationships WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}
