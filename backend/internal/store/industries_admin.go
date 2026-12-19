package store

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

var eventSlugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
var validEventCaptureStatus = map[string]bool{"planned": true, "capture_open": true, "concluded": true, "cancelled": true}
var validIndustryVerificationState = map[string]bool{"candidate": true, "verified": true, "rejected": true}

type EventInput struct {
	Slug              string `json:"slug"`
	Name              string `json:"name"`
	OccurredOn        string `json:"occurredOn,omitempty"`
	Venue             string `json:"venue,omitempty"`
	Description       string `json:"description,omitempty"`
	CaptureStatus     string `json:"captureStatus"`
	VerificationState string `json:"verificationState"`
	SourceKey         string `json:"sourceKey,omitempty"`
	SourceURL         string `json:"sourceUrl,omitempty"`
	Public            bool   `json:"public"`
}

func (s *IndustryStore) UpsertEvent(ctx context.Context, in EventInput) (int64, error) {
	if !eventSlugPattern.MatchString(in.Slug) {
		return 0, errors.New("event slug must use lowercase letters, numbers and hyphens")
	}
	if strings.TrimSpace(in.Name) == "" {
		return 0, errors.New("event name is required")
	}
	if in.CaptureStatus == "" {
		in.CaptureStatus = "planned"
	}
	if in.VerificationState == "" {
		in.VerificationState = "candidate"
	}
	if !validEventCaptureStatus[in.CaptureStatus] {
		return 0, errors.New("invalid event capture status")
	}
	if !validIndustryVerificationState[in.VerificationState] {
		return 0, errors.New("invalid event verification state")
	}
	if (in.Public || in.VerificationState == "verified") && strings.TrimSpace(in.SourceKey) == "" && strings.TrimSpace(in.SourceURL) == "" {
		return 0, errors.New("a public or verified event requires a registered source or source URL")
	}
	if in.VerificationState == "verified" && strings.TrimSpace(in.SourceKey) == "" {
		return 0, errors.New("a verified event requires a registered official or operator source")
	}
	occurredOn, err := parseDate(in.OccurredOn)
	if err != nil {
		return 0, fmt.Errorf("occurredOn: %w", err)
	}
	var sourceID *int64
	if in.SourceKey != "" {
		id, err := s.SourceID(ctx, in.SourceKey)
		if err != nil {
			return 0, err
		}
		if in.VerificationState == "verified" {
			var sourceKind string
			if err := s.pool.QueryRow(ctx, `SELECT source_kind FROM industry_sources WHERE id=$1`, id).Scan(&sourceKind); err != nil {
				return 0, err
			}
			if !isPublishableIndustrySourceKind(sourceKind) {
				return 0, errors.New("verified events require an official or operator source")
			}
		}
		sourceID = &id
	}
	var id int64
	err = s.pool.QueryRow(ctx, `INSERT INTO investment_events
		(slug,name,occurred_on,venue,description,capture_status,verification_state,source_id,source_url,public,updated_at)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,now())
		ON CONFLICT(slug) DO UPDATE SET name=EXCLUDED.name,occurred_on=EXCLUDED.occurred_on,
		venue=EXCLUDED.venue,description=EXCLUDED.description,capture_status=EXCLUDED.capture_status,
		verification_state=EXCLUDED.verification_state,source_id=EXCLUDED.source_id,
		source_url=EXCLUDED.source_url,public=EXCLUDED.public,updated_at=now() RETURNING id`,
		in.Slug, strings.TrimSpace(in.Name), occurredOn, strings.TrimSpace(in.Venue), strings.TrimSpace(in.Description),
		in.CaptureStatus, in.VerificationState, sourceID, strings.TrimSpace(in.SourceURL), in.Public).Scan(&id)
	return id, err
}

type MilestoneInput struct {
	MouID           int64  `json:"mouId"`
	Stage           string `json:"stage"`
	MilestoneStatus string `json:"milestoneStatus"`
	MilestoneOn     string `json:"milestoneOn,omitempty"`
	Note            string `json:"note"`
	SourceKey       string `json:"sourceKey,omitempty"`
	SourceURL       string `json:"sourceUrl,omitempty"`
}

var validProjectStage = map[string]bool{"status_not_published": true, "awaiting_details": true, "site_identification": true, "approvals": true, "land_allotted": true, "construction": true, "operations": true, "stalled": true, "withdrawn": true}
var validMilestoneStatus = map[string]bool{"planned": true, "completed": true, "delayed": true, "blocked": true}

func (s *IndustryStore) AddVerifiedMilestone(ctx context.Context, in MilestoneInput, actorID string) (int64, error) {
	if !validProjectStage[in.Stage] {
		return 0, errors.New("invalid project stage")
	}
	if strings.TrimSpace(in.Note) == "" {
		return 0, errors.New("milestone note is required")
	}
	if strings.TrimSpace(in.SourceKey) == "" {
		return 0, errors.New("a verified milestone requires a registered source that is official or operator")
	}
	if in.MilestoneStatus == "" {
		in.MilestoneStatus = "completed"
	}
	if !validMilestoneStatus[in.MilestoneStatus] {
		return 0, errors.New("invalid milestone status")
	}
	d, err := parseDate(in.MilestoneOn)
	if err != nil {
		return 0, fmt.Errorf("milestoneOn: %w", err)
	}
	var sourceID *int64
	if in.SourceKey != "" {
		id, err := s.SourceID(ctx, in.SourceKey)
		if err != nil {
			return 0, err
		}
		var sourceKind string
		if err := s.pool.QueryRow(ctx, `SELECT source_kind FROM industry_sources WHERE id=$1`, id).Scan(&sourceKind); err != nil {
			return 0, err
		}
		if !isPublishableIndustrySourceKind(sourceKind) {
			return 0, errors.New("verified milestones require an official or operator source")
		}
		sourceID = &id
	}
	var actor any
	if actorID != "" {
		actor = actorID
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	var id int64
	err = tx.QueryRow(ctx, `INSERT INTO investment_milestones
		(mou_id,stage,milestone_status,milestone_on,note,source_id,source_url,verification_state,created_by,reviewed_by,reviewed_at)
		VALUES($1,$2,$3,$4,$5,$6,$7,'verified',$8::uuid,$8::uuid,now()) RETURNING id`, in.MouID, in.Stage, in.MilestoneStatus, d, strings.TrimSpace(in.Note), sourceID, strings.TrimSpace(in.SourceURL), actor).Scan(&id)
	if err != nil {
		return 0, err
	}
	_, err = tx.Exec(ctx, `UPDATE investment_mous SET project_stage=$2,status_as_of=COALESCE($3,CURRENT_DATE),updated_at=now() WHERE id=$1`, in.MouID, in.Stage, d)
	if err != nil {
		return 0, err
	}
	return id, tx.Commit(ctx)
}

type ConstraintInput struct {
	DistrictLGD int    `json:"districtLgd,omitempty"`
	MouID       *int64 `json:"mouId,omitempty"`
	Category    string `json:"category"`
	Severity    string `json:"severity"`
	Title       string `json:"title"`
	Detail      string `json:"detail,omitempty"`
	Status      string `json:"status"`
	Owner       string `json:"owner,omitempty"`
	SourceKey   string `json:"sourceKey,omitempty"`
	SourceURL   string `json:"sourceUrl,omitempty"`
	RaisedOn    string `json:"raisedOn,omitempty"`
	Public      bool   `json:"public"`
}

type IndustryConstraint struct {
	ID           int64     `json:"id"`
	DistrictID   *int      `json:"districtId,omitempty"`
	DistrictLGD  *int      `json:"districtLgd,omitempty"`
	DistrictName string    `json:"districtName,omitempty"`
	MouID        *int64    `json:"mouId,omitempty"`
	MouTitle     string    `json:"mouTitle,omitempty"`
	Category     string    `json:"category"`
	Severity     string    `json:"severity"`
	Title        string    `json:"title"`
	Detail       string    `json:"detail,omitempty"`
	Status       string    `json:"status"`
	Owner        string    `json:"owner,omitempty"`
	SourceName   string    `json:"sourceName,omitempty"`
	SourceURL    string    `json:"sourceUrl,omitempty"`
	RaisedOn     time.Time `json:"raisedOn"`
}

var validConstraintCategory = map[string]bool{"land": true, "power": true, "water": true, "logistics": true, "skills": true, "approvals": true, "finance": true, "evidence": true, "other": true}
var validConstraintSeverity = map[string]bool{"low": true, "medium": true, "high": true, "critical": true}
var validConstraintStatus = map[string]bool{"open": true, "monitoring": true, "resolved": true}

func (s *IndustryStore) AddConstraint(ctx context.Context, in ConstraintInput, actorID string) (int64, error) {
	if strings.TrimSpace(in.Title) == "" {
		return 0, errors.New("constraint title is required")
	}
	if in.DistrictLGD == 0 && in.MouID == nil {
		return 0, errors.New("districtLgd or mouId is required")
	}
	if in.Public && strings.TrimSpace(in.SourceKey) == "" {
		return 0, errors.New("a public issue requires a registered source that is official or operator")
	}
	if in.Status == "" {
		in.Status = "open"
	}
	if in.Severity == "" {
		in.Severity = "medium"
	}
	if !validConstraintCategory[in.Category] {
		return 0, errors.New("invalid constraint category")
	}
	if !validConstraintSeverity[in.Severity] {
		return 0, errors.New("invalid constraint severity")
	}
	if !validConstraintStatus[in.Status] {
		return 0, errors.New("invalid constraint status")
	}
	var districtID *int
	if in.DistrictLGD != 0 {
		var id int
		err := s.pool.QueryRow(ctx, `SELECT id FROM districts WHERE lgd_code=$1`, in.DistrictLGD).Scan(&id)
		if err != nil {
			return 0, err
		}
		districtID = &id
	}
	var sourceID *int64
	if in.SourceKey != "" {
		id, err := s.SourceID(ctx, in.SourceKey)
		if err != nil {
			return 0, err
		}
		if in.Public {
			var sourceKind string
			if err := s.pool.QueryRow(ctx, `SELECT source_kind FROM industry_sources WHERE id=$1`, id).Scan(&sourceKind); err != nil {
				return 0, err
			}
			if !isPublishableIndustrySourceKind(sourceKind) {
				return 0, errors.New("public issues require an official or operator source")
			}
		}
		sourceID = &id
	}
	raisedOn, err := parseDate(in.RaisedOn)
	if err != nil {
		return 0, err
	}
	if raisedOn == nil {
		t := time.Now()
		raisedOn = &t
	}
	var actor any
	if actorID != "" {
		actor = actorID
	}
	var id int64
	err = s.pool.QueryRow(ctx, `INSERT INTO investment_constraints
		(district_id,mou_id,category,severity,title,detail,status,owner,source_id,source_url,raised_on,public,created_by,updated_at)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13::uuid,now()) RETURNING id`, districtID, in.MouID, in.Category, in.Severity, strings.TrimSpace(in.Title), strings.TrimSpace(in.Detail), in.Status, strings.TrimSpace(in.Owner), sourceID, strings.TrimSpace(in.SourceURL), raisedOn, in.Public, actor).Scan(&id)
	return id, err
}

func (s *IndustryStore) ListConstraints(ctx context.Context, publicOnly bool) ([]IndustryConstraint, error) {
	rows, err := s.pool.Query(ctx, `SELECT c.id,c.district_id,d.lgd_code,COALESCE(d.name,''),c.mou_id,COALESCE(m.title,''),
		c.category,c.severity,c.title,c.detail,c.status,c.owner,COALESCE(src.name,''),COALESCE(NULLIF(c.source_url,''),src.source_url,''),c.raised_on
		FROM investment_constraints c LEFT JOIN districts d ON d.id=c.district_id LEFT JOIN investment_mous m ON m.id=c.mou_id LEFT JOIN industry_sources src ON src.id=c.source_id
		WHERE (NOT $1 OR (c.public AND src.source_kind IN ('official','operator')))
		ORDER BY CASE c.severity WHEN 'critical' THEN 0 WHEN 'high' THEN 1 WHEN 'medium' THEN 2 ELSE 3 END,c.raised_on DESC,c.id DESC`, publicOnly)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []IndustryConstraint{}
	for rows.Next() {
		var x IndustryConstraint
		if err := rows.Scan(&x.ID, &x.DistrictID, &x.DistrictLGD, &x.DistrictName, &x.MouID, &x.MouTitle, &x.Category, &x.Severity, &x.Title, &x.Detail, &x.Status, &x.Owner, &x.SourceName, &x.SourceURL, &x.RaisedOn); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

type IndustrialSite struct {
	ID                        int64    `json:"id"`
	Name                      string   `json:"name"`
	DistrictID                *int     `json:"districtId,omitempty"`
	DistrictLGD               *int     `json:"districtLgd,omitempty"`
	DistrictName              string   `json:"districtName,omitempty"`
	SourceDistrict            string   `json:"sourceDistrict"`
	DistrictCategory          string   `json:"districtCategory,omitempty"`
	IndustrialAvailableAcres  *float64 `json:"industrialAvailableAcres,omitempty"`
	IndustrialCostLakhPerAcre *float64 `json:"industrialCostLakhPerAcre,omitempty"`
	CommercialAvailableAcres  *float64 `json:"commercialAvailableAcres,omitempty"`
	CommercialCostLakhPerAcre *float64 `json:"commercialCostLakhPerAcre,omitempty"`
	Latitude                  *float64 `json:"latitude,omitempty"`
	Longitude                 *float64 `json:"longitude,omitempty"`
	SourceName                string   `json:"sourceName"`
	SourceURL                 string   `json:"sourceUrl"`
}

func (s *IndustryStore) ListIndustrialSites(ctx context.Context, districtLGD int) ([]IndustrialSite, error) {
	rows, err := s.pool.Query(ctx, `SELECT si.id,si.name,si.district_id,d.lgd_code,COALESCE(d.name,''),si.source_district,si.district_category,
		si.industrial_available_acres::double precision,si.industrial_cost_lakh_per_acre::double precision,
		si.commercial_available_acres::double precision,si.commercial_cost_lakh_per_acre::double precision,
		CASE WHEN si.geom IS NULL THEN NULL ELSE ST_Y(si.geom) END,CASE WHEN si.geom IS NULL THEN NULL ELSE ST_X(si.geom) END,
		src.name,src.source_url FROM industrial_sites si JOIN industry_sources src ON src.id=si.source_id
		  AND src.source_kind IN ('official','operator')
		LEFT JOIN districts d ON d.id=si.district_id WHERE si.active AND ($1=0 OR d.lgd_code=$1) ORDER BY COALESCE(d.name,si.source_district),si.name`, districtLGD)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []IndustrialSite{}
	for rows.Next() {
		var x IndustrialSite
		if err := rows.Scan(&x.ID, &x.Name, &x.DistrictID, &x.DistrictLGD, &x.DistrictName, &x.SourceDistrict, &x.DistrictCategory, &x.IndustrialAvailableAcres, &x.IndustrialCostLakhPerAcre, &x.CommercialAvailableAcres, &x.CommercialCostLakhPerAcre, &x.Latitude, &x.Longitude, &x.SourceName, &x.SourceURL); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func (s *IndustryStore) CandidateByID(ctx context.Context, id int64) (*IndustryCandidate, error) {
	rows, err := s.ListCandidates(ctx, "all")
	if err != nil {
		return nil, err
	}
	for _, x := range rows {
		if x.ID == id {
			return &x, nil
		}
	}
	return nil, pgx.ErrNoRows
}
