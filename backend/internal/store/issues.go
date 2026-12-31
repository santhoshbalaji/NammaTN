package store

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"nammatn/backend/internal/crypto"
	"nammatn/backend/internal/deliverydata"
	"nammatn/backend/internal/policedata"
)

// mapAttrString reads a string attribute from an issue's category-specific map.
func mapAttrString(m map[string]any, k string) string {
	if v, ok := m[k].(string); ok {
		return v
	}
	return ""
}

// IssueCategory is a citizen-issue type and the government department responsible
// for it. The taxonomy is app-defined and seeded from seedCategories below.
type IssueCategory struct {
	ID              int    `json:"id"`
	Slug            string `json:"slug"`
	Name            string `json:"name"`
	NameLocal       string `json:"nameLocal,omitempty"`
	Description     string `json:"description,omitempty"`
	DepartmentSlug  string `json:"departmentSlug,omitempty"`
	Icon            string `json:"icon,omitempty"`
	DefaultSeverity string `json:"defaultSeverity"`
	DisplayOrder    int    `json:"displayOrder"`
	// Confidential suppresses community voting and defaults reports to private.
	Confidential  bool `json:"confidential,omitempty"`
	Active        bool `json:"active"`
	AdminModified bool `json:"adminModified,omitempty"`
	// Fields are the category-specific sub-fields for the report form.
	// Stored in DB (fields JSONB); static categoryFields map is the seed source.
	Fields []CategoryField `json:"fields,omitempty"`
}

// AdminCategoryInput is the request body for creating or updating a category via admin.
type AdminCategoryInput struct {
	Name            string          `json:"name"`
	NameLocal       string          `json:"nameLocal"`
	Description     string          `json:"description"`
	DepartmentSlug  string          `json:"departmentSlug"`
	Icon            string          `json:"icon"`
	DefaultSeverity string          `json:"defaultSeverity"`
	DisplayOrder    int             `json:"displayOrder"`
	Confidential    bool            `json:"confidential"`
	Active          bool            `json:"active"`
	Fields          []CategoryField `json:"fields"`
}

// CategoryField declares one category-specific parameter. Submitted values land
// in issues.attributes (JSONB) keyed by Key, and are validated against this schema
// on the server. This generalises what was previously hardcoded for bribery so any
// category can declare its own fields without a schema migration.
type CategoryField struct {
	Key         string   `json:"key"`
	Label       string   `json:"label"`
	LabelLocal  string   `json:"labelLocal,omitempty"`
	Type        string   `json:"type"` // text | textarea | number | select | tel | date | checkbox
	Options     []string `json:"options,omitempty"`
	Required    bool     `json:"required,omitempty"`
	Placeholder string   `json:"placeholder,omitempty"`
	Help        string   `json:"help,omitempty"`
	Prefix      string   `json:"prefix,omitempty"` // e.g. "₹"
}

// Issue is the API shape for one citizen-reported grievance, with category /
// department / jurisdiction names already joined for display.
type Issue struct {
	ID             int    `json:"id"`
	Title          string `json:"title"`
	Description    string `json:"description,omitempty"`
	CategoryID     int    `json:"categoryId,omitempty"`
	CategorySlug   string `json:"categorySlug,omitempty"`
	CategoryName   string `json:"categoryName,omitempty"`
	CategoryIcon   string `json:"categoryIcon,omitempty"`
	DepartmentSlug string `json:"departmentSlug,omitempty"`
	DepartmentName string `json:"departmentName,omitempty"`
	DistrictID     int    `json:"districtId,omitempty"`
	DistrictName   string `json:"districtName,omitempty"`
	TalukID        int    `json:"talukId,omitempty"`
	TalukName      string `json:"talukName,omitempty"`
	VillageID      int    `json:"villageId,omitempty"`
	VillageName    string `json:"villageName,omitempty"`
	AcID           int    `json:"acId,omitempty"`
	AcName         string `json:"acName,omitempty"`
	// The containing ULB ward (kind='ward' local_bodies row) for a located urban
	// issue — the finest jurisdiction unit, resolved point-in-polygon from the
	// TNGIS ward layers. WardBodyName/Kind are the parent ULB joined for display
	// ("Ward 52 · Madurai Corporation"). Rural issues carry village_id instead.
	WardID            int     `json:"wardId,omitempty"`
	WardName          string  `json:"wardName,omitempty"`      // "Ward 52"
	WardNameLocal     string  `json:"wardNameLocal,omitempty"` // "வார்டு 52"
	WardZone          string  `json:"wardZone,omitempty"`      // corporation zone, e.g. "Central Zone-III"
	WardBodyName      string  `json:"wardBodyName,omitempty"`
	WardBodyNameLocal string  `json:"wardBodyNameLocal,omitempty"`
	WardBodyKind      string  `json:"wardBodyKind,omitempty"` // corporation | municipality | town_panchayat
	LocationText      string  `json:"locationText,omitempty"`
	Latitude          float64 `json:"latitude,omitempty"`
	Longitude         float64 `json:"longitude,omitempty"`
	// MapLatitude / MapLongitude are the coordinates to plot this issue at: the
	// real GPS geotag when present, otherwise the assembly-constituency centroid.
	// Approximate is true in the latter (constituency-level) case. Kept separate
	// from Latitude/Longitude so consumers that need the exact spot aren't fooled.
	MapLatitude  float64 `json:"mapLatitude,omitempty"`
	MapLongitude float64 `json:"mapLongitude,omitempty"`
	Approximate  bool    `json:"approximate,omitempty"`
	PhotoURL     string  `json:"photoUrl,omitempty"`
	ReporterName string  `json:"reporterName,omitempty"`
	// ReporterUserID is internal-only (never serialized). It gates reporterName
	// visibility: a reporter's identity is private and shown only to the reporter.
	ReporterUserID string `json:"-"`
	Severity       string `json:"severity"`
	// Community peer-verification: two independent gates, each with confirm/dispute
	// tallies. report = "is this real?"; fix = "is the reporter's fix genuine?".
	ReportStatus   string     `json:"reportStatus"` // pending | verified | disputed
	ReportConfirms int        `json:"reportConfirms"`
	ReportDisputes int        `json:"reportDisputes"`
	FixStatus      string     `json:"fixStatus"` // none | pending | verified | disputed
	FixConfirms    int        `json:"fixConfirms"`
	FixDisputes    int        `json:"fixDisputes"`
	FixedAt        *time.Time `json:"fixedAt,omitempty"`
	FixedNote      string     `json:"fixedNote,omitempty"`
	FixedPhotoURL  string     `json:"fixedPhotoUrl,omitempty"`
	// DisplayStatus is the single derived badge state for lists/maps.
	DisplayStatus string    `json:"displayStatus"` // unverified|verified|disputed|fix_pending|resolved|fix_disputed
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
	// Corruption/bribery-specific fields — only populated for the corruption-bribery category.
	BribeAmountDemanded *float64 `json:"bribeAmountDemanded,omitempty"`
	BribeAmountPaid     *float64 `json:"bribeAmountPaid,omitempty"`
	BribePaymentMethod  string   `json:"bribePaymentMethod,omitempty"`
	// IsPublic is false when the reporter has hidden the issue from public view.
	IsPublic bool `json:"isPublic"`
	// VisibilityLocked is true when NammaTN moderators have kept the issue out of
	// public view. Only an admin can unlock its visibility.
	VisibilityLocked bool `json:"visibilityLocked,omitempty"`
	// The MLA for the issue's assembly constituency (electoral accountability).
	MlaName     string `json:"mlaName,omitempty"`
	MlaParty    string `json:"mlaParty,omitempty"`
	MlaPhotoUrl string `json:"mlaPhotoUrl,omitempty"`
	// Attributes holds category-specific parameters (see CategoryField), e.g.
	// {"animalType":"Dog","aggressive":true}. Empty for categories without fields.
	Attributes map[string]any `json:"attributes,omitempty"`
	// The government facility this issue is about (set when reported from a
	// hospital page). HospitalName is joined for display.
	HospitalID   int    `json:"hospitalId,omitempty"`
	HospitalName string `json:"hospitalName,omitempty"`
	// HasOfficialReply is populated by list endpoints that need a reliable
	// "has an official responded?" signal without loading each issue's full
	// timeline (see ListHealthIssues). omitempty keeps it off payloads that
	// don't compute it.
	HasOfficialReply bool `json:"hasOfficialReply,omitempty"`
	// The police station this issue is routed to (nearest station for a crime /
	// safety report) or is about (reported from a station page). StationName/Type
	// are joined for display. Independent of DepartmentSlug — a crime carries both
	// the responsible department (Home) and the jurisdictional station.
	PoliceStationID   int    `json:"policeStationId,omitempty"`
	PoliceStationName string `json:"policeStationName,omitempty"`
	PoliceStationType string `json:"policeStationType,omitempty"`
	// The waterbody this issue is about (reported from a waterbody page or
	// auto-tagged to the nearest mapped water asset). Name joined for display.
	WaterAssetID   int    `json:"waterAssetId,omitempty"`
	WaterAssetName string `json:"waterAssetName,omitempty"`
	// The road asset (minor port) this issue is about — explicit-id only.
	RoadAssetID   int    `json:"roadAssetId,omitempty"`
	RoadAssetName string `json:"roadAssetName,omitempty"`
	// The specialised wing / directorate this issue is routed to (resolved from the
	// category + sub-type), e.g. DVAC for bribery, Cyber Crime Wing for online fraud.
	WingSlug     string `json:"wingSlug,omitempty"`
	WingName     string `json:"wingName,omitempty"`
	WingAbbr     string `json:"wingAbbr,omitempty"`
	WingHelpline string `json:"wingHelpline,omitempty"`
	// Phase 3: Police action track — parallel to and independent of the community
	// peer-verification gates. Citizens see both tracks ("Community: Verified" and
	// "Police: Under investigation"). Only police officers update these fields via
	// POST /issues/{id}/police-action.
	PoliceStatus         string     `json:"policeStatus,omitempty"`         // ""| acknowledged | in_progress | action_taken | resolved
	PoliceStatusAt       *time.Time `json:"policeStatusAt,omitempty"`       // last transition time
	PoliceAcknowledgedAt *time.Time `json:"policeAcknowledgedAt,omitempty"` // first acknowledged transition
	PoliceResolvedAt     *time.Time `json:"policeResolvedAt,omitempty"`     // first resolved transition
	PoliceFirRef         string     `json:"policeFirRef,omitempty"`         // FIR / CSR reference
	PoliceActedBy        string     `json:"policeActedBy,omitempty"`        // user id of last acting officer
	// Right-to-Service track — the canonical government-side status (see
	// ServiceStore), surfaced on the issue row so list/queue views can sort and
	// filter by SLA deadline without a second round-trip to GET service-status.
	ServiceStatus     string     `json:"serviceStatus"`               // received|acknowledged|in_progress|resolved|rejected|action_taken
	AcknowledgedAt    *time.Time `json:"acknowledgedAt,omitempty"`    // first acknowledged transition
	SLADueAt          *time.Time `json:"slaDueAt,omitempty"`          // Right-to-Service deadline
	EscalatedAt       *time.Time `json:"escalatedAt,omitempty"`       // set once the SLA is breached
	ServiceResolvedAt *time.Time `json:"serviceResolvedAt,omitempty"` // first resolved transition
}

// RoutedTo is the responsible department + (where known) its office in the issue's
// district — the accountability target derived from the issue's category and location.
type RoutedTo struct {
	DepartmentSlug string `json:"departmentSlug,omitempty"`
	DepartmentName string `json:"departmentName,omitempty"`
	OfficeName     string `json:"officeName,omitempty"`
	OfficeAddress  string `json:"officeAddress,omitempty"`
	// OfficePhone / OfficeEmail are kept for client compatibility but are always
	// empty: contact details are never stored. OfficeContactURL is the office's
	// official contact page to link to instead.
	OfficePhone      string `json:"officePhone,omitempty"`
	OfficeEmail      string `json:"officeEmail,omitempty"`
	OfficeContactURL string `json:"officeContactUrl,omitempty"`
	// The executing local authority (City Corporation / Municipality / Town
	// Panchayat) responsible for the location, when the category is one a local
	// body carries out and the point resolved to one. Empty for rural / state-only
	// categories. The department above remains the policy parent.
	LocalBodyName string `json:"localBodyName,omitempty"`
	LocalBodyKind string `json:"localBodyKind,omitempty"`
	// The statewide board / undertaking that delivers the service (TANGEDCO,
	// TNPCB, TWAD …), when the category maps to one. Resolved from the
	// deliverydata catalog; the department above is its policy parent.
	DeliveryAgencyName     string `json:"deliveryAgencyName,omitempty"`
	DeliveryAgencyAbbr     string `json:"deliveryAgencyAbbr,omitempty"`
	DeliveryAgencyHelpline string `json:"deliveryAgencyHelpline,omitempty"`
	// The most specific responsible OFFICIAL on record for this issue's
	// jurisdiction: a ward-scoped assignment beats a local-body one beats the
	// department's district lead/staff (see official_assignments.local_body_id).
	// Empty when nobody is provisioned at any of those scopes — accountability
	// then rests on the office/department contact above.
	ResponsibleName  string `json:"responsibleName,omitempty"`
	ResponsibleLabel string `json:"responsibleLabel,omitempty"`
	ResponsibleScope string `json:"responsibleScope,omitempty"` // ward | local_body | district
}

// IssueDetail is a single issue plus its resolved routing target.
type IssueDetail struct {
	Issue
	RoutedTo     *RoutedTo `json:"routedTo,omitempty"`
	IsReporter   bool      `json:"isReporter"`             // true when the viewer reported this issue
	MyReportVote string    `json:"myReportVote,omitempty"` // the viewer's vote: confirm|dispute|""
	MyFixVote    string    `json:"myFixVote,omitempty"`
	// Engagement state for the signed-in viewer + public counts.
	IsFollowing   bool `json:"isFollowing"`   // viewer follows/watches this issue
	FollowerCount int  `json:"followerCount"` // total watchers
	// Indexable is false for a hidden or thin report (IssueIndexable): the page
	// is then marked noindex.
	Indexable bool `json:"indexable"`
	// Set by the daily review (issue_review.go). DuplicateOfID is the report this
	// one repeats, while that one is public; NeedsDetails asks the reporter for a place or a photo.
	DuplicateOfID int  `json:"duplicateOfId,omitempty"`
	NeedsDetails  bool `json:"needsDetails,omitempty"`
	// PhotoHidden: the report has a photo NammaTN keeps out of public view.
	PhotoHidden bool `json:"photoHidden,omitempty"`
	// HiddenAsDuplicate: only the link hides this report, so its address may lead
	// to the original.
	HiddenAsDuplicate bool `json:"-"`
	// The MP for the issue's district (parliamentary accountability; detail-only).
	MpName  string `json:"mpName,omitempty"`
	MpParty string `json:"mpParty,omitempty"`
}

// CorruptionSummary aggregates bribery-specific metrics from the corruption-bribery category.
type CorruptionSummary struct {
	Total         int     `json:"total"`
	TotalDemanded float64 `json:"totalDemanded"` // sum of bribe_amount_demanded (₹)
	TotalPaid     float64 `json:"totalPaid"`     // sum of bribe_amount_paid (₹)
	TopDistrict   string  `json:"topDistrict,omitempty"`
}

// IssueSummary is the state-wide grievance dashboard payload.
type IssueSummary struct {
	Total      int               `json:"total"`
	Unverified int               `json:"unverified"` // report pending, not yet fixed
	Verified   int               `json:"verified"`   // report verified, not yet fixed
	FixPending int               `json:"fixPending"` // reporter marked fixed, awaiting confirmation
	Resolved   int               `json:"resolved"`   // fix verified
	Disputed   int               `json:"disputed"`   // report or fix disputed
	ByCategory []CategoryCount   `json:"byCategory"`
	Corruption CorruptionSummary `json:"corruption"`
	// SLA is the Right-to-Service position for this scope (nil unless the caller
	// populates it, e.g. OfficialSummary) — separate from the community
	// peer-verification counts above, which track the report/fix gates instead.
	SLA *OfficialSLA `json:"sla,omitempty"`
}

// OfficialSLA is the Right-to-Service SLA position for a scoped set of issues:
// where they stand against their per-category deadline, plus resolution-speed
// and satisfaction signals.
type OfficialSLA struct {
	Unacknowledged       int     `json:"unacknowledged"`
	OnTime               int     `json:"onTime"`
	DueSoon              int     `json:"dueSoon"`
	Breached             int     `json:"breached"`
	Resolved             int     `json:"resolved"`
	Rejected             int     `json:"rejected"`
	MedianResolutionDays float64 `json:"medianResolutionDays"`
	AvgAckHours          float64 `json:"avgAckHours"`
	AvgRating            float64 `json:"avgRating"`
}

type CategoryCount struct {
	Slug      string `json:"slug"`
	Name      string `json:"name"`
	NameLocal string `json:"nameLocal,omitempty"`
	Icon      string `json:"icon,omitempty"`
	Count     int    `json:"count"`
}

// DistrictIssueCount is one district's PUBLIC-report tally for a category — the
// aggregate behind the mining district-transparency view. District granularity
// only: a count over a whole district can never expose an individual
// complainant (the confidential-reporter-safety constraint).
type DistrictIssueCount struct {
	DistrictID   int    `json:"districtId"`
	DistrictName string `json:"districtName"`
	Open         int    `json:"open"`
	Total        int    `json:"total"`
}

// CategoryCountsByDistrict tallies PUBLIC issues of one category by district
// (open = not resolved/closed/rejected), newest-pressure first. Confidential
// reports are excluded by the is_public gate — matching every other public
// surface — so a report a citizen chose to keep private never appears in a
// public aggregate. Districts with no public report in the category are omitted.
func (s *IssueStore) CategoryCountsByDistrict(ctx context.Context, categorySlug string) ([]DistrictIssueCount, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT d.id, d.name,
		       COUNT(*) FILTER (WHERE i.status NOT IN ('resolved','closed','rejected')) AS open,
		       COUNT(*) AS total
		FROM issues i
		JOIN issue_categories c ON c.id = i.category_id AND c.slug = $1
		JOIN districts d ON d.id = i.district_id
		WHERE i.is_public
		GROUP BY d.id, d.name
		ORDER BY open DESC, total DESC, d.name`, categorySlug)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []DistrictIssueCount{}
	for rows.Next() {
		var c DistrictIssueCount
		if err := rows.Scan(&c.DistrictID, &c.DistrictName, &c.Open, &c.Total); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// IssuePoint is a map marker for one geotagged issue. Reporter identity is never
// included — markers are anonymous on the public map.
type IssuePoint struct {
	ID           int     `json:"id"`
	Title        string  `json:"title"`
	CategorySlug string  `json:"categorySlug,omitempty"`
	CategoryName string  `json:"categoryName,omitempty"`
	CategoryIcon string  `json:"categoryIcon,omitempty"`
	Status       string  `json:"status"`
	Severity     string  `json:"severity"`
	DistrictName string  `json:"districtName,omitempty"`
	PhotoURL     string  `json:"photoUrl,omitempty"`
	Latitude     float64 `json:"latitude"`
	Longitude    float64 `json:"longitude"`
	// AcID / AcName identify the assembly constituency a marker belongs to.
	// Approximate is true when the marker has no GPS geotag and is plotted at
	// the constituency centroid instead — the map renders these distinctly.
	AcID        int    `json:"acId,omitempty"`
	AcName      string `json:"acName,omitempty"`
	Approximate bool   `json:"approximate,omitempty"`
}

// CreateIssueInput is the validated payload for reporting a new issue.
type CreateIssueInput struct {
	Title               string
	Description         string
	CategorySlug        string
	DistrictID          int
	TalukID             int
	VillageID           int
	AcID                int
	LocationText        string
	Latitude            float64
	Longitude           float64
	PhotoURL            string
	ReporterID          string // users.id (UUID); "" if anonymous
	ReporterName        string
	Severity            string // optional; falls back to the category default
	BribeAmountDemanded *float64
	BribeAmountPaid     *float64
	BribePaymentMethod  string
	IsPublic            bool   // false hides the issue from public view (reporter-only)
	DepartmentSlug      string // optional manual routing override; "" = auto-route from category
	HospitalID          int    // optional facility this issue is about (0 = none)
	PoliceStationID     int    // optional station this issue is about (0 = none / auto-route by location)
	WaterAssetID        int    // optional waterbody this issue is about (0 = none / auto-tag by location)
	RoadAssetID         int    // optional road asset (minor port) this issue is about (0 = none; explicit only)
	MineralAssetID      int    // optional quarry/lease this issue is about (0 = none; explicit id only — no proximity)
	// Attributes are category-specific parameters, already validated against the
	// category's field schema by the handler.
	Attributes map[string]any
	// IdempotencyKey, when set, dedupes retried submissions: a second Create with
	// the same key returns the originally created issue instead of a duplicate.
	IdempotencyKey string
}

type IssueStore struct {
	pool *pgxpool.Pool
	// Optional engagement collaborators (same package — no import cycle). When set,
	// civic actions emit in-app notifications and opportunistically award badges.
	// Both are nil-guarded so the core issue flow works without them.
	notifier   *NotificationStore
	reputation *ReputationStore
	// cipher encrypts the most sensitive free-text field (bribe payment method) at
	// rest. Never nil — defaults to a pass-through; SetCipher installs a real key.
	cipher *crypto.Cipher
}

func NewIssueStore(pool *pgxpool.Pool) *IssueStore {
	c, _ := crypto.New("") // pass-through until SetCipher is called
	return &IssueStore{pool: pool, cipher: c}
}

// SetCipher installs the field-encryption cipher (DATA_ENCRYPTION_KEY). Call once
// at startup; with no key the cipher is a transparent pass-through.
func (s *IssueStore) SetCipher(c *crypto.Cipher) {
	if c != nil {
		s.cipher = c
	}
}

// SetEngagement wires the notification + reputation stores used for follow/vote/
// fix/me-too/official-reply side effects. Call once at startup.
func (s *IssueStore) SetEngagement(n *NotificationStore, rep *ReputationStore) {
	s.notifier = n
	s.reputation = rep
}

// EnsureEngagementSchema mirrors the follow + me-too tables from
// db/init/016_engagement.sql (existing volumes bootstrap here).
func (s *IssueStore) EnsureEngagementSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS issue_follows (
			issue_id   INTEGER NOT NULL REFERENCES issues (id) ON DELETE CASCADE,
			user_id    UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			PRIMARY KEY (issue_id, user_id)
		);
		CREATE INDEX IF NOT EXISTS idx_issue_follows_user  ON issue_follows (user_id);
		CREATE INDEX IF NOT EXISTS idx_issue_follows_issue ON issue_follows (issue_id);`)
	return err
}

// awardBadges opportunistically advances the user's daily streak and evaluates
// reputation badges. Best-effort. Streak is touched first so the streak badge can be
// awarded in the same pass.
func (s *IssueStore) awardBadges(ctx context.Context, userID string) {
	if s.reputation == nil || userID == "" {
		return
	}
	_ = s.reputation.TouchStreak(ctx, userID)
	_ = s.reputation.EvaluateBadges(ctx, userID)
}

// EnsureSchema creates the issue tables if absent (existing DB volumes bootstrap
// here; db/init SQL only runs on a fresh volume).
func (s *IssueStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS issue_categories (
			id               SERIAL PRIMARY KEY,
			slug             TEXT NOT NULL UNIQUE,
			name             TEXT NOT NULL,
			name_local       TEXT NOT NULL DEFAULT '',
			description      TEXT NOT NULL DEFAULT '',
			department_slug  TEXT,
			icon             TEXT NOT NULL DEFAULT '',
			default_severity TEXT NOT NULL DEFAULT 'medium',
			display_order    INTEGER NOT NULL DEFAULT 0,
			active           BOOLEAN NOT NULL DEFAULT TRUE,
			created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE TABLE IF NOT EXISTS issues (
			id               SERIAL PRIMARY KEY,
			title            TEXT NOT NULL,
			description      TEXT NOT NULL DEFAULT '',
			category_id      INTEGER REFERENCES issue_categories (id) ON DELETE SET NULL,
			department_slug  TEXT,
			district_id      INTEGER REFERENCES districts (id) ON DELETE SET NULL,
			taluk_id         INTEGER REFERENCES taluks (id) ON DELETE SET NULL,
			location_text    TEXT NOT NULL DEFAULT '',
			latitude         DOUBLE PRECISION,
			longitude        DOUBLE PRECISION,
			photo_url        TEXT NOT NULL DEFAULT '',
			reporter_user_id UUID REFERENCES users (id) ON DELETE SET NULL,
			reporter_name    TEXT NOT NULL DEFAULT '',
			status           TEXT NOT NULL DEFAULT 'submitted'
			                   CHECK (status IN ('submitted','acknowledged','in_progress','resolved','rejected','closed')),
			severity         TEXT NOT NULL DEFAULT 'medium'
			                   CHECK (severity IN ('low','medium','high','critical')),
			upvotes          INTEGER NOT NULL DEFAULT 0,
			created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE INDEX IF NOT EXISTS idx_issues_category ON issues (category_id);
		CREATE INDEX IF NOT EXISTS idx_issues_district ON issues (district_id);
		CREATE INDEX IF NOT EXISTS idx_issues_status ON issues (status);
		CREATE INDEX IF NOT EXISTS idx_issues_department ON issues (department_slug);
		CREATE INDEX IF NOT EXISTS idx_issues_created ON issues (created_at DESC);

		-- Community peer-verification model (supersedes the legacy staff status column,
		-- which is left in place but unused). Two gates (report + fix); each is confirmed
		-- or disputed by citizens other than the reporter. The count/status columns are
		-- denormalized from issue_votes and kept in sync on every vote.
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS report_status TEXT NOT NULL DEFAULT 'pending'
			CHECK (report_status IN ('pending','verified','disputed'));
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS report_confirms INTEGER NOT NULL DEFAULT 0;
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS report_disputes INTEGER NOT NULL DEFAULT 0;
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS fix_status TEXT NOT NULL DEFAULT 'none'
			CHECK (fix_status IN ('none','pending','verified','disputed'));
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS fix_confirms INTEGER NOT NULL DEFAULT 0;
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS fix_disputes INTEGER NOT NULL DEFAULT 0;
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS fixed_at TIMESTAMPTZ;
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS fixed_note TEXT NOT NULL DEFAULT '';
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS fixed_photo_url TEXT NOT NULL DEFAULT '';

		CREATE TABLE IF NOT EXISTS issue_votes (
			issue_id   INTEGER NOT NULL REFERENCES issues (id) ON DELETE CASCADE,
			user_id    UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
			gate       TEXT NOT NULL CHECK (gate IN ('report','fix')),
			value      TEXT NOT NULL CHECK (value IN ('confirm','dispute')),
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			PRIMARY KEY (issue_id, user_id, gate)
		);
		CREATE INDEX IF NOT EXISTS idx_issue_votes_issue ON issue_votes (issue_id, gate);

		ALTER TABLE issues ADD COLUMN IF NOT EXISTS ac_id INTEGER REFERENCES assembly_constituencies (id) ON DELETE SET NULL;
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS village_id INTEGER REFERENCES villages (id) ON DELETE SET NULL;
		CREATE INDEX IF NOT EXISTS idx_issues_ac ON issues (ac_id);
		CREATE INDEX IF NOT EXISTS idx_issues_village ON issues (village_id);
		CREATE INDEX IF NOT EXISTS idx_issues_district_status ON issues (district_id, report_status, fix_status);
		CREATE INDEX IF NOT EXISTS idx_issues_dept_created ON issues (department_slug, created_at DESC);
		CREATE INDEX IF NOT EXISTS idx_issues_taluk_created ON issues (taluk_id, created_at DESC);

		-- Phase 4: cross-portal query performance. Composite speeds the
		-- officialScopeSubquery / portalscope join (department_slug + optional
		-- district_id). The SLA-open partial index lives in ServiceStore.EnsureSchema
		-- instead of here, since service_status/sla_due_at are columns that store adds.
		CREATE INDEX IF NOT EXISTS idx_issues_dept_district ON issues (department_slug, district_id);

		ALTER TABLE issues ADD COLUMN IF NOT EXISTS geom GEOMETRY(POINT, 4326)
		  GENERATED ALWAYS AS (
		    CASE WHEN latitude IS NOT NULL AND longitude IS NOT NULL
		    THEN ST_SetSRID(ST_MakePoint(longitude, latitude), 4326) END
		  ) STORED;
		CREATE INDEX IF NOT EXISTS idx_issues_geom ON issues USING GIST (geom);

		-- Idempotency for report submission: a client-supplied key maps to the
		-- issue it created, so a retried offline-outbox submit returns the
		-- original issue instead of creating a duplicate.
		CREATE TABLE IF NOT EXISTS issue_idempotency (
			key              TEXT PRIMARY KEY,
			reporter_user_id UUID REFERENCES users (id) ON DELETE CASCADE,
			issue_id         INTEGER REFERENCES issues (id) ON DELETE CASCADE,
			created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
		);

		CREATE TABLE IF NOT EXISTS issue_updates (
			id          SERIAL PRIMARY KEY,
			issue_id    INTEGER NOT NULL REFERENCES issues (id) ON DELETE CASCADE,
			user_id     UUID REFERENCES users (id) ON DELETE SET NULL,
			body        TEXT NOT NULL DEFAULT '',
			photo_url   TEXT NOT NULL DEFAULT '',
			update_type TEXT NOT NULL DEFAULT 'note' CHECK (update_type IN ('note','fix_evidence','official_reply','police_action')),
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE INDEX IF NOT EXISTS idx_issue_updates_issue ON issue_updates (issue_id, created_at DESC);

		-- Canonical owner of the issue_updates.update_type CHECK. Every kind any
		-- store writes must be listed here. This used to be rebuilt independently by
		-- officials.go and police_action_log.go (a boot-order hazard) — it is now
		-- defined once, in the base-table owner. Fresh tables get the full set from
		-- the CREATE above; a table pre-existing with an older set (e.g. seeded by
		-- db/init) is upgraded ONCE here. The guard avoids taking an ACCESS EXCLUSIVE
		-- lock on every boot (which otherwise deadlocks parallel schema setup in tests
		-- that share a database, and needlessly churns locks in production).
		DO $$
		BEGIN
			IF NOT EXISTS (
				SELECT 1 FROM pg_constraint
				WHERE conname = 'issue_updates_update_type_check'
				  AND pg_get_constraintdef(oid) LIKE '%police_action%'
			) THEN
				ALTER TABLE issue_updates DROP CONSTRAINT IF EXISTS issue_updates_update_type_check;
				ALTER TABLE issue_updates ADD CONSTRAINT issue_updates_update_type_check
					CHECK (update_type IN ('note','fix_evidence','official_reply','police_action'));
			END IF;
		END $$;

		ALTER TABLE issues ADD COLUMN IF NOT EXISTS bribe_amount_demanded DOUBLE PRECISION;
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS bribe_amount_paid DOUBLE PRECISION;
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS bribe_payment_method TEXT NOT NULL DEFAULT '';

		-- Reporter-controlled visibility. A hidden issue (is_public = FALSE) is shown
		-- only to its reporter and is excluded from every public surface (list, map,
		-- leaderboard, official queue, stats).
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS is_public BOOLEAN NOT NULL DEFAULT TRUE;
		CREATE INDEX IF NOT EXISTS idx_issues_public ON issues (is_public) WHERE is_public;
		-- Moderator lock: a hidden issue the reporter may not re-publish.
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS visibility_locked BOOLEAN NOT NULL DEFAULT FALSE;

		-- Category-specific parameters (see CategoryField). Generalises the bribery
		-- columns above so any category can declare its own fields without a migration.
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS attributes JSONB NOT NULL DEFAULT '{}'::jsonb;

		-- Optional link to the government facility the issue is about, set when a
		-- citizen reports from a hospital page. Soft reference (no FK) so the column
		-- is independent of hospital-table seeding/ordering; powers the per-hospital
		-- issue list on the hospital page.
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS hospital_id BIGINT;
		CREATE INDEX IF NOT EXISTS idx_issues_hospital ON issues (hospital_id) WHERE hospital_id IS NOT NULL;

		-- Optional link to the police station the issue is routed to (nearest station
		-- for a crime/safety report) or is about (reported from a station page). Soft
		-- reference; powers the per-station issue list and crime-routing transparency.
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS police_station_id BIGINT;
		CREATE INDEX IF NOT EXISTS idx_issues_police_station ON issues (police_station_id) WHERE police_station_id IS NOT NULL;

		-- The specialised police wing / directorate this issue is routed to (DVAC,
		-- Singappenn Padai, Cyber Crime Wing …), resolved from category + sub-type.
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS wing_slug TEXT;
		CREATE INDEX IF NOT EXISTS idx_issues_wing ON issues (wing_slug) WHERE wing_slug IS NOT NULL;

		-- The statewide delivery agency / board that actually works the issue
		-- (TANGEDCO for power, TNPCB for pollution, TWAD/CMWSSB for water …),
		-- resolved from the category. Name/abbr come from the deliverydata catalog.
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS delivery_agency_slug TEXT;
		CREATE INDEX IF NOT EXISTS idx_issues_delivery_agency ON issues (delivery_agency_slug) WHERE delivery_agency_slug IS NOT NULL;

		-- Admin-managed category columns. confidential suppresses community voting and
		-- defaults reports to private. fields stores the sub-fields schema in the DB so
		-- admins can manage them without a code deploy. admin_modified prevents the seed
		-- from overwriting categories that an admin has customised.
		ALTER TABLE issue_categories ADD COLUMN IF NOT EXISTS confidential BOOLEAN NOT NULL DEFAULT FALSE;
		ALTER TABLE issue_categories ADD COLUMN IF NOT EXISTS fields JSONB NOT NULL DEFAULT '[]'::jsonb;
		ALTER TABLE issue_categories ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT now();
		ALTER TABLE issue_categories ADD COLUMN IF NOT EXISTS admin_modified BOOLEAN NOT NULL DEFAULT FALSE;

		-- Phase 3: Police action track — PARALLEL to the community peer-verification
		-- gates (report_status / fix_status / display_status). Police officers change
		-- this track via POST /issues/{id}/police-action; citizens see both tracks.
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS police_status TEXT NOT NULL DEFAULT ''
			CHECK (police_status IN ('','acknowledged','in_progress','action_taken','resolved'));
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS police_status_at TIMESTAMPTZ;
		-- First-transition timestamps feed Phase 4 response-time metrics.
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS police_acknowledged_at TIMESTAMPTZ;
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS police_resolved_at    TIMESTAMPTZ;
		-- FIR / CSR reference number posted by the police officer.
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS police_fir_ref TEXT NOT NULL DEFAULT '';
		-- The officer who last acted on this issue.
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS police_acted_by UUID REFERENCES users (id) ON DELETE SET NULL;
		CREATE INDEX IF NOT EXISTS idx_issues_police_status ON issues (police_status) WHERE police_status <> '';`)
	if err != nil {
		return err
	}
	if err := s.ensureReviewSchema(ctx); err != nil {
		return err
	}
	s.ensureScaleIndexes(ctx)
	return nil
}

// ensureScaleIndexes builds the Phase-2a scale indexes (pg_trgm + covering/GIN)
// OUTSIDE the main schema batch and BEST-EFFORT — a failure here must never block
// startup:
//   - CONCURRENTLY avoids the ACCESS EXCLUSIVE lock a plain CREATE INDEX takes on a
//     populated `issues` table (which would stall the whole grievance loop during
//     the deploy that runs the build); CONCURRENTLY can't run inside a transaction,
//     so each statement is its own Exec.
//   - CREATE EXTENSION needs elevated privileges; on a managed/locked-down prod DB
//     where the app role lacks them it errors — we log and move on (search falls
//     back to a sequential scan until an operator installs pg_trgm out-of-band)
//     rather than failing EnsureSchema and refusing to boot.
func (s *IssueStore) ensureScaleIndexes(ctx context.Context) {
	for _, stmt := range []string{
		`CREATE EXTENSION IF NOT EXISTS pg_trgm`,
		`CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_issues_created_id_public ON issues (created_at DESC, id DESC) WHERE is_public`,
		`CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_issues_title_trgm ON issues USING gin (title gin_trgm_ops)`,
		`CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_issues_description_trgm ON issues USING gin (description gin_trgm_ops)`,
	} {
		if _, err := s.pool.Exec(ctx, stmt); err != nil {
			log.Printf("EnsureSchema: scale index best-effort skipped (%.60q): %v", stmt, err)
		}
	}
}

// BackfillAC assigns an assembly constituency to issues that lack one (ac_id IS
// NULL), using the same PostGIS point-in-polygon lookup the report form uses for
// GPS auto-detect. For each issue it probes, in order of precision, the issue's own
// GPS geotag, then an interior point of its village, then an interior point of its
// taluk; the first probe that falls inside an AC boundary wins. Idempotent: only
// NULL-ac rows are touched, and only when a polygon actually contains the probe
// point — so it is safe to run on every boot to self-heal legacy rows created
// before the AC became mandatory. Requires assembly_constituencies.geom to be
// populated (TNGIS sync); with no geometry it matches nothing and updates zero
// rows. Returns the number of issues that received an AC.
func (s *IssueStore) BackfillAC(ctx context.Context) (int64, error) {
	tag, err := s.pool.Exec(ctx, `
		WITH probe AS (
			SELECT i.id,
				COALESCE(
					CASE WHEN i.latitude IS NOT NULL AND i.longitude IS NOT NULL
						THEN ST_SetSRID(ST_MakePoint(i.longitude, i.latitude), 4326) END,
					(SELECT ST_PointOnSurface(v.geom) FROM villages v WHERE v.id = i.village_id AND v.geom IS NOT NULL),
					(SELECT ST_PointOnSurface(t.geom) FROM taluks   t WHERE t.id = i.taluk_id   AND t.geom IS NOT NULL)
				) AS pt
			FROM issues i
			WHERE i.ac_id IS NULL
		)
		UPDATE issues i
		SET ac_id = ac.id, updated_at = now()
		FROM probe
		JOIN assembly_constituencies ac
			ON ac.geom IS NOT NULL AND ST_Within(probe.pt, ac.geom)
		WHERE i.id = probe.id AND probe.pt IS NOT NULL`)
	return tag.RowsAffected(), err
}

// Verification thresholds: a gate needs this many distinct confirmations to be
// marked verified, or this many disputes to be flagged / reopened.
const (
	verifyThreshold  = 3
	disputeThreshold = 3
)

var (
	ErrIssueNotFound      = errors.New("issue not found")
	ErrDuplicateInFlight  = errors.New("a submission with this idempotency key is still in flight")
	ErrReporterCannotVote = errors.New("the reporter cannot verify their own issue")
	ErrFixNotStarted      = errors.New("issue has not been marked fixed yet")
	ErrNotReporter        = errors.New("only the reporter can mark this issue fixed")
	ErrVotingDisabled     = errors.New("community verification is disabled for this category")
	ErrCannotReassign     = errors.New("only the reporter or an admin can change the department")
	ErrVisibilityLocked   = errors.New("NammaTN moderators have kept this report out of public view, so it cannot be made public")
)

// gateStatus derives a gate's status from its confirm/dispute tallies. Disputes win
// ties so a contested issue is not shown as verified.
func gateStatus(confirms, disputes int) string {
	switch {
	case disputes >= disputeThreshold && disputes >= confirms:
		return "disputed"
	case confirms >= verifyThreshold:
		return "verified"
	default:
		return "pending"
	}
}

// displayStatus collapses the two gates into one badge state for lists/maps.
func displayStatus(reportStatus, fixStatus string) string {
	switch fixStatus {
	case "verified":
		return "resolved"
	case "pending":
		return "fix_pending"
	case "disputed":
		return "fix_disputed"
	}
	switch reportStatus {
	case "verified":
		return "verified"
	case "disputed":
		return "disputed"
	}
	return "unverified"
}

func (s *IssueStore) CategoriesSeeded(ctx context.Context) (bool, error) {
	var count int
	err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM issue_categories`).Scan(&count)
	return count > 0, err
}

// SeedCategories upserts the issue taxonomy by slug (idempotent). It is the single
// source of truth for categories and the category -> department routing map.
// Admin-modified categories (admin_modified = TRUE) are never overwritten by the seed
// so that customisations survive server restarts.
func (s *IssueStore) SeedCategories(ctx context.Context) (int, error) {
	for _, c := range seedCategories {
		fields := categoryFields[c.Slug]
		fieldsJSON, err := json.Marshal(fields)
		if err != nil || fieldsJSON == nil {
			fieldsJSON = []byte("[]")
		}
		if _, err := s.pool.Exec(ctx, `
			INSERT INTO issue_categories
				(slug, name, name_local, description, department_slug, icon, default_severity, display_order, confidential, fields, active)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, TRUE)
			ON CONFLICT (slug) DO UPDATE SET
				name             = CASE WHEN issue_categories.admin_modified THEN issue_categories.name             ELSE EXCLUDED.name             END,
				name_local       = CASE WHEN issue_categories.admin_modified THEN issue_categories.name_local       ELSE EXCLUDED.name_local       END,
				description      = CASE WHEN issue_categories.admin_modified THEN issue_categories.description      ELSE EXCLUDED.description      END,
				department_slug  = CASE WHEN issue_categories.admin_modified THEN issue_categories.department_slug  ELSE EXCLUDED.department_slug  END,
				icon             = CASE WHEN issue_categories.admin_modified THEN issue_categories.icon             ELSE EXCLUDED.icon             END,
				default_severity = CASE WHEN issue_categories.admin_modified THEN issue_categories.default_severity ELSE EXCLUDED.default_severity END,
				display_order    = CASE WHEN issue_categories.admin_modified THEN issue_categories.display_order    ELSE EXCLUDED.display_order    END,
				confidential     = CASE WHEN issue_categories.admin_modified THEN issue_categories.confidential     ELSE EXCLUDED.confidential     END,
				fields           = CASE WHEN issue_categories.admin_modified THEN issue_categories.fields           ELSE EXCLUDED.fields           END,
				active           = TRUE`,
			c.Slug, c.Name, c.NameLocal, c.Description, c.DepartmentSlug, c.Icon, c.DefaultSeverity, c.DisplayOrder, c.Confidential, fieldsJSON); err != nil {
			return 0, err
		}
	}
	return len(seedCategories), nil
}

// ListCategories returns the active categories in display order.
func (s *IssueStore) ListCategories(ctx context.Context) ([]IssueCategory, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, slug, name, COALESCE(name_local,''), COALESCE(description,''),
			COALESCE(department_slug,''), COALESCE(icon,''), default_severity, display_order,
			confidential, COALESCE(fields, '[]'::jsonb)
		FROM issue_categories
		WHERE active = TRUE
		ORDER BY display_order, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []IssueCategory
	for rows.Next() {
		var c IssueCategory
		var fieldsJSON []byte
		if err := rows.Scan(&c.ID, &c.Slug, &c.Name, &c.NameLocal, &c.Description,
			&c.DepartmentSlug, &c.Icon, &c.DefaultSeverity, &c.DisplayOrder,
			&c.Confidential, &fieldsJSON); err != nil {
			return nil, err
		}
		if len(fieldsJSON) > 2 { // not empty array "[]"
			_ = json.Unmarshal(fieldsJSON, &c.Fields)
		}
		if len(c.Fields) == 0 {
			c.Fields = categoryFields[c.Slug] // fallback to static map
		}
		c.Active = true
		items = append(items, c)
	}
	return items, rows.Err()
}

// ValidateAttributes coerces and validates submitted category-specific parameters
// against the category's field schema. Unknown keys are dropped, required fields are
// enforced, selects must match a declared option, numbers must parse and be
// non-negative, and free text is trimmed and length-capped. Returns the cleaned
// attribute map and an error message ("" when valid). Categories with no declared
// fields yield an empty map (any submitted attributes are ignored).
func ValidateAttributes(categorySlug string, raw map[string]any) (map[string]any, string) {
	fields := categoryFields[categorySlug]
	out := map[string]any{}
	if len(fields) == 0 {
		return out, ""
	}
	for _, f := range fields {
		v := raw[f.Key]
		switch f.Type {
		case "checkbox":
			if asBool(v) {
				out[f.Key] = true
			}
		case "number":
			s := strings.TrimSpace(attrString(v))
			if s == "" {
				if f.Required {
					return nil, f.Label + " is required"
				}
				continue
			}
			num, err := strconv.ParseFloat(s, 64)
			if err != nil {
				return nil, f.Label + " must be a number"
			}
			if num < 0 {
				return nil, f.Label + " must be non-negative"
			}
			out[f.Key] = num
		case "select":
			s := strings.TrimSpace(attrString(v))
			if s == "" {
				if f.Required {
					return nil, f.Label + " is required"
				}
				continue
			}
			valid := false
			for _, opt := range f.Options {
				if opt == s {
					valid = true
					break
				}
			}
			if !valid {
				return nil, "invalid value for " + f.Label
			}
			out[f.Key] = s
		default: // text, textarea, tel, date
			s := strings.TrimSpace(attrString(v))
			if s == "" {
				if f.Required {
					return nil, f.Label + " is required"
				}
				continue
			}
			max := 500
			if f.Type == "textarea" {
				max = 2000
			}
			if len(s) > max {
				s = s[:max]
			}
			out[f.Key] = s
		}
	}
	return out, ""
}

// asBool interprets a JSON value as a checkbox boolean.
func asBool(v any) bool {
	switch t := v.(type) {
	case bool:
		return t
	case string:
		return t == "true" || t == "on" || t == "1"
	case float64:
		return t != 0
	default:
		return false
	}
}

// attrString renders a JSON attribute value as a trimmed string for validation.
func attrString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case bool:
		if t {
			return "true"
		}
		return "false"
	case nil:
		return ""
	default:
		return fmt.Sprintf("%v", t)
	}
}

// lookupCategory resolves a category slug to its id, responsible department and
// default severity. Returns ok=false when the slug is unknown.
func (s *IssueStore) lookupCategory(ctx context.Context, slug string) (id int, departmentSlug, defaultSeverity string, ok bool, err error) {
	err = s.pool.QueryRow(ctx,
		`SELECT id, COALESCE(department_slug,''), default_severity FROM issue_categories WHERE slug = $1 AND active = TRUE`,
		slug).Scan(&id, &departmentSlug, &defaultSeverity)
	if err != nil {
		if strings.Contains(err.Error(), "no rows") {
			return 0, "", "", false, nil
		}
		return 0, "", "", false, err
	}
	return id, departmentSlug, defaultSeverity, true, nil
}

// ErrUnknownCategory is returned by Create when the category slug is not recognised.
type ErrUnknownCategory struct{ Slug string }

func (e ErrUnknownCategory) Error() string { return "unknown issue category: " + e.Slug }

// Create inserts a new issue, routing it to the responsible department (snapshotted
// from the category) and returns the new issue id.
func (s *IssueStore) Create(ctx context.Context, in CreateIssueInput) (int, error) {
	categoryID, departmentSlug, defaultSeverity, ok, err := s.lookupCategory(ctx, in.CategorySlug)
	if err != nil {
		return 0, err
	}
	if !ok {
		return 0, ErrUnknownCategory{Slug: in.CategorySlug}
	}

	// AC-only reports (the mandatory constituency picker without the optional
	// details expander) must still land in a district: district scoping drives
	// the board filters, district stats, routing's rural heuristic and the
	// local-contact joins. Backfill it from the constituency.
	if in.DistrictID == 0 && in.AcID > 0 {
		var dID *int
		if err := s.pool.QueryRow(ctx,
			`SELECT district_id FROM assembly_constituencies WHERE id = $1`, in.AcID).Scan(&dID); err == nil && dID != nil {
			in.DistrictID = *dID
		}
	}

	// A title the app made up from the category name says nothing about the
	// problem; the reporter's own form answers do.
	in.Title = s.improveAutoTitle(ctx, in.Title, in.CategorySlug, in.AcID, in.Attributes)

	route, err := s.routeIssue(ctx, in, departmentSlug)
	if err != nil {
		return 0, err
	}

	severity := in.Severity
	if severity == "" {
		severity = defaultSeverity
	}

	// Category-specific parameters → JSONB (already validated by the handler).
	attrJSON := []byte("{}")
	if len(in.Attributes) > 0 {
		if b, mErr := json.Marshal(in.Attributes); mErr == nil {
			attrJSON = b
		}
	}

	var districtID, talukID, villageID, acID, reporterID any
	if in.DistrictID > 0 {
		districtID = in.DistrictID
	}
	if in.TalukID > 0 {
		talukID = in.TalukID
	}
	if in.VillageID > 0 {
		villageID = in.VillageID
	}
	if in.AcID > 0 {
		acID = in.AcID
	}
	if in.ReporterID != "" {
		reporterID = in.ReporterID
	}

	bribePaymentMethod := in.BribePaymentMethod
	if in.CategorySlug != "corruption-bribery" {
		bribePaymentMethod = ""
	}
	// Encrypt the bribe payment method at rest (sensitive, never aggregated).
	// No-op when no DATA_ENCRYPTION_KEY is configured.
	if enc, err := s.cipher.Encrypt(bribePaymentMethod); err == nil {
		bribePaymentMethod = enc
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	// Idempotent submission: reserve the client key. If it already maps to an
	// issue, return that one (a retried outbox submit), never a duplicate.
	if in.IdempotencyKey != "" {
		var rid any
		if in.ReporterID != "" {
			rid = in.ReporterID
		}
		var reserved int
		err := tx.QueryRow(ctx, `
			INSERT INTO issue_idempotency (key, reporter_user_id) VALUES ($1, $2)
			ON CONFLICT (key) DO NOTHING RETURNING 1`, in.IdempotencyKey, rid).Scan(&reserved)
		if errors.Is(err, pgx.ErrNoRows) {
			var existing *int
			if qerr := tx.QueryRow(ctx, `SELECT issue_id FROM issue_idempotency WHERE key = $1`, in.IdempotencyKey).Scan(&existing); qerr != nil {
				return 0, qerr
			}
			if existing != nil {
				return *existing, nil
			}
			return 0, ErrDuplicateInFlight
		} else if err != nil {
			return 0, err
		}
	}

	var id int
	err = tx.QueryRow(ctx, `
		INSERT INTO issues
			(title, description, category_id, department_slug, district_id, taluk_id, village_id, ac_id,
			 location_text, latitude, longitude, photo_url, reporter_user_id, reporter_name, severity,
			 bribe_amount_demanded, bribe_amount_paid, bribe_payment_method, is_public, attributes, hospital_id, police_station_id, wing_slug, water_asset_id, road_asset_id, local_body_id, delivery_agency_slug, mineral_asset_id, ward_id)
		VALUES ($1, $2, $3, NULLIF($4,''), $5, $6, NULLIF($7::int,0), NULLIF($8::int,0), $9, NULLIF($10::float8,0), NULLIF($11::float8,0), $12, $13, $14, $15, $16, $17, $18, $19, $20::jsonb, NULLIF($21::int,0), NULLIF($22::int,0), NULLIF($23,''), NULLIF($24::int,0), NULLIF($25::int,0), NULLIF($26::int,0), NULLIF($27,''), NULLIF($28::int,0), NULLIF($29::int,0))
		RETURNING id`,
		in.Title, in.Description, categoryID, route.departmentSlug, districtID, talukID, villageID, acID,
		in.LocationText, in.Latitude, in.Longitude, in.PhotoURL, reporterID, in.ReporterName, severity,
		in.BribeAmountDemanded, in.BribeAmountPaid, bribePaymentMethod, in.IsPublic, string(attrJSON), in.HospitalID, route.policeStationID, route.wingSlug, route.waterAssetID, in.RoadAssetID, route.localBodyID, route.deliveryAgencySlug, in.MineralAssetID, route.wardID).Scan(&id)
	if err != nil {
		return 0, err
	}
	if in.IdempotencyKey != "" {
		if _, err := tx.Exec(ctx, `UPDATE issue_idempotency SET issue_id = $1 WHERE key = $2`, id, in.IdempotencyKey); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	s.awardBadges(ctx, in.ReporterID)
	if !in.IsPublic && in.PhotoURL != "" {
		s.syncMediaIfHidden(ctx, id)
	}
	return id, nil
}

// issueRoute is who a report goes to, worked out from its category, answers and
// place: when it is filed, and again when a review corrects one of those.
type issueRoute struct {
	departmentSlug     string
	policeStationID    int
	wingSlug           string
	waterAssetID       int
	localBodyID        int
	wardID             int
	deliveryAgencySlug string
}

func (s *IssueStore) routeIssue(ctx context.Context, in CreateIssueInput, defaultDept string) (issueRoute, error) {
	// Route to the responsible department: a valid manual override wins, else the
	// category default with a rural heuristic.
	departmentSlug, err := s.resolveDepartment(ctx, in, defaultDept)
	if err != nil {
		return issueRoute{}, err
	}

	// Crime / safety reports also carry a jurisdictional police station alongside
	// the department. An explicit station (reported from a station page) wins;
	// otherwise route to the nearest mapped station, biased to the type that handles
	// the category (women-safety → All-Women Police Station). Best-effort: with no
	// location or no nearby mapped station it stays unset (Zero-FIR — any station is
	// valid), so routing accuracy never blocks a report.
	policeStationID := in.PoliceStationID
	if policeStationID == 0 && policeRoutableCategory(in.CategorySlug) && in.Latitude != 0 && in.Longitude != 0 {
		if id, rErr := s.nearestStationID(ctx, in.Latitude, in.Longitude, preferredStationType(in.CategorySlug)); rErr == nil {
			policeStationID = id
		}
	}

	// Specialised wing / directorate routing (DVAC, Singappenn Padai, Cyber Crime
	// Wing …) from the category + its sub-type (crimeType / incidentType). "" when
	// no specialised wing applies — the issue stays with the department + station.
	wingSlug := policedata.WingForIssue(in.CategorySlug, mapAttrString(in.Attributes, "crimeType"), mapAttrString(in.Attributes, "incidentType"))

	// Waterbody reports are tagged to the water asset they are about. An explicit
	// asset (reported from a waterbody page) wins; otherwise a located report is
	// tagged to the nearest active asset within 2 km. Best-effort: reports away
	// from any mapped waterbody simply stay untagged.
	waterAssetID := in.WaterAssetID
	if waterAssetID == 0 && waterAssetCategories[in.CategorySlug] && in.Latitude != 0 && in.Longitude != 0 {
		if id, wErr := s.nearestWaterAssetID(ctx, in.Latitude, in.Longitude, 2.0); wErr == nil {
			waterAssetID = id
		}
	}

	// Local-body routing: urban civic categories (streetlights, water, drainage,
	// town roads …) are executed by the City Corporation / Municipality that
	// contains the point, not the state department. Best-effort — a rural point
	// resolves to no body and stays with its department (Rural Development).
	var localBodyID int
	if localBodyRoutableCategories[in.CategorySlug] && in.Latitude != 0 && in.Longitude != 0 {
		if id, lErr := s.resolveLocalBodyID(ctx, in.Latitude, in.Longitude, in.DistrictID); lErr == nil {
			localBodyID = id
		}
	}

	// Ward jurisdiction: every located report is tagged with the ULB ward that
	// contains it (finest urban unit — rural points fall in no ward polygon and
	// rely on village_id instead). Unconditional, unlike local-body ROUTING above:
	// knowing the ward is jurisdiction information, not an executing-authority
	// decision, so it applies to every category. Best-effort.
	var wardID int
	if in.Latitude != 0 && in.Longitude != 0 {
		if id, wErr := s.resolveWardID(ctx, in.Latitude, in.Longitude); wErr == nil {
			wardID = id
		}
	}

	// Delivery-agency routing: the statewide board that actually works the issue
	// (TANGEDCO / TNPCB / TNCSC). Water/sewerage goes to the board (TWAD, or
	// CMWSSB in Chennai) only when no urban local body owns the location — inside
	// a corporation the local body above is the executing authority.
	deliveryAgencySlug := deliverydata.AgencyForCategory(in.CategorySlug)
	if deliveryAgencySlug == "" && localBodyID == 0 && deliverydata.WaterBoardCategory(in.CategorySlug) {
		deliveryAgencySlug = deliverydata.WaterBoard(s.districtName(ctx, in.DistrictID))
	}

	return issueRoute{
		departmentSlug: departmentSlug, policeStationID: policeStationID, wingSlug: wingSlug,
		waterAssetID: waterAssetID, localBodyID: localBodyID, wardID: wardID,
		deliveryAgencySlug: deliveryAgencySlug,
	}, nil
}

// ruralRerouteCategories are municipal categories that, in a rural (village-level)
// location, are the panchayat's responsibility rather than the urban local body.
// A point inside a town's boundary is never rural (inUrbanLocalBody).
var ruralRerouteCategories = map[string]bool{
	"streetlights": true, "water-supply": true, "drainage-sewage": true,
	"garbage-sanitation": true, "stray-animals": true, "public-safety-hazards": true,
}

// policeRoutableCategories are the categories that, in addition to their government
// department (Home), are routed to a jurisdictional police station. Bribery is
// deliberately excluded — corruption goes to the Directorate of Vigilance &
// Anti-Corruption (DVAC), not the police.
var policeRoutableCategories = map[string]bool{
	"crime-reporting": true,
	"women-safety":    true,
}

func policeRoutableCategory(slug string) bool { return policeRoutableCategories[slug] }

// preferredStationType biases nearest-station routing for a category, or "" for the
// nearest station of any type.
func preferredStationType(slug string) string {
	if slug == "women-safety" {
		return "all_women"
	}
	return ""
}

// nearestStationID returns the id of the police station nearest to a point,
// preferring preferredType when set. Returns 0 when no mapped station exists.
func (s *IssueStore) nearestStationID(ctx context.Context, lat, lng float64, preferredType string) (int, error) {
	order := "ps.geom <-> ST_SetSRID(ST_MakePoint($1,$2),4326)"
	args := []any{lng, lat}
	if preferredType != "" {
		args = append(args, preferredType)
		order = fmt.Sprintf("(CASE WHEN ps.station_type = $%d THEN 0 ELSE 1 END), %s", len(args), order)
	}
	var id int
	err := s.pool.QueryRow(ctx, fmt.Sprintf(`
		SELECT ps.id FROM police_stations ps
		WHERE ps.geom IS NOT NULL
		ORDER BY %s
		LIMIT 1`, order), args...).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return id, err
}

// waterAssetCategories are the PWD / WRD categories whose reports are about a
// specific waterbody, so a located report is auto-tagged to the nearest mapped
// water asset (see nearestWaterAssetID).
var waterAssetCategories = map[string]bool{
	"water-bodies":      true,
	"dams-canals":       true,
	"flooding-drainage": true,
}

// nearestWaterAssetID returns the nearest active water asset within maxKm of a
// point, or 0 when none is close enough. Distance-capped — unlike police-station
// routing, "some waterbody far away" is a wrong tag, not a fallback.
func (s *IssueStore) nearestWaterAssetID(ctx context.Context, lat, lng, maxKm float64) (int, error) {
	var id int
	err := s.pool.QueryRow(ctx, `
		SELECT wa.id FROM water_assets wa
		WHERE wa.active AND wa.geom IS NOT NULL
		  AND ST_DWithin(wa.geom::geography, ST_SetSRID(ST_MakePoint($1,$2),4326)::geography, $3)
		ORDER BY wa.geom <-> ST_SetSRID(ST_MakePoint($1,$2),4326)
		LIMIT 1`, lng, lat, maxKm*1000).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return id, err
}

// localBodyRoutableCategories are the civic categories that an urban local body
// (City Corporation / Municipality / Town Panchayat) actually EXECUTES on the
// ground. A located report in one of these is tagged to the responsible local
// body (see resolveLocalBodyID) alongside its policy department. In rural
// locations no body contains/neighbours the point, so it stays with the
// department (Rural Development & Panchayat Raj) — the responsibility axis the
// rural heuristic in resolveDepartment already handles.
var localBodyRoutableCategories = map[string]bool{
	"streetlights": true, "water-supply": true, "drainage-sewage": true,
	"garbage-sanitation": true, "stray-animals": true, "public-safety-hazards": true,
	"encroachment": true, "roads-potholes": true, "flooding-drainage": true,
}

// localBodyProximityCapMeters bounds the nearest-centroid fallback used before
// TNGIS boundary polygons are synced: a point farther than this from any
// corporation centre is treated as outside every local body (rural / small town
// not yet in the registry) and stays with the department.
const localBodyProximityCapMeters = 12000.0

// resolveLocalBodyID returns the local body responsible for a point: the
// containing boundary when TNGIS polygons are present, else the nearest
// corporation centroid within localBodyProximityCapMeters (biased to the issue's
// district when known). Returns 0 when no body applies — the caller leaves the
// issue with its department only. Best-effort: never blocks a report.
func (s *IssueStore) resolveLocalBodyID(ctx context.Context, lat, lng float64, districtID int) (int, error) {
	// kind <> 'ward' throughout: ward rows share the table (and nest inside their
	// ULB polygon), but the executing authority is always the top-level body —
	// the ward is recorded separately on issues.ward_id.
	var id int
	err := s.pool.QueryRow(ctx, `
		SELECT id FROM local_bodies
		WHERE active AND geom IS NOT NULL AND kind <> '`+LocalBodyWard+`'
		  AND ST_Contains(geom, ST_SetSRID(ST_MakePoint($1,$2),4326))
		ORDER BY id LIMIT 1`, lng, lat).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return 0, err
	}
	args := []any{lng, lat, localBodyProximityCapMeters}
	districtCond := ""
	if districtID > 0 {
		args = append(args, districtID)
		districtCond = fmt.Sprintf("AND (district_id = $%d OR district_id IS NULL)", len(args))
	}
	err = s.pool.QueryRow(ctx, fmt.Sprintf(`
		SELECT id FROM local_bodies
		WHERE active AND centroid IS NOT NULL AND kind <> '`+LocalBodyWard+`' %s
		  AND ST_DWithin(centroid::geography, ST_SetSRID(ST_MakePoint($1,$2),4326)::geography, $3)
		ORDER BY centroid <-> ST_SetSRID(ST_MakePoint($1,$2),4326)
		LIMIT 1`, districtCond), args...).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return id, err
}

// resolveWardID returns the ULB ward (kind='ward' local_bodies row) containing a
// point, or 0 when the point falls in no mapped ward (rural, or a town whose
// wards TNGIS doesn't carry). Best-effort — never blocks a report.
func (s *IssueStore) resolveWardID(ctx context.Context, lat, lng float64) (int, error) {
	var id int
	err := s.pool.QueryRow(ctx, `
		SELECT id FROM local_bodies
		WHERE active AND geom IS NOT NULL AND kind = 'ward'
		  AND ST_Contains(geom, ST_SetSRID(ST_MakePoint($1,$2),4326))
		ORDER BY id LIMIT 1`, lng, lat).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return id, err
}

// BackfillWards assigns the containing ULB ward to every located issue that
// lacks one, mirroring BackfillAC. Idempotent (only NULL ward_id rows with a
// geotag are touched) and safe to run on every boot after the ward snapshot
// import — it self-heals issues reported before the ward layer existed. Returns
// the number of issues tagged.
func (s *IssueStore) BackfillWards(ctx context.Context) (int64, error) {
	tag, err := s.pool.Exec(ctx, `
		UPDATE issues i
		SET ward_id = w.id, updated_at = now()
		FROM local_bodies w
		WHERE i.ward_id IS NULL AND i.geom IS NOT NULL
		  AND w.kind = 'ward' AND w.active AND w.geom IS NOT NULL
		  AND ST_Contains(w.geom, i.geom)`)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), err
}

// BackfillLocalBodies assigns the executing local body to located issues in
// local-body-routable categories that lack one. Create-time routing has always
// done this, but before the ward snapshot shipped statewide ULB outlines the
// containment lookup only covered the 25 corporations — this self-heals the
// rest (and legacy rows) on boot. Idempotent; returns issues tagged.
func (s *IssueStore) BackfillLocalBodies(ctx context.Context) (int64, error) {
	slugs := make([]string, 0, len(localBodyRoutableCategories))
	for slug := range localBodyRoutableCategories {
		slugs = append(slugs, slug)
	}
	tag, err := s.pool.Exec(ctx, `
		UPDATE issues i
		SET local_body_id = lb.id, updated_at = now()
		FROM issue_categories c, local_bodies lb
		WHERE i.local_body_id IS NULL AND i.geom IS NOT NULL
		  AND c.id = i.category_id AND c.slug = ANY($1)
		  AND lb.active AND lb.geom IS NOT NULL AND lb.kind <> '`+LocalBodyWard+`'
		  AND ST_Contains(lb.geom, i.geom)`, slugs)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), err
}

// districtName returns a district's name for id, or "" when unknown. Used to pick
// the water/sewerage board (CMWSSB in Chennai, else TWAD). Best-effort.
func (s *IssueStore) districtName(ctx context.Context, id int) string {
	if id <= 0 {
		return ""
	}
	var name string
	if err := s.pool.QueryRow(ctx, `SELECT name FROM districts WHERE id = $1`, id).Scan(&name); err != nil {
		return ""
	}
	return name
}

// resolveDepartment picks the responsible department: a valid manual override always
// wins; otherwise the category default, refined by the road-class attribute for road
// reports (highways vs municipal vs panchayat ownership) and by a rural heuristic
// that reroutes municipal categories to Rural Development & Panchayat Raj when the
// issue is pinned to a village. Returns ErrUnknownDepartment if an override slug is
// invalid.
func (s *IssueStore) resolveDepartment(ctx context.Context, in CreateIssueInput, defaultDept string) (string, error) {
	if slug := strings.TrimSpace(in.DepartmentSlug); slug != "" {
		ok, err := s.departmentExists(ctx, slug)
		if err != nil {
			return "", err
		}
		if !ok {
			return "", ErrUnknownDepartment{Slug: slug}
		}
		return slug, nil
	}
	if in.CategorySlug == "roads-potholes" {
		if dept := roadClassDepartment(in.Attributes); dept != "" {
			defaultDept = dept
		}
	}
	if in.VillageID > 0 && defaultDept == "municipal-admin" && (ruralRerouteCategories[in.CategorySlug] || in.CategorySlug == "roads-potholes") {
		defaultDept = "rural-development"
	}
	// Revenue villages cover towns too, so a village alone does not make a place
	// rural: inside a corporation, municipality or town panchayat it is the town's.
	if defaultDept == "rural-development" && s.inUrbanLocalBody(ctx, in.Latitude, in.Longitude) {
		return "municipal-admin", nil
	}
	return defaultDept, nil
}

// inUrbanLocalBody reports whether a point lies inside the mapped boundary of an
// urban local body or one of its wards. Unlike resolveLocalBodyID it never takes
// the nearest one: a village beside a town stays the panchayat's. Best-effort.
func (s *IssueStore) inUrbanLocalBody(ctx context.Context, lat, lng float64) bool {
	if lat == 0 || lng == 0 {
		return false
	}
	var inside bool
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM local_bodies
		WHERE active AND geom IS NOT NULL AND ST_Contains(geom, ST_SetSRID(ST_MakePoint($1,$2),4326)))`, lng, lat).Scan(&inside); err != nil {
		slog.Warn("issue routing: urban boundary", "err", err)
	}
	return inside
}

// roadClassDepartment maps the roads-potholes roadClass attribute to the department
// that owns that class of road: NH/SH/district roads belong to Highways & Minor
// Ports, town streets to the urban local body, village roads to the panchayat.
// Empty string means no opinion (fall back to the category default). Option strings
// must match the roadClass select options declared in categoryFields.
func roadClassDepartment(attrs map[string]any) string {
	switch mapAttrString(attrs, "roadClass") {
	case "National highway", "State highway", "District road":
		return "highways"
	case "City / town street":
		return "municipal-admin"
	case "Village / panchayat road":
		return "rural-development"
	}
	return ""
}

// departmentExists reports whether a department with the given slug is known.
func (s *IssueStore) departmentExists(ctx context.Context, slug string) (bool, error) {
	var exists bool
	err := s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM departments WHERE slug = $1)`, slug).Scan(&exists)
	return exists, err
}

// ErrUnknownDepartment is returned when a manual routing override names a department
// that does not exist.
type ErrUnknownDepartment struct{ Slug string }

func (e ErrUnknownDepartment) Error() string { return "unknown department: " + e.Slug }

// votingDisabledCategories are built-in sensitive categories where public community
// peer-verification is suppressed. Admin-created confidential categories are checked
// via the DB confidential flag in the Vote function.
var votingDisabledCategories = map[string]bool{
	"women-safety":       true,
	"crime-reporting":    true,
	"corruption-bribery": true,
	"mining-quarrying":   true,
}

// SensitiveCategory reports whether a category is handled confidentially:
// community voting is suppressed and reports default to private visibility.
func SensitiveCategory(slug string) bool { return votingDisabledCategories[slug] }

// ReassignAuthCheckers bundles the scope-check callables IssueStore.Reassign
// needs to authorize a caller who is neither the issue's reporter nor an admin.
// Each closure captures the caller's identity itself (e.g. via claims.UserID) —
// Reassign only ever passes it (ctx, issueID). A nil OfficialCanAct/HealthCanAct
// means that path is never allowed; an empty PoliceAssignments means the police
// path is skipped (the handler only loads assignments when the caller actually
// holds the police role, to avoid a needless query otherwise).
type ReassignAuthCheckers struct {
	OfficialCanAct    func(ctx context.Context, issueID int) (bool, error)
	HealthCanAct      func(ctx context.Context, issueID int) (bool, error)
	PoliceAssignments []PoliceAssignment
}

// Reassign changes an issue's responsible department to any department in the
// catalog (no curation). Permitted for: the issue's reporter, an admin, or —
// via checkers — an in-scope department official, police officer, or health-tier
// actor. Records a transparent note on the thread. Returns the updated detail
// for the actor. ErrUnknownDepartment / ErrCannotReassign on failure.
func (s *IssueStore) Reassign(ctx context.Context, issueID int, deptSlug, actorID string, isAdmin bool, checkers ReassignAuthCheckers) (*IssueDetail, error) {
	deptSlug = strings.TrimSpace(deptSlug)
	if deptSlug == "" {
		return nil, ErrUnknownDepartment{Slug: deptSlug}
	}
	var deptName string
	if err := s.pool.QueryRow(ctx, `SELECT name FROM departments WHERE slug = $1`, deptSlug).Scan(&deptName); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUnknownDepartment{Slug: deptSlug}
		}
		return nil, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var reporter *string
	if err := tx.QueryRow(ctx, `SELECT reporter_user_id::text FROM issues WHERE id = $1 FOR UPDATE`, issueID).Scan(&reporter); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrIssueNotFound
		}
		return nil, err
	}
	isReporter := reporter != nil && *reporter == actorID
	if !isReporter && !isAdmin {
		allowed := false
		if checkers.OfficialCanAct != nil {
			if ok, err := checkers.OfficialCanAct(ctx, issueID); err == nil && ok {
				allowed = true
			}
		}
		if !allowed && len(checkers.PoliceAssignments) > 0 {
			if ok, err := s.CanActOnIssue(ctx, actorID, issueID, checkers.PoliceAssignments); err == nil && ok {
				allowed = true
			}
		}
		if !allowed && checkers.HealthCanAct != nil {
			if ok, err := checkers.HealthCanAct(ctx, issueID); err == nil && ok {
				allowed = true
			}
		}
		if !allowed {
			return nil, ErrCannotReassign
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE issues SET department_slug = $2, updated_at = now() WHERE id = $1`, issueID, deptSlug); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO issue_updates (issue_id, user_id, body, update_type)
		VALUES ($1, $2, $3, 'note')`,
		issueID, actorID, "Re-routed to "+deptName+"."); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.Get(ctx, issueID, actorID)
}

// issueSelect is shared by List and Get so the scan order never diverges.
const issueSelect = `
	SELECT i.id, i.title, COALESCE(i.description,''), COALESCE(i.category_id,0), COALESCE(c.slug,''),
		COALESCE(c.name,''), COALESCE(c.icon,''), COALESCE(i.department_slug,''), COALESCE(d.name,''),
		COALESCE(i.district_id,0), COALESCE(dist.name,''), COALESCE(i.taluk_id,0), COALESCE(t.name,''),
		COALESCE(i.village_id,0), COALESCE(v.name,''), COALESCE(i.ac_id,0), COALESCE(ac.name,''),
		COALESCE(i.location_text,''), COALESCE(i.latitude,0), COALESCE(i.longitude,0), COALESCE(i.photo_url,''),
		COALESCE(i.reporter_name,''), i.severity,
		i.report_status, i.report_confirms, i.report_disputes,
		i.fix_status, i.fix_confirms, i.fix_disputes,
		i.fixed_at, COALESCE(i.fixed_note,''), COALESCE(i.fixed_photo_url,''),
		i.created_at, i.updated_at, COALESCE(i.reporter_user_id::text,''),
		i.bribe_amount_demanded, i.bribe_amount_paid, COALESCE(i.bribe_payment_method,''),
		COALESCE(i.latitude,  ST_Y(ST_Centroid(ac.geom)), 0) AS map_latitude,
		COALESCE(i.longitude, ST_X(ST_Centroid(ac.geom)), 0) AS map_longitude,
		(i.latitude IS NULL OR i.longitude IS NULL) AS approximate,
		COALESCE(i.is_public, TRUE) AS is_public, COALESCE(i.visibility_locked, FALSE),
		COALESCE(ac.mla_name, ''), COALESCE(ac.mla_party, ''), COALESCE(ac.mla_photo_url, ''),
		COALESCE(i.attributes::text, '{}'),
		COALESCE(i.hospital_id, 0), COALESCE(h.name, ''),
		COALESCE(i.police_station_id, 0), COALESCE(ps.name, ''), COALESCE(ps.station_type, ''),
		COALESCE(i.water_asset_id, 0), COALESCE(wa.name, ''),
		COALESCE(i.road_asset_id, 0), COALESCE(ra.name, ''),
		COALESCE(i.wing_slug, ''),
		COALESCE(i.police_status, ''), i.police_status_at, i.police_acknowledged_at, i.police_resolved_at,
		COALESCE(i.police_fir_ref, ''), COALESCE(i.police_acted_by::text, ''),
		COALESCE(i.service_status, 'received'), i.acknowledged_at, i.sla_due_at, i.escalated_at, i.service_resolved_at,
		COALESCE(i.ward_id, 0), COALESCE(lbw.name, ''), COALESCE(lbw.name_local, ''), COALESCE(lbw.zone_label, ''),
		COALESCE(lbp.name, ''), COALESCE(lbp.name_local, ''), COALESCE(lbp.kind, '')
	FROM issues i
	LEFT JOIN issue_categories c ON c.id = i.category_id
	LEFT JOIN departments d ON d.slug = i.department_slug
	LEFT JOIN districts dist ON dist.id = i.district_id
	LEFT JOIN taluks t ON t.id = i.taluk_id
	LEFT JOIN villages v ON v.id = i.village_id
	LEFT JOIN assembly_constituencies ac ON ac.id = i.ac_id
	LEFT JOIN hospitals h ON h.id = i.hospital_id
	LEFT JOIN police_stations ps ON ps.id = i.police_station_id
	LEFT JOIN water_assets wa ON wa.id = i.water_asset_id
	LEFT JOIN road_assets ra ON ra.id = i.road_asset_id
	LEFT JOIN local_bodies lbw ON lbw.id = i.ward_id
	LEFT JOIN local_bodies lbp ON lbp.id = lbw.parent_id`

// displayStatusExpr mirrors displayStatus() in SQL, for filtering List by the
// derived badge state. Controlled fragment (no user input), safe to interpolate.
const displayStatusExpr = `CASE
	WHEN i.fix_status = 'verified' THEN 'resolved'
	WHEN i.fix_status = 'pending' THEN 'fix_pending'
	WHEN i.fix_status = 'disputed' THEN 'fix_disputed'
	WHEN i.report_status = 'verified' THEN 'verified'
	WHEN i.report_status = 'disputed' THEN 'disputed'
	ELSE 'unverified' END`

func scanIssue(row interface {
	Scan(dest ...any) error
}) (Issue, error) {
	var i Issue
	var attrJSON string
	err := row.Scan(&i.ID, &i.Title, &i.Description, &i.CategoryID, &i.CategorySlug,
		&i.CategoryName, &i.CategoryIcon, &i.DepartmentSlug, &i.DepartmentName,
		&i.DistrictID, &i.DistrictName, &i.TalukID, &i.TalukName,
		&i.VillageID, &i.VillageName, &i.AcID, &i.AcName,
		&i.LocationText, &i.Latitude, &i.Longitude, &i.PhotoURL,
		&i.ReporterName, &i.Severity,
		&i.ReportStatus, &i.ReportConfirms, &i.ReportDisputes,
		&i.FixStatus, &i.FixConfirms, &i.FixDisputes,
		&i.FixedAt, &i.FixedNote, &i.FixedPhotoURL,
		&i.CreatedAt, &i.UpdatedAt, &i.ReporterUserID,
		&i.BribeAmountDemanded, &i.BribeAmountPaid, &i.BribePaymentMethod,
		&i.MapLatitude, &i.MapLongitude, &i.Approximate, &i.IsPublic, &i.VisibilityLocked, &i.MlaName, &i.MlaParty, &i.MlaPhotoUrl,
		&attrJSON, &i.HospitalID, &i.HospitalName,
		&i.PoliceStationID, &i.PoliceStationName, &i.PoliceStationType,
		&i.WaterAssetID, &i.WaterAssetName,
		&i.RoadAssetID, &i.RoadAssetName,
		&i.WingSlug,
		&i.PoliceStatus, &i.PoliceStatusAt, &i.PoliceAcknowledgedAt, &i.PoliceResolvedAt,
		&i.PoliceFirRef, &i.PoliceActedBy,
		&i.ServiceStatus, &i.AcknowledgedAt, &i.SLADueAt, &i.EscalatedAt, &i.ServiceResolvedAt,
		&i.WardID, &i.WardName, &i.WardNameLocal, &i.WardZone,
		&i.WardBodyName, &i.WardBodyNameLocal, &i.WardBodyKind)
	if err == nil {
		i.DisplayStatus = displayStatus(i.ReportStatus, i.FixStatus)
		// Reports are public: a phone number or email typed into the text
		// is masked on every read. The stored text is unchanged.
		i.Title = MaskContactDetails(i.Title)
		i.Description = MaskContactDetails(i.Description)
		if w, ok := policedata.WingBySlug(i.WingSlug); ok {
			i.WingName = w.Name
			i.WingAbbr = w.Abbr
			i.WingHelpline = w.Helpline
		}
		if attrJSON != "" && attrJSON != "{}" {
			_ = json.Unmarshal([]byte(attrJSON), &i.Attributes)
		}
		i.PhotoURL = signMediaURL(i.PhotoURL)
		i.FixedPhotoURL = signMediaURL(i.FixedPhotoURL)
	}
	return i, err
}

// hideReporter blanks the reporter's display name for everyone except the reporter
// themselves. Reporter identity is private: only the citizen who filed an issue
// may see their own name attached to it (public visitors and other signed-in
// citizens see it anonymised).
func hideReporter(i *Issue, viewerID string) {
	if i.ReporterUserID == "" || i.ReporterUserID != viewerID {
		i.ReporterName = ""
	}
}

// IssueFilter holds optional List filters.
type IssueFilter struct {
	Status          string // matches the derived display status (see displayStatusExpr)
	CategorySlug    string
	DepartmentSlug  string
	Severity        string // low | medium | high | critical (raw issues.severity)
	DistrictID      int
	AcID            int
	VillageID       int
	HospitalID      int    // when set, only issues about this facility
	PoliceStationID int    // when set, only issues linked to this police station
	WaterAssetID    int    // when set, only issues about this waterbody
	RoadAssetID     int    // when set, only issues about this road asset
	ReporterID      string // when set, only this reporter's issues ("My Reports")
	Q               string // free-text keyword match on title/description (ILIKE)
	Sort            string // recent (default) | me_too | severity | oldest | deadline | urgency
	// VerifiedOnly narrows a representative queue to community-verified reports
	// still awaiting a fix; Unanswered narrows to issues without any badged
	// MLA/MP reply yet; WardID narrows to one ULB ward. All are additive
	// command-centre filters.
	VerifiedOnly bool
	Unanswered   bool
	WardID       int
	// SLAState filters an official's queue by Right-to-Service position:
	// breached | due_soon | unacknowledged. Empty applies no SLA filter.
	SLAState string
	Limit    int
	Offset   int
	// Cursor is an opaque keyset-pagination token from a previous page's
	// X-Next-Cursor response header (see EncodeCursor/DecodeCursor). When set,
	// it takes priority over Offset and the query walks (created_at, id) < token
	// instead of paging with OFFSET — this stays index-served no matter how deep
	// the feed goes, unlike OFFSET which degrades at scale. Absent (""), List
	// behaves exactly as before (OFFSET-based), so existing web-client callers
	// are unaffected.
	Cursor string
	// BBox bounds the map query to a viewport (minLng, minLat, maxLng, maxLat).
	// HasBBox gates it so a zero box doesn't filter everything out.
	HasBBox                        bool
	MinLng, MinLat, MaxLng, MaxLat float64
}

// EncodeCursor builds the opaque keyset-pagination token for the last row of a
// page: base64url of "<created_at RFC3339Nano>|<id>". Clients treat this as
// opaque and echo it back verbatim as the next page's ?cursor= value.
func EncodeCursor(createdAt time.Time, id int) string {
	raw := createdAt.UTC().Format(time.RFC3339Nano) + "|" + strconv.Itoa(id)
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// DecodeCursor parses a token produced by EncodeCursor. ok is false for an
// empty, malformed, or otherwise undecodable token, in which case callers
// should ignore the cursor rather than fail the request.
func DecodeCursor(token string) (createdAt time.Time, id int, ok bool) {
	if token == "" {
		return time.Time{}, 0, false
	}
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return time.Time{}, 0, false
	}
	parts := strings.SplitN(string(raw), "|", 2)
	if len(parts) != 2 {
		return time.Time{}, 0, false
	}
	t, err := time.Parse(time.RFC3339Nano, parts[0])
	if err != nil {
		return time.Time{}, 0, false
	}
	n, err := strconv.Atoi(parts[1])
	if err != nil {
		return time.Time{}, 0, false
	}
	return t, n, true
}

// MapCluster is an aggregated group of map points for a zoomed-out viewport.
type MapCluster struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Count     int     `json:"count"`
}

// MapResponse is the bbox map-points payload: either individual points (when the
// viewport holds few) or server-side clusters (when it holds many).
type MapResponse struct {
	Clustered bool         `json:"clustered"`
	Points    []IssuePoint `json:"points"`
	Clusters  []MapCluster `json:"clusters"`
}

// orderClause maps a sort key to a safe, controlled ORDER BY fragment.
func orderClause(sort string) string {
	switch sort {
	case "oldest":
		return "ORDER BY i.created_at ASC"
	case "severity":
		return "ORDER BY CASE i.severity WHEN 'critical' THEN 4 WHEN 'high' THEN 3 WHEN 'medium' THEN 2 ELSE 1 END DESC, i.created_at DESC"
	case "deadline":
		// Right-to-Service triage: open issues first (closed ones sink to the
		// bottom), then soonest deadline first, undated issues last.
		return "ORDER BY (i.service_status IN ('resolved','rejected')) ASC, i.sla_due_at ASC NULLS LAST, i.created_at DESC"
	case "urgency":
		// Command-centre triage: community-verified reports first, then by
		// confirmations weighted by age — the issues most deserving a public
		// reply float to the top.
		return "ORDER BY (i.report_status = 'verified' AND i.fix_status = 'none') DESC, " +
			"(i.report_confirms * (1 + EXTRACT(EPOCH FROM (now() - i.created_at))/86400.0)) DESC, i.created_at DESC"
	default:
		return "ORDER BY i.created_at DESC"
	}
}

// IssueUpdate is a citizen-posted note or fix-evidence update on an issue.
type IssueUpdate struct {
	ID          int       `json:"id"`
	IssueID     int       `json:"issueId"`
	UserID      string    `json:"-"`
	DisplayName string    `json:"displayName"`
	Body        string    `json:"body"`
	PhotoURL    string    `json:"photoUrl,omitempty"`
	UpdateType  string    `json:"updateType"`
	CreatedAt   time.Time `json:"createdAt"`
	// Official replies are posted by a government official scoped to the issue's
	// department. IsOfficial drives the "Government · {dept}" badge; OfficialLabel
	// is the snapshotted assignment label (e.g. "Highways Dept — Madurai").
	IsOfficial    bool   `json:"isOfficial"`
	OfficialLabel string `json:"officialLabel,omitempty"`
	OfficialDept  string `json:"officialDept,omitempty"`
	// official | mla | mp | police | platform — drives the reply badge
	// (Government / MLA / MP / TN Police / NammaTN). A platform reply is posted by
	// a NammaTN admin on behalf of the site and always shows as "NammaTN".
	OfficialKind string `json:"officialKind,omitempty"`
}

// AddUpdateInput is the validated payload for adding an update to an issue.
type AddUpdateInput struct {
	IssueID    int
	UserID     string
	Body       string
	PhotoURL   string
	UpdateType string // "note" | "fix_evidence"
}

// AddUpdate inserts a new update row for an issue, then returns it joined with the
// poster's display name.
func (s *IssueStore) AddUpdate(ctx context.Context, in AddUpdateInput) (*IssueUpdate, error) {
	var userID any
	if in.UserID != "" {
		userID = in.UserID
	}
	updateType := in.UpdateType
	if updateType == "" {
		updateType = "note"
	}

	var id int
	err := s.pool.QueryRow(ctx, `
		INSERT INTO issue_updates (issue_id, user_id, body, photo_url, update_type)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`,
		in.IssueID, userID, in.Body, in.PhotoURL, updateType).Scan(&id)
	if err != nil {
		return nil, err
	}
	if in.PhotoURL != "" {
		s.syncMediaIfHidden(ctx, in.IssueID)
	}

	u, err := s.getUpdate(ctx, id)
	if err != nil {
		return nil, err
	}
	s.answerNeedsDetails(ctx, in)
	// Posting an update is a civic contribution — re-evaluate badges.
	s.awardBadges(ctx, in.UserID)
	// Notify the reporter + followers that a new citizen update was posted.
	s.notifyIssue(ctx, in.IssueID, in.UserID, "issue_update",
		"New update on an issue you follow",
		u.DisplayName+" posted an update.")
	return u, nil
}

// getUpdate loads a single update row (with official-reply fields) by id.
func (s *IssueStore) getUpdate(ctx context.Context, id int) (*IssueUpdate, error) {
	var u IssueUpdate
	err := s.pool.QueryRow(ctx, `
		SELECT iu.id, iu.issue_id, COALESCE(iu.user_id::text,''),
			CASE WHEN iu.official_kind = 'platform' THEN 'NammaTN' ELSE COALESCE(NULLIF(TRIM(u.display_name),''),'Citizen') END,
			iu.body, COALESCE(iu.photo_url,''), iu.update_type, iu.created_at,
			iu.is_official, COALESCE(iu.official_label,''), COALESCE(iu.official_dept,''), COALESCE(iu.official_kind,'official')
		FROM issue_updates iu
		LEFT JOIN users u ON u.id = iu.user_id
		WHERE iu.id = $1`, id).Scan(
		&u.ID, &u.IssueID, &u.UserID, &u.DisplayName,
		&u.Body, &u.PhotoURL, &u.UpdateType, &u.CreatedAt,
		&u.IsOfficial, &u.OfficialLabel, &u.OfficialDept, &u.OfficialKind)
	if err != nil {
		return nil, err
	}
	u.PhotoURL = signMediaURL(u.PhotoURL)
	return &u, nil
}

// ListUpdates returns all updates for an issue, newest first, with the poster's
// display name resolved from users.
func (s *IssueStore) ListUpdates(ctx context.Context, issueID int) ([]IssueUpdate, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT iu.id, iu.issue_id, COALESCE(iu.user_id::text,''),
			CASE WHEN iu.official_kind = 'platform' THEN 'NammaTN' ELSE COALESCE(NULLIF(TRIM(u.display_name),''),'Citizen') END,
			iu.body, COALESCE(iu.photo_url,''), iu.update_type, iu.created_at,
			iu.is_official, COALESCE(iu.official_label,''), COALESCE(iu.official_dept,''), COALESCE(iu.official_kind,'official')
		FROM issue_updates iu
		LEFT JOIN users u ON u.id = iu.user_id
		WHERE iu.issue_id = $1
		ORDER BY iu.created_at DESC`, issueID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []IssueUpdate
	for rows.Next() {
		var u IssueUpdate
		if err := rows.Scan(&u.ID, &u.IssueID, &u.UserID, &u.DisplayName,
			&u.Body, &u.PhotoURL, &u.UpdateType, &u.CreatedAt,
			&u.IsOfficial, &u.OfficialLabel, &u.OfficialDept, &u.OfficialKind); err != nil {
			return nil, err
		}
		u.PhotoURL = signMediaURL(u.PhotoURL)
		items = append(items, u)
	}
	return items, rows.Err()
}

// appendVisibilityCond appends the reporter-visibility predicate: hidden
// (is_public = FALSE) issues are visible only to their reporter. Every public
// listing query must apply it so hidden reports never leak.
func appendVisibilityCond(conds []string, args []any, viewerID string) ([]string, []any) {
	if viewerID != "" {
		args = append(args, viewerID)
		conds = append(conds, fmt.Sprintf("(i.is_public OR i.reporter_user_id = $%d)", len(args)))
	} else {
		conds = append(conds, "i.is_public")
	}
	return conds, args
}

// CanView reports whether an issue is visible to viewerID: public, or the
// viewer is its reporter. The admin override stays in the handler. Returns
// pgx.ErrNoRows when the issue does not exist.
func (s *IssueStore) CanView(ctx context.Context, id int, viewerID string) (bool, error) {
	var isPublic bool
	var reporter *string
	err := s.pool.QueryRow(ctx,
		`SELECT COALESCE(is_public, TRUE), reporter_user_id::text FROM issues WHERE id = $1`, id).
		Scan(&isPublic, &reporter)
	if err != nil {
		return false, err
	}
	if isPublic {
		return true, nil
	}
	return viewerID != "" && reporter != nil && *reporter == viewerID, nil
}

// List returns issues newest-first, optionally filtered by status, category and
// district. viewerID is the signed-in user ("" for anonymous); reporter names are
// anonymised for every issue the viewer did not report.
//
// Pagination: when f.Cursor is empty, this is the traditional OFFSET/LIMIT page
// (unchanged — the web client relies on this). When f.Cursor is set (and the sort
// is the default newest-first order the cursor is keyed on), List instead walks
// keyset-style via "(created_at, id) < (:t, :id)" and ignores f.Offset — this
// stays index-served no matter how deep the feed goes. nextCursor is the token
// for the row after the last one returned ("" when this is the last page);
// hasMore mirrors that as a boolean.
func (s *IssueStore) List(ctx context.Context, f IssueFilter, viewerID string) (items []Issue, nextCursor string, hasMore bool, err error) {
	var conds []string
	var args []any
	add := func(tmpl string, val any) {
		args = append(args, val)
		conds = append(conds, fmt.Sprintf(tmpl, len(args)))
	}
	if f.Status != "" {
		add("("+displayStatusExpr+") = $%d", f.Status)
	}
	if f.CategorySlug != "" {
		add("c.slug = $%d", f.CategorySlug)
	}
	if f.DepartmentSlug != "" {
		add("i.department_slug = $%d", f.DepartmentSlug)
	}
	if f.Severity != "" {
		add("i.severity = $%d", f.Severity)
	}
	if f.DistrictID > 0 {
		add("i.district_id = $%d", f.DistrictID)
	}
	if f.VillageID > 0 {
		add("i.village_id = $%d", f.VillageID)
	}
	if f.AcID > 0 {
		add("i.ac_id = $%d", f.AcID)
	}
	if f.WaterAssetID > 0 {
		add("i.water_asset_id = $%d", f.WaterAssetID)
	}
	if f.RoadAssetID > 0 {
		add("i.road_asset_id = $%d", f.RoadAssetID)
	}
	if f.HospitalID > 0 {
		add("i.hospital_id = $%d", f.HospitalID)
	}
	if f.PoliceStationID > 0 {
		add("i.police_station_id = $%d", f.PoliceStationID)
	}
	if f.ReporterID != "" {
		add("i.reporter_user_id = $%d", f.ReporterID)
	}
	if kw := strings.TrimSpace(f.Q); kw != "" {
		args = append(args, "%"+kw+"%")
		conds = append(conds, fmt.Sprintf("(i.title ILIKE $%d OR i.description ILIKE $%d)", len(args), len(args)))
	}
	conds, args = appendVisibilityCond(conds, args, viewerID)

	// Keyset pagination only makes sense paired with the ORDER BY it was keyed
	// on (created_at DESC, id DESC — the default sort). A cursor supplied with
	// any other sort is ignored and the query falls back to OFFSET, same as no
	// cursor at all.
	useKeyset := false
	isDefaultSort := f.Sort == "" || f.Sort == "recent"
	if f.Cursor != "" && isDefaultSort {
		if t, id, ok := DecodeCursor(f.Cursor); ok {
			args = append(args, t)
			tPos := len(args)
			args = append(args, id)
			idPos := len(args)
			conds = append(conds, fmt.Sprintf("(i.created_at, i.id) < ($%d, $%d)", tPos, idPos))
			useKeyset = true
		}
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}
	limit := f.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	// Fetch one extra row so we can tell whether there is a next page without a
	// second COUNT query.
	args = append(args, limit+1)
	limitPos := len(args)

	var query string
	if useKeyset {
		query = fmt.Sprintf("%s %s ORDER BY i.created_at DESC, i.id DESC LIMIT $%d", issueSelect, where, limitPos)
	} else {
		args = append(args, f.Offset)
		offsetPos := len(args)
		query = fmt.Sprintf("%s %s %s LIMIT $%d OFFSET $%d", issueSelect, where, orderClause(f.Sort), limitPos, offsetPos)
	}
	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, "", false, err
	}
	defer rows.Close()
	for rows.Next() {
		i, err := scanIssue(rows)
		if err != nil {
			return nil, "", false, err
		}
		hideReporter(&i, viewerID)
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, "", false, err
	}
	// We asked for one extra row above to detect a next page without a second
	// query; trim it off and derive the cursor/has-more flags from the real page.
	if len(items) > limit {
		items = items[:limit]
		hasMore = true
	}
	// Only hand back a cursor on the keyset path. On the OFFSET path (a non-default
	// sort like severity/oldest) a returned cursor would be decoded on the next call
	// and reset paging to page 1 — an infinite loop of duplicate rows. Non-keyset
	// callers page via offset instead.
	if useKeyset && hasMore && len(items) > 0 {
		last := items[len(items)-1]
		nextCursor = EncodeCursor(last.CreatedAt, last.ID)
	}
	return items, nextCursor, hasMore, nil
}

// Get returns one issue with its resolved routing target.
func (s *IssueStore) Get(ctx context.Context, id int, viewerID string) (*IssueDetail, error) {
	row := s.pool.QueryRow(ctx, issueSelect+" WHERE i.id = $1", id)
	issue, err := scanIssue(row)
	if err != nil {
		return nil, err
	}
	// Decrypt the at-rest bribe payment method (legacy plaintext passes through).
	if dec, derr := s.cipher.Decrypt(issue.BribePaymentMethod); derr == nil {
		issue.BribePaymentMethod = dec
	}

	detail := &IssueDetail{Issue: issue, Indexable: issue.IsPublic}
	// A failed lookup must not mark a real report noindex.
	var hasPhoto, hasReply bool
	if err := s.pool.QueryRow(ctx, `SELECT `+issueHasPhotoSQL+`, `+issueHasReplySQL+` FROM issues i WHERE i.id = $1`, id).
		Scan(&hasPhoto, &hasReply); err == nil {
		detail.Indexable = issue.IsPublic && IssueIndexable(issue.Description, hasPhoto, hasReply)
	}
	if err := s.pool.QueryRow(ctx, `
		SELECT COALESCE((SELECT o.id FROM issues o WHERE o.id = i.duplicate_of_id AND o.is_public), 0), i.needs_details,
			i.hidden_reason = '`+issueHiddenDuplicate+`', i.withheld_photo_url <> ''
		FROM issues i WHERE i.id = $1`, id).
		Scan(&detail.DuplicateOfID, &detail.NeedsDetails, &detail.HiddenAsDuplicate, &detail.PhotoHidden); err != nil {
		return nil, err
	}
	detail.IsReporter = issue.ReporterUserID != "" && issue.ReporterUserID == viewerID
	if !detail.IsReporter {
		// Reporter identity is private — only the reporter sees their own name.
		detail.ReporterName = ""
	}
	if viewerID != "" {
		detail.MyReportVote, detail.MyFixVote = s.userVotes(ctx, id, viewerID)
		_ = s.pool.QueryRow(ctx,
			`SELECT EXISTS(SELECT 1 FROM issue_follows WHERE issue_id = $1 AND user_id = $2)`,
			id, viewerID).Scan(&detail.IsFollowing)
	}
	_ = s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM issue_follows WHERE issue_id = $1`, id).Scan(&detail.FollowerCount)
	// MP for the district (best-effort: a district may map to more than one PC).
	if issue.DistrictID > 0 {
		_ = s.pool.QueryRow(ctx, `
			SELECT COALESCE(pc.mp_name,''), COALESCE(pc.mp_party,'')
			FROM pc_districts pd JOIN parliamentary_constituencies pc ON pc.id = pd.pc_id
			WHERE pd.district_id = $1 AND COALESCE(pc.mp_name,'') <> '' LIMIT 1`, issue.DistrictID).Scan(&detail.MpName, &detail.MpParty)
	}
	if issue.DepartmentSlug != "" {
		routed := &RoutedTo{DepartmentSlug: issue.DepartmentSlug, DepartmentName: issue.DepartmentName}
		// Prefer the department's office in the issue's district; else the Collectorate.
		if issue.DistrictID > 0 {
			var name, addr, contactURL string
			err := s.pool.QueryRow(ctx, `
				SELECT name, COALESCE(address,''), CASE WHEN source LIKE 'http%' THEN source WHEN website LIKE 'http%' THEN website ELSE '' END
				FROM offices
				WHERE district_id = $1 AND department_slug = $2 AND level = 'department'
				LIMIT 1`, issue.DistrictID, issue.DepartmentSlug).Scan(&name, &addr, &contactURL)
			if err != nil {
				_ = s.pool.QueryRow(ctx, `
					SELECT name, COALESCE(address,''), CASE WHEN source LIKE 'http%' THEN source WHEN website LIKE 'http%' THEN website ELSE '' END
					FROM offices
					WHERE district_id = $1 AND level = 'collectorate'
					LIMIT 1`, issue.DistrictID).Scan(&name, &addr, &contactURL)
			}
			if !strings.HasPrefix(contactURL, "https://") && !strings.HasPrefix(contactURL, "http://") {
				contactURL = ""
			}
			routed.OfficeName, routed.OfficeAddress, routed.OfficeContactURL = name, addr, contactURL
		}
		// The executing local authority, when the issue resolved to one.
		var lbName, lbKind string
		if err := s.pool.QueryRow(ctx, `
			SELECT lb.name, lb.kind
			FROM issues i JOIN local_bodies lb ON lb.id = i.local_body_id
			WHERE i.id = $1`, id).Scan(&lbName, &lbKind); err == nil {
			routed.LocalBodyName, routed.LocalBodyKind = lbName, lbKind
		}
		// The service-delivery board, resolved from the curated catalog.
		var daSlug string
		if err := s.pool.QueryRow(ctx,
			`SELECT COALESCE(delivery_agency_slug, '') FROM issues WHERE id = $1`, id).Scan(&daSlug); err == nil && daSlug != "" {
			if a, ok := deliverydata.AgencyBySlug(daSlug); ok {
				routed.DeliveryAgencyName = a.Name
				routed.DeliveryAgencyAbbr = a.Abbr
				routed.DeliveryAgencyHelpline = a.Helpline
			}
		}
		// The most specific responsible official on record: a ward-scoped
		// assignment beats one on the executing local body, which beats the
		// department's district-scoped officials (leads before staff). Statewide
		// assignments are deliberately excluded — "responsible person" must mean
		// someone actually accountable for this place, not any state-level staff.
		var ulbID int
		_ = s.pool.QueryRow(ctx, `
			SELECT COALESCE(i.local_body_id, w.parent_id, 0)
			FROM issues i LEFT JOIN local_bodies w ON w.id = i.ward_id
			WHERE i.id = $1`, id).Scan(&ulbID)
		var respName, respLabel, respScope string
		if err := s.pool.QueryRow(ctx, `
			SELECT COALESCE(NULLIF(TRIM(u.display_name), ''), ''), COALESCE(oa.display_label, ''),
				CASE WHEN $1::int > 0 AND oa.local_body_id = $1 THEN 'ward'
				     WHEN $2::int > 0 AND oa.local_body_id = $2 THEN 'local_body'
				     ELSE 'district' END
			FROM official_assignments oa
			JOIN users u ON u.id = oa.user_id
			WHERE oa.active AND (
				   ($1::int > 0 AND oa.local_body_id = $1)
				OR ($2::int > 0 AND oa.local_body_id = $2)
				OR ($3::int > 0 AND oa.local_body_id IS NULL
				    AND oa.department_slug = $4 AND oa.district_id = $3))
			ORDER BY CASE WHEN $1::int > 0 AND oa.local_body_id = $1 THEN 0
			              WHEN $2::int > 0 AND oa.local_body_id = $2 THEN 1
			              ELSE 2 END,
			         (oa.role_level = 'lead') DESC, oa.created_at
			LIMIT 1`,
			issue.WardID, ulbID, issue.DistrictID, issue.DepartmentSlug).
			Scan(&respName, &respLabel, &respScope); err == nil {
			routed.ResponsibleName = respName
			routed.ResponsibleLabel = respLabel
			routed.ResponsibleScope = respScope
		}
		detail.RoutedTo = routed
	}
	return detail, nil
}

// Summary returns state-wide counts for the grievance dashboard.
// Summary returns issue counts by status + category. When districtID > 0 the
// summary is scoped to that district; 0 means state-wide.
// NearCounts returns the number of public issues overall (total) and how many are
// in the given district (near). A districtID of 0 (user has no saved district)
// yields near = 0. Powers the feed hero "near you" pulse on the native clients.
func (s *IssueStore) NearCounts(ctx context.Context, districtID int) (total, near int, err error) {
	err = s.pool.QueryRow(ctx, `
		SELECT COUNT(*), COUNT(*) FILTER (WHERE district_id = $1)
		FROM issues WHERE is_public`, districtID).Scan(&total, &near)
	return total, near, err
}

func (s *IssueStore) Summary(ctx context.Context, districtID, acID int) (*IssueSummary, error) {
	var out IssueSummary
	if err := s.pool.QueryRow(ctx, `
		SELECT
			COUNT(*),
			COUNT(*) FILTER (WHERE report_status = 'pending' AND fix_status = 'none'),
			COUNT(*) FILTER (WHERE report_status = 'verified' AND fix_status = 'none'),
			COUNT(*) FILTER (WHERE fix_status = 'pending'),
			COUNT(*) FILTER (WHERE fix_status = 'verified'),
			COUNT(*) FILTER (WHERE report_status = 'disputed' OR fix_status = 'disputed')
		FROM issues WHERE is_public AND ($1 = 0 OR district_id = $1) AND ($2 = 0 OR ac_id = $2)`, districtID, acID).Scan(
		&out.Total, &out.Unverified, &out.Verified, &out.FixPending, &out.Resolved, &out.Disputed); err != nil {
		return nil, err
	}

	rows, err := s.pool.Query(ctx, `
		SELECT COALESCE(c.slug,''), COALESCE(c.name,'Uncategorised'), COALESCE(c.name_local,''), COALESCE(c.icon,''), COUNT(*)
		FROM issues i
		LEFT JOIN issue_categories c ON c.id = i.category_id
		WHERE i.is_public AND ($1 = 0 OR i.district_id = $1) AND ($2 = 0 OR i.ac_id = $2)
		GROUP BY c.slug, c.name, c.name_local, c.icon
		ORDER BY COUNT(*) DESC`, districtID, acID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out.ByCategory = []CategoryCount{}
	for rows.Next() {
		var cc CategoryCount
		if err := rows.Scan(&cc.Slug, &cc.Name, &cc.NameLocal, &cc.Icon, &cc.Count); err != nil {
			return nil, err
		}
		out.ByCategory = append(out.ByCategory, cc)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Corruption-specific aggregate stats.
	_ = s.pool.QueryRow(ctx, `
		SELECT
			COUNT(*),
			COALESCE(SUM(i.bribe_amount_demanded), 0),
			COALESCE(SUM(i.bribe_amount_paid), 0)
		FROM issues i
		LEFT JOIN issue_categories c ON c.id = i.category_id
		WHERE i.is_public AND c.slug = 'corruption-bribery' AND ($1 = 0 OR i.district_id = $1) AND ($2 = 0 OR i.ac_id = $2)`, districtID, acID).
		Scan(&out.Corruption.Total, &out.Corruption.TotalDemanded, &out.Corruption.TotalPaid)

	// Top district by corruption report count.
	_ = s.pool.QueryRow(ctx, `
		SELECT COALESCE(dist.name, '')
		FROM issues i
		LEFT JOIN issue_categories c ON c.id = i.category_id
		LEFT JOIN districts dist ON dist.id = i.district_id
		WHERE i.is_public AND c.slug = 'corruption-bribery' AND dist.name IS NOT NULL
		GROUP BY dist.name
		ORDER BY COUNT(*) DESC
		LIMIT 1`).Scan(&out.Corruption.TopDistrict)

	return &out, nil
}

// MaxMapPoints hard-caps how many raw markers a single map/points query can
// return. Without this a broad (or absent) filter could pull every public
// issue in one response — an unbounded-amplification DoS surface. Callers
// that need a bbox to stay under this cap should require one (see the
// /issues/points and /issues/map-points handlers).
const MaxMapPoints = 2000

// Points returns issues for plotting on the map. Geotagged issues use their GPS
// coordinates; issues with no geotag but an assembly constituency fall back to the
// constituency centroid and are flagged Approximate so the map can render them
// distinctly. Issues with neither a geotag nor a locatable AC are omitted.
// The result is capped at MaxMapPoints rows regardless of filter.
func (s *IssueStore) Points(ctx context.Context, f IssueFilter) ([]IssuePoint, error) {
	// Only public, locatable issues are mapped. Filters mirror List so the map can
	// show ALL matching issues (unpaginated) even when the list is paged.
	conds, args := mapFilterConds(f)
	rows, err := s.pool.Query(ctx, `
		SELECT i.id, i.title, COALESCE(c.slug,''), COALESCE(c.name,''), COALESCE(c.icon,''),
			i.report_status, i.fix_status, i.severity, COALESCE(dist.name,''),
			COALESCE(i.photo_url,''),
			COALESCE(i.latitude,  ST_Y(ST_Centroid(ac.geom))) AS latitude,
			COALESCE(i.longitude, ST_X(ST_Centroid(ac.geom))) AS longitude,
			COALESCE(i.ac_id, 0), COALESCE(ac.name, ''),
			(i.latitude IS NULL OR i.longitude IS NULL) AS approximate
		FROM issues i
		LEFT JOIN issue_categories c ON c.id = i.category_id
		LEFT JOIN districts dist ON dist.id = i.district_id
		LEFT JOIN assembly_constituencies ac ON ac.id = i.ac_id
		WHERE `+strings.Join(conds, " AND ")+`
		ORDER BY i.created_at DESC
		LIMIT `+strconv.Itoa(MaxMapPoints), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []IssuePoint
	for rows.Next() {
		var p IssuePoint
		var reportStatus, fixStatus string
		if err := rows.Scan(&p.ID, &p.Title, &p.CategorySlug, &p.CategoryName, &p.CategoryIcon, &reportStatus, &fixStatus, &p.Severity, &p.DistrictName, &p.PhotoURL, &p.Latitude, &p.Longitude, &p.AcID, &p.AcName, &p.Approximate); err != nil {
			return nil, err
		}
		p.Status = displayStatus(reportStatus, fixStatus)
		p.Title = MaskContactDetails(p.Title)
		p.PhotoURL = signMediaURL(p.PhotoURL)
		items = append(items, p)
	}
	return items, rows.Err()
}

// OfficialPoints returns map markers for the issues in an official's department/
// jurisdiction scope — the same JSON shape as the public Points, but scoped to the
// official's assignments instead of gated on is_public. IssuePoint carries no
// reporter/description fields, so confidential issues (corruption, crime,
// women-safety) are safely included, matching the OfficialQueue contract.
// Delegates to portalPoints with the official scope fragment (placeholders
// starting at $1 = userID) so this runs the byte-identical query it always has.
func (s *IssueStore) OfficialPoints(ctx context.Context, userID string, f IssueFilter) ([]IssuePoint, error) {
	return s.portalPoints(ctx, "i.id IN ("+officialScopeSubquery+")", []any{userID}, f)
}

// PortalPoints is the generic, portalscope-gated equivalent of OfficialPoints —
// same query body, scoped via an arbitrary Scope fragment instead of always
// officialScopeSubquery.
func (s *IssueStore) PortalPoints(ctx context.Context, scopeSQL string, scopeArgs []any, f IssueFilter) ([]IssuePoint, error) {
	return s.portalPoints(ctx, scopeSQL, scopeArgs, f)
}

// portalPoints is the shared query body for OfficialPoints/PortalPoints. scopeSQL
// is a self-contained boolean SQL fragment whose placeholders are exactly
// scopeArgs, numbered from $1; facet-filter placeholders continue on from there.
func (s *IssueStore) portalPoints(ctx context.Context, scopeSQL string, scopeArgs []any, f IssueFilter) ([]IssuePoint, error) {
	conds, args := scopedMapFilterConds(scopeSQL, scopeArgs, f)
	rows, err := s.pool.Query(ctx, `
		SELECT i.id, i.title, COALESCE(c.slug,''), COALESCE(c.name,''), COALESCE(c.icon,''),
			i.report_status, i.fix_status, i.severity, COALESCE(dist.name,''),
			COALESCE(i.photo_url,''),
			COALESCE(i.latitude,  ST_Y(ST_Centroid(ac.geom))) AS latitude,
			COALESCE(i.longitude, ST_X(ST_Centroid(ac.geom))) AS longitude,
			COALESCE(i.ac_id, 0), COALESCE(ac.name, ''),
			(i.latitude IS NULL OR i.longitude IS NULL) AS approximate
		FROM issues i
		LEFT JOIN issue_categories c ON c.id = i.category_id
		LEFT JOIN districts dist ON dist.id = i.district_id
		LEFT JOIN assembly_constituencies ac ON ac.id = i.ac_id
		WHERE `+strings.Join(conds, " AND ")+`
		ORDER BY i.created_at DESC`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []IssuePoint
	for rows.Next() {
		var p IssuePoint
		var reportStatus, fixStatus string
		if err := rows.Scan(&p.ID, &p.Title, &p.CategorySlug, &p.CategoryName, &p.CategoryIcon, &reportStatus, &fixStatus, &p.Severity, &p.DistrictName, &p.PhotoURL, &p.Latitude, &p.Longitude, &p.AcID, &p.AcName, &p.Approximate); err != nil {
			return nil, err
		}
		p.Status = displayStatus(reportStatus, fixStatus)
		p.Title = MaskContactDetails(p.Title)
		p.PhotoURL = signMediaURL(p.PhotoURL)
		items = append(items, p)
	}
	return items, rows.Err()
}

// scopedMapFilterConds builds the WHERE conditions + args for portalPoints: the
// scope fragment (bound to scopeArgs, numbered from $1) plus the standard facet
// filters, with placeholder numbering continuing on from len(scopeArgs). Mirrors
// mapFilterConds but swaps the public is_public gate for the caller's scope.
func scopedMapFilterConds(scopeSQL string, scopeArgs []any, f IssueFilter) ([]string, []any) {
	conds := []string{
		scopeSQL,
		"((i.latitude IS NOT NULL AND i.longitude IS NOT NULL) OR ac.geom IS NOT NULL)",
	}
	args := append([]any{}, scopeArgs...)
	add := func(tmpl string, val any) {
		args = append(args, val)
		conds = append(conds, fmt.Sprintf(tmpl, len(args)))
	}
	if f.Status != "" {
		add("("+displayStatusExpr+") = $%d", f.Status)
	}
	if f.CategorySlug != "" {
		add("c.slug = $%d", f.CategorySlug)
	}
	if f.DistrictID > 0 {
		add("i.district_id = $%d", f.DistrictID)
	}
	return conds, args
}

// mapFilterConds builds the shared WHERE conditions + args for the map queries
// (Points, ClusterPoints, CountPoints): public + locatable, plus the standard
// facet filters and an optional viewport bounding box.
func mapFilterConds(f IssueFilter) ([]string, []any) {
	conds := []string{
		"i.is_public",
		"((i.latitude IS NOT NULL AND i.longitude IS NOT NULL) OR ac.geom IS NOT NULL)",
	}
	var args []any
	add := func(tmpl string, val any) {
		args = append(args, val)
		conds = append(conds, fmt.Sprintf(tmpl, len(args)))
	}
	if f.Status != "" {
		add("("+displayStatusExpr+") = $%d", f.Status)
	}
	if f.CategorySlug != "" {
		add("c.slug = $%d", f.CategorySlug)
	}
	if f.DepartmentSlug != "" {
		add("i.department_slug = $%d", f.DepartmentSlug)
	}
	if kw := strings.TrimSpace(f.Q); kw != "" {
		args = append(args, "%"+kw+"%")
		conds = append(conds, fmt.Sprintf("(i.title ILIKE $%d OR i.description ILIKE $%d)", len(args), len(args)))
	}
	if f.Severity != "" {
		add("i.severity = $%d", f.Severity)
	}
	if f.DistrictID > 0 {
		add("i.district_id = $%d", f.DistrictID)
	}
	if f.AcID > 0 {
		add("i.ac_id = $%d", f.AcID)
	}
	if f.VillageID > 0 {
		add("i.village_id = $%d", f.VillageID)
	}
	if f.HasBBox {
		args = append(args, f.MinLng, f.MaxLng, f.MinLat, f.MaxLat)
		n := len(args)
		// Bound on the effective coordinate (geotag, else AC centroid).
		conds = append(conds, fmt.Sprintf(
			"COALESCE(i.longitude, ST_X(ST_Centroid(ac.geom))) BETWEEN $%d AND $%d AND COALESCE(i.latitude, ST_Y(ST_Centroid(ac.geom))) BETWEEN $%d AND $%d",
			n-3, n-2, n-1, n))
	}
	return conds, args
}

const mapJoins = `
	FROM issues i
	LEFT JOIN issue_categories c ON c.id = i.category_id
	LEFT JOIN districts dist ON dist.id = i.district_id
	LEFT JOIN assembly_constituencies ac ON ac.id = i.ac_id
	WHERE `

// CountPoints returns how many mappable issues match the filter (used to decide
// whether a viewport should return raw points or server-side clusters).
func (s *IssueStore) CountPoints(ctx context.Context, f IssueFilter) (int, error) {
	conds, args := mapFilterConds(f)
	var n int
	err := s.pool.QueryRow(ctx, `SELECT COUNT(*) `+mapJoins+strings.Join(conds, " AND "), args...).Scan(&n)
	return n, err
}

// ClusterPoints groups mappable issues onto a grid of the given degree size and
// returns one cluster per occupied cell (centroid + count) — server-side
// clustering for zoomed-out viewports so the payload stays small.
func (s *IssueStore) ClusterPoints(ctx context.Context, f IssueFilter, gridDeg float64) ([]MapCluster, error) {
	if gridDeg <= 0 {
		gridDeg = 0.1
	}
	conds, args := mapFilterConds(f)
	args = append(args, gridDeg)
	gridParam := len(args)
	q := fmt.Sprintf(`
		SELECT AVG(lat) AS lat, AVG(lng) AS lng, COUNT(*) AS n FROM (
			SELECT
				COALESCE(i.latitude,  ST_Y(ST_Centroid(ac.geom))) AS lat,
				COALESCE(i.longitude, ST_X(ST_Centroid(ac.geom))) AS lng,
				ROUND((COALESCE(i.latitude,  ST_Y(ST_Centroid(ac.geom))) / $%d))::int AS gy,
				ROUND((COALESCE(i.longitude, ST_X(ST_Centroid(ac.geom))) / $%d))::int AS gx
			%s%s
		) g
		GROUP BY gy, gx`, gridParam, gridParam, mapJoins, strings.Join(conds, " AND "))
	rows, err := s.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MapCluster
	for rows.Next() {
		var c MapCluster
		if err := rows.Scan(&c.Latitude, &c.Longitude, &c.Count); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// userVotes returns the viewer's current vote on each gate ("", "confirm" or "dispute").
func (s *IssueStore) userVotes(ctx context.Context, issueID int, userID string) (reportVote, fixVote string) {
	rows, err := s.pool.Query(ctx, `SELECT gate, value FROM issue_votes WHERE issue_id = $1 AND user_id = $2`, issueID, userID)
	if err != nil {
		return "", ""
	}
	defer rows.Close()
	for rows.Next() {
		var gate, value string
		if err := rows.Scan(&gate, &value); err != nil {
			break
		}
		if gate == "fix" {
			fixVote = value
		} else {
			reportVote = value
		}
	}
	return reportVote, fixVote
}

// recomputeGate recalculates a gate's tallies + status from issue_votes, inside tx.
func recomputeGate(ctx context.Context, tx pgx.Tx, issueID int, gate string) error {
	var confirms, disputes int
	if err := tx.QueryRow(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE value = 'confirm'),
			COUNT(*) FILTER (WHERE value = 'dispute')
		FROM issue_votes WHERE issue_id = $1 AND gate = $2`, issueID, gate).Scan(&confirms, &disputes); err != nil {
		return err
	}
	// gate is validated to "report"|"fix" upstream, so the column prefix is safe.
	col := "report"
	if gate == "fix" {
		col = "fix"
	}
	_, err := tx.Exec(ctx, fmt.Sprintf(
		`UPDATE issues SET %s_confirms = $2, %s_disputes = $3, %s_status = $4, updated_at = now() WHERE id = $1`,
		col, col, col), issueID, confirms, disputes, gateStatus(confirms, disputes))
	return err
}

// Vote records (or changes) the viewer's confirm/dispute on a gate, then recomputes
// the gate. The reporter may not vote on their own issue; the fix gate is only open
// once the reporter has marked the issue fixed.
func (s *IssueStore) Vote(ctx context.Context, issueID int, userID, gate, value string) (*IssueDetail, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var reporter *string
	var fixStatus, reportStatus, categorySlug string
	var categoryConfidential bool
	err = tx.QueryRow(ctx, `
		SELECT i.reporter_user_id::text, i.report_status, i.fix_status, COALESCE(c.slug,''), COALESCE(c.confidential, false)
		FROM issues i LEFT JOIN issue_categories c ON c.id = i.category_id
		WHERE i.id = $1 FOR UPDATE OF i`, issueID).Scan(&reporter, &reportStatus, &fixStatus, &categorySlug, &categoryConfidential)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrIssueNotFound
		}
		return nil, err
	}
	if categoryConfidential || votingDisabledCategories[categorySlug] {
		return nil, ErrVotingDisabled
	}
	if reporter != nil && *reporter == userID {
		return nil, ErrReporterCannotVote
	}
	if gate == "fix" && fixStatus == "none" {
		return nil, ErrFixNotStarted
	}
	oldReport, oldFix := reportStatus, fixStatus

	if _, err := tx.Exec(ctx, `
		INSERT INTO issue_votes (issue_id, user_id, gate, value)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (issue_id, user_id, gate)
		DO UPDATE SET value = EXCLUDED.value, via_issue_id = NULL, updated_at = now()`,
		issueID, userID, gate, value); err != nil {
		return nil, err
	}
	if err := recomputeGate(ctx, tx, issueID, gate); err != nil {
		return nil, err
	}
	// A voter has skin in the game: auto-follow so they hear the outcome of
	// their own verification (threshold crossings notify followers). Without
	// this, a neighbour who confirms "yes, this is real" never learns that
	// their confirmation verified the issue.
	if _, err := tx.Exec(ctx, `
		INSERT INTO issue_follows (issue_id, user_id) VALUES ($1, $2)
		ON CONFLICT (issue_id, user_id) DO UPDATE SET via_issue_id = NULL`, issueID, userID); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	s.awardBadges(ctx, userID)
	detail, err := s.Get(ctx, issueID, userID)
	if err != nil {
		return nil, err
	}
	s.emitVoteNotifications(ctx, issueID, userID, gate, value, oldReport, oldFix, detail)
	return detail, nil
}

// emitVoteNotifications turns a vote into reporter/follower alerts: every vote
// pings the reporter (saying WHICH way it went and the running tally — the
// burst-collapsed row is refreshed so the count stays current), and a gate
// crossing a verification/dispute threshold pings the reporter + followers.
func (s *IssueStore) emitVoteNotifications(ctx context.Context, issueID int, actorID, gate, value, oldReport, oldFix string, detail *IssueDetail) {
	if s.notifier == nil {
		return
	}
	verb := "confirmed"
	if value == "dispute" {
		verb = "disputed"
	}
	newReport, newFix := detail.ReportStatus, detail.FixStatus
	if gate == "report" {
		body := fmt.Sprintf("A citizen %s your report — %d of %d confirmations.", verb, detail.ReportConfirms, verifyThreshold)
		if value == "dispute" {
			body = fmt.Sprintf("A citizen disputed your report — %d confirmations, %d disputes.", detail.ReportConfirms, detail.ReportDisputes)
		}
		s.notifyReporter(ctx, issueID, actorID, "report_voted",
			"Someone responded to your report", body)
		if oldReport != "verified" && newReport == "verified" {
			s.notifyIssue(ctx, issueID, actorID, "report_verified",
				"A report was verified", "The community verified this issue.")
		} else if oldReport != "disputed" && newReport == "disputed" {
			s.notifyReporter(ctx, issueID, actorID, "report_disputed",
				"Your report was disputed", "The community disputed your report.")
		}
	} else { // fix
		body := fmt.Sprintf("A citizen %s your fix — %d of %d confirmations.", verb, detail.FixConfirms, verifyThreshold)
		if value == "dispute" {
			body = fmt.Sprintf("A citizen disputed your fix — %d confirmations, %d disputes.", detail.FixConfirms, detail.FixDisputes)
		}
		s.notifyReporter(ctx, issueID, actorID, "fix_voted",
			"Someone responded to your fix", body)
		if oldFix != "verified" && newFix == "verified" {
			s.notifyIssue(ctx, issueID, actorID, "issue_resolved",
				"An issue was resolved", "The community verified the fix — this issue is resolved.")
		} else if oldFix != "disputed" && newFix == "disputed" {
			s.notifyReporter(ctx, issueID, actorID, "fix_disputed",
				"Your fix was disputed", "The community disputed your fix.")
		}
	}
}

// RetractVote removes the viewer's vote on a gate and recomputes it.
func (s *IssueStore) RetractVote(ctx context.Context, issueID int, userID, gate string) (*IssueDetail, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM issues WHERE id = $1)`, issueID).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrIssueNotFound
	}
	if _, err := tx.Exec(ctx, `DELETE FROM issue_votes WHERE issue_id = $1 AND user_id = $2 AND gate = $3`, issueID, userID, gate); err != nil {
		return nil, err
	}
	if err := recomputeGate(ctx, tx, issueID, gate); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.Get(ctx, issueID, userID)
}

// MarkFixed lets the reporter declare the issue resolved, opening the fix gate for
// community verification. Re-marking resets any prior fix votes (e.g. after a fix
// was disputed and the issue reopened).
func (s *IssueStore) MarkFixed(ctx context.Context, issueID int, userID, note, photoURL string) (*IssueDetail, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var reporter *string
	err = tx.QueryRow(ctx, `SELECT reporter_user_id::text FROM issues WHERE id = $1 FOR UPDATE`, issueID).Scan(&reporter)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrIssueNotFound
		}
		return nil, err
	}
	if reporter == nil || *reporter != userID {
		return nil, ErrNotReporter
	}

	if _, err := tx.Exec(ctx, `DELETE FROM issue_votes WHERE issue_id = $1 AND gate = 'fix'`, issueID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE issues
		SET fix_status = 'pending', fix_confirms = 0, fix_disputes = 0,
			fixed_at = now(), fixed_note = $2, fixed_photo_url = $3, updated_at = now()
		WHERE id = $1`, issueID, note, photoURL); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	// Reporter is the actor; notifyIssue excludes them, so this reaches followers.
	if photoURL != "" {
		s.syncMediaIfHidden(ctx, issueID)
	}
	s.notifyIssue(ctx, issueID, userID, "issue_fixed_claimed",
		"A fix was reported — please verify", "The reporter marked an issue you follow as fixed.")
	return s.Get(ctx, issueID, userID)
}

// UserDisplayName returns a citizen's display name for public attribution, never
// their email. Falls back to "Citizen" when no display name is set.
func (s *IssueStore) UserDisplayName(ctx context.Context, userID string) string {
	var name string
	_ = s.pool.QueryRow(ctx, `SELECT COALESCE(display_name,'') FROM users WHERE id = $1`, userID).Scan(&name)
	if strings.TrimSpace(name) == "" {
		return "Citizen"
	}
	return name
}

// Delete permanently removes an issue and all its associated votes.
// Returns ErrIssueNotFound if no row with that id exists.
func (s *IssueStore) Delete(ctx context.Context, id int) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM issues WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrIssueNotFound
	}
	return nil
}

// ─────────────────────────────────────────────────────────────────────────────
// Engagement: follow / watch, me-too, similar-issue (duplicate) detection,
// official replies, and notification fan-out.
// ─────────────────────────────────────────────────────────────────────────────

// issueMeta is the minimal issue context used to address notifications.
type issueMeta struct {
	Title     string
	Reporter  string // reporter_user_id ("" if anonymous)
	Sensitive bool   // confidential category (women-safety, crime, corruption): redact on push
}

func (s *IssueStore) issueMeta(ctx context.Context, issueID int) issueMeta {
	var m issueMeta
	var reporter *string
	var categorySlug string
	var categoryConfidential bool
	_ = s.pool.QueryRow(ctx, `
		SELECT i.title, i.reporter_user_id::text, COALESCE(c.slug,''), COALESCE(c.confidential, false)
		FROM issues i LEFT JOIN issue_categories c ON c.id = i.category_id
		WHERE i.id = $1`, issueID).Scan(&m.Title, &reporter, &categorySlug, &categoryConfidential)
	if reporter != nil {
		m.Reporter = *reporter
	}
	m.Sensitive = categoryConfidential || SensitiveCategory(categorySlug)
	return m
}

// followerIDs returns the user ids watching an issue. A hidden issue has none:
// its followers can no longer open it, so its news goes to the reporter only.
func (s *IssueStore) followerIDs(ctx context.Context, issueID int) []string {
	rows, err := s.pool.Query(ctx, `SELECT f.user_id::text FROM issue_follows f
		JOIN issues i ON i.id = f.issue_id AND i.is_public WHERE f.issue_id = $1`, issueID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			break
		}
		ids = append(ids, id)
	}
	return ids
}

// notifyIssue fans an in-app notification out to the issue's reporter + followers
// (minus the actor). Best-effort and nil-safe when no notifier is wired.
func (s *IssueStore) notifyIssue(ctx context.Context, issueID int, actorID, ntype, title, body string) {
	if s.notifier == nil {
		return
	}
	meta := s.issueMeta(ctx, issueID)
	recipients := append(s.followerIDs(ctx, issueID), meta.Reporter)
	actorName := ""
	if actorID != "" {
		actorName = s.UserDisplayName(ctx, actorID)
	}
	// Hand the (batched) fan-out to the async queue so the civic action returns
	// without waiting on the notification write or the push mirror.
	s.notifier.EnqueueMany(recipients, NotifyInput{
		ActorID: actorID, ActorName: actorName, Type: ntype, IssueID: issueID, Title: title, Body: body,
		Sensitive: meta.Sensitive,
	})
}

// notifyReporter sends a notification to the reporter alone (e.g. vote tallies).
func (s *IssueStore) notifyReporter(ctx context.Context, issueID int, actorID, ntype, title, body string) {
	if s.notifier == nil {
		return
	}
	meta := s.issueMeta(ctx, issueID)
	if meta.Reporter == "" {
		return
	}
	actorName := ""
	if actorID != "" {
		actorName = s.UserDisplayName(ctx, actorID)
	}
	s.notifier.EnqueueOne(NotifyInput{
		RecipientID: meta.Reporter, ActorID: actorID, ActorName: actorName,
		Type: ntype, IssueID: issueID, Title: title, Body: body,
		Sensitive: meta.Sensitive,
	})
}

// Follow makes the user watch an issue (idempotent).
func (s *IssueStore) Follow(ctx context.Context, issueID int, userID string) (*IssueDetail, error) {
	if _, err := s.pool.Exec(ctx,
		`INSERT INTO issue_follows (issue_id, user_id) VALUES ($1, $2)
		 ON CONFLICT (issue_id, user_id) DO UPDATE SET via_issue_id = NULL`,
		issueID, userID); err != nil {
		return nil, err
	}
	return s.Get(ctx, issueID, userID)
}

// Unfollow stops the user watching an issue.
func (s *IssueStore) Unfollow(ctx context.Context, issueID int, userID string) (*IssueDetail, error) {
	if _, err := s.pool.Exec(ctx,
		`DELETE FROM issue_follows WHERE issue_id = $1 AND user_id = $2`, issueID, userID); err != nil {
		return nil, err
	}
	return s.Get(ctx, issueID, userID)
}

// SetVisibility lets the reporter hide their issue from public view, or re-publish
// it. Reporter-only: returns ErrNotReporter if the caller is not the reporter.
func (s *IssueStore) SetVisibility(ctx context.Context, issueID int, userID string, isPublic bool) (*IssueDetail, error) {
	var locked bool
	err := s.pool.QueryRow(ctx,
		`SELECT COALESCE(visibility_locked, FALSE) FROM issues WHERE id = $1 AND reporter_user_id = $2`,
		issueID, userID).Scan(&locked)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotReporter
	}
	if err != nil {
		return nil, err
	}
	if locked && isPublic {
		return nil, ErrVisibilityLocked
	}
	// The lock is re-checked in the UPDATE so a concurrent admin lock still wins.
	// Hiding makes it the reporter's own choice: a review that had hidden the
	// report no longer decides when it is public (hidden_reason), and its lock goes.
	// A linked duplicate is never published from here; an admin undoes the link.
	tag, err := s.pool.Exec(ctx,
		`UPDATE issues SET is_public = $3, updated_at = now(),
			visibility_locked = visibility_locked AND hidden_reason = '', hidden_reason = ''
		 WHERE id = $1 AND reporter_user_id = $2
		   AND NOT ($3 AND (COALESCE(visibility_locked, FALSE) OR duplicate_of_id IS NOT NULL))`,
		issueID, userID, isPublic)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrVisibilityLocked
	}
	if err := s.SyncIssueMedia(context.WithoutCancel(ctx), issueID); err != nil {
		slog.Warn("issue media: sync after visibility change", "issue", issueID, "err", err)
	}
	return s.Get(ctx, issueID, userID)
}

// AdminSetVisibility is the moderator's visibility control: show or hide an
// issue and lock it so its reporter cannot change it back. Hiding always locks
// (a moderator hid it for a reason); making it public clears the lock. Returns
// ErrIssueNotFound for an unknown id.
//
// Publishing a report that was hidden as a duplicate undoes the whole link, so
// supporters copied to the original are taken back too.
func (s *IssueStore) AdminSetVisibility(ctx context.Context, issueID int, isPublic bool, actorID string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	lock := lockReviewIssue
	if isPublic {
		lock = lockDuplicate
	}
	r, err := lock(ctx, tx, issueID)
	if err != nil {
		return err
	}
	if isPublic && r.duplicateOf != 0 {
		if err := undoDuplicate(ctx, tx, issueID, r, actorID); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx,
		`UPDATE issues SET is_public = $2, visibility_locked = NOT $2, hidden_reason = '', updated_at = now() WHERE id = $1`,
		issueID, isPublic); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	if err := s.SyncIssueMedia(context.WithoutCancel(ctx), issueID); err != nil {
		slog.Warn("issue media: sync after moderator visibility change", "issue", issueID, "err", err)
	}
	return nil
}

// AddPlatformReply posts a reply from NammaTN itself (by an admin) to the issue
// thread: badged "NammaTN", shown under the site's name rather than the admin's.
// Comment-only — it never changes the issue's status. Notifies the reporter and
// followers. Returns ErrIssueNotFound for an unknown id.
func (s *IssueStore) AddPlatformReply(ctx context.Context, issueID int, adminUserID, body string) (*IssueUpdate, error) {
	var id int
	err := s.pool.QueryRow(ctx, `
		INSERT INTO issue_updates (issue_id, user_id, body, update_type, is_official, official_label, official_dept, official_kind)
		SELECT i.id, $2, $3, 'official_reply', TRUE, 'NammaTN team', 'NammaTN', 'platform'
		FROM issues i WHERE i.id = $1
		RETURNING id`,
		issueID, adminUserID, body).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrIssueNotFound
	}
	if err != nil {
		return nil, err
	}
	u, err := s.getUpdate(ctx, id)
	if err != nil {
		return nil, err
	}
	// Named as NammaTN, not the admin; the admin is still the actor, so they are
	// not notified of their own reply.
	if s.notifier != nil {
		meta := s.issueMeta(ctx, issueID)
		s.notifier.EnqueueMany(append(s.followerIDs(ctx, issueID), meta.Reporter), NotifyInput{
			ActorID: adminUserID, ActorName: "NammaTN", Type: "official_reply", IssueID: issueID,
			Title: "NammaTN replied to your report", Body: "The NammaTN team responded to an issue you follow.",
			Sensitive: meta.Sensitive,
		})
	}
	return u, nil
}

// ListFollowed returns the issues a citizen follows and may still see, newest
// first. cursor is the
// shared opaque keyset token (see EncodeCursor/DecodeCursor); when empty, offset
// paging is used unchanged. Returns the same (items, nextCursor, hasMore) shape
// as List.
func (s *IssueStore) ListFollowed(ctx context.Context, userID string, limit, offset int, cursor string) (items []Issue, nextCursor string, hasMore bool, err error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	base := issueSelect + `
		JOIN issue_follows f ON f.issue_id = i.id AND f.user_id = $1 AND (i.is_public OR i.reporter_user_id = $1)`

	var query string
	var args []any
	if t, id, ok := DecodeCursor(cursor); ok {
		query = base + ` AND (i.created_at, i.id) < ($2, $3)
			ORDER BY i.created_at DESC, i.id DESC LIMIT $4`
		args = []any{userID, t, id, limit + 1}
	} else {
		query = base + ` ORDER BY i.created_at DESC, i.id DESC LIMIT $2 OFFSET $3`
		args = []any{userID, limit + 1, offset}
	}
	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, "", false, err
	}
	defer rows.Close()
	for rows.Next() {
		i, err := scanIssue(rows)
		if err != nil {
			return nil, "", false, err
		}
		hideReporter(&i, userID)
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, "", false, err
	}
	if len(items) > limit {
		items = items[:limit]
		hasMore = true
	}
	if hasMore && len(items) > 0 {
		last := items[len(items)-1]
		nextCursor = EncodeCursor(last.CreatedAt, last.ID)
	}
	return items, nextCursor, hasMore, nil
}

// SimilarInput parameterises duplicate detection at report time.
type SimilarInput struct {
	CategorySlug string
	Latitude     float64
	Longitude    float64
	DistrictID   int
	RadiusMeters float64
	ViewerID     string // signed-in user ("" for anonymous) — hidden issues stay theirs only
}

// SimilarIssues finds open issues near a candidate report — by GPS radius when
// coordinates are supplied, otherwise by district + category. Resolved issues are
// excluded. Used to nudge "me too" instead of filing a duplicate.
func (s *IssueStore) SimilarIssues(ctx context.Context, in SimilarInput) ([]Issue, error) {
	radius := in.RadiusMeters
	if radius <= 0 || radius > 5000 {
		radius = 250
	}
	hasGeo := in.Latitude != 0 && in.Longitude != 0
	var conds []string
	var args []any
	add := func(tmpl string, val any) {
		args = append(args, val)
		conds = append(conds, fmt.Sprintf(tmpl, len(args)))
	}
	conds = append(conds, "i.fix_status <> 'verified'")
	conds, args = appendVisibilityCond(conds, args, in.ViewerID)
	if in.CategorySlug != "" {
		add("c.slug = $%d", in.CategorySlug)
	}
	if hasGeo {
		args = append(args, in.Longitude)
		lonPos := len(args)
		args = append(args, in.Latitude)
		latPos := len(args)
		args = append(args, radius)
		radPos := len(args)
		conds = append(conds, fmt.Sprintf(
			"i.geom IS NOT NULL AND ST_DWithin(i.geom::geography, ST_SetSRID(ST_MakePoint($%d,$%d),4326)::geography, $%d)",
			lonPos, latPos, radPos))
	} else if in.DistrictID > 0 {
		add("i.district_id = $%d", in.DistrictID)
	} else {
		return []Issue{}, nil
	}
	query := issueSelect + " WHERE " + strings.Join(conds, " AND ") + " ORDER BY i.created_at DESC LIMIT 5"
	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []Issue
	for rows.Next() {
		i, err := scanIssue(rows)
		if err != nil {
			return nil, err
		}
		hideReporter(&i, in.ViewerID)
		items = append(items, i)
	}
	return items, rows.Err()
}

// OfficialNearbyIssues finds up to 5 other open issues in userID's official scope
// that are likely duplicates of issueID: same category, within 200m, excluding
// the anchor itself and anything already resolved. Unlike SimilarIssues (which
// gates on public/own visibility for the citizen report-time nudge), this gates
// on the official's department/district scope (see officialScopeSubquery) so it
// also surfaces confidential in-scope duplicates — e.g. two women-safety reports
// of the same incident, which SimilarIssues would never show a non-reporter
// official. An anchor with no GPS geotag returns an empty slice rather than
// falling back to a district/AC-centroid match, which would produce false
// positives (every ungeotagged issue in the district "matches").
func (s *IssueStore) OfficialNearbyIssues(ctx context.Context, userID string, issueID int) ([]Issue, error) {
	query := issueSelect + `
		JOIN issues anchor ON anchor.id = $2
		WHERE i.id IN (` + officialScopeSubquery + `)
			AND i.id <> anchor.id
			AND anchor.geom IS NOT NULL
			AND i.geom IS NOT NULL
			AND i.category_id = anchor.category_id
			AND i.fix_status <> 'verified'
			AND i.service_status NOT IN ('resolved','rejected')
			AND ST_DWithin(i.geom::geography, anchor.geom::geography, 200)
		ORDER BY i.geom <-> anchor.geom
		LIMIT 5`
	rows, err := s.pool.Query(ctx, query, userID, issueID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []Issue
	for rows.Next() {
		i, err := scanIssue(rows)
		if err != nil {
			return nil, err
		}
		hideReporter(&i, "")
		items = append(items, i)
	}
	return items, rows.Err()
}

// AddOfficialReply posts a government official's badged reply to the issue thread.
// Officials comment only — this never changes issue status. label/dept are the
// snapshotted assignment scope. Notifies the reporter + followers.
func (s *IssueStore) AddOfficialReply(ctx context.Context, issueID int, userID, body, photoURL, label, dept string, assignmentID int) (*IssueUpdate, error) {
	var aID any
	if assignmentID > 0 {
		aID = assignmentID
	}
	var id int
	err := s.pool.QueryRow(ctx, `
		INSERT INTO issue_updates (issue_id, user_id, body, photo_url, update_type, is_official, official_label, official_dept, assignment_id)
		VALUES ($1, $2, $3, $4, 'official_reply', TRUE, $5, $6, $7)
		RETURNING id`,
		issueID, userID, body, photoURL, label, dept, aID).Scan(&id)
	if err != nil {
		return nil, err
	}
	if photoURL != "" {
		s.syncMediaIfHidden(ctx, issueID)
	}
	u, err := s.getUpdate(ctx, id)
	if err != nil {
		return nil, err
	}
	labelText := label
	if labelText == "" {
		labelText = "A government official"
	}
	s.notifyIssue(ctx, issueID, userID, "official_reply",
		"A government official responded", labelText+" responded to an issue you follow.")
	return u, nil
}

// officialScopeSubquery matches issues routed to any of a user's active official
// assignments (by department, narrowed by district when the assignment sets one).
// Confidential issues (corruption, crime, women-safety) ARE included: the concerned
// department must be able to view and resolve them. Reporter identity is always
// anonymised in the queue (see hideReporter), and these issues never appear on the
// public board — so confidentiality to the public is preserved. A report linked to
// the one it repeats is left out: the original is the one case to work.
const officialScopeSubquery = `
	SELECT i2.id FROM issues i2
	JOIN official_assignments oa ON oa.user_id = $1 AND oa.active
		AND oa.department_slug = i2.department_slug
		AND (oa.district_id IS NULL OR oa.district_id = i2.district_id)
	WHERE i2.duplicate_of_id IS NULL`

// OfficialScopeWhere builds the officialScopeSubquery WHERE fragment for an
// arbitrary table alias and starting placeholder position — the single source of
// truth the portalscope package's Scope.IssueWhere delegates to for the OFFICIAL
// kind, so /portal/* runs the byte-identical scope predicate /official/* always
// has. argStart is the placeholder number to bind userID to (usually 1); the
// returned fragment references exactly that one placeholder.
func OfficialScopeWhere(alias string, argStart int) (string, []any) {
	sub := fmt.Sprintf(`
	SELECT i2.id FROM issues i2
	JOIN official_assignments oa ON oa.user_id = $%d AND oa.active
		AND oa.department_slug = i2.department_slug
		AND (oa.district_id IS NULL OR oa.district_id = i2.district_id)
	WHERE i2.duplicate_of_id IS NULL`, argStart)
	return alias + ".id IN (" + sub + ")", nil
}

// DepartmentScopeWhere builds a statewide, department-only WHERE fragment: the
// predicate an admin gets when "acting as" a department lead via ?department=
// <slug> (see portalscope.Scope.AdminDepartmentSlug) — independent of any
// official_assignments row. Mirrors OfficialScopeWhere's own district_id IS NULL
// (state-lead) case, just without the official_assignments join. argStart is the
// placeholder number to bind the department slug to (usually 1).
func DepartmentScopeWhere(alias string, argStart int) string {
	return fmt.Sprintf("%s.department_slug = $%d AND %s.duplicate_of_id IS NULL", alias, argStart, alias)
}

// OfficialCovers reports whether the user has an active official assignment whose
// department (and optional district) scope covers the given issue. Used to let an
// in-scope official open a confidential issue's detail page. A linked duplicate is
// not covered: its address leads officials to the original too.
func (s *IssueStore) OfficialCovers(ctx context.Context, issueID int, userID string) (bool, error) {
	if userID == "" {
		return false, nil
	}
	var ok bool
	err := s.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM issues i
			JOIN official_assignments oa ON oa.user_id = $2 AND oa.active
				AND oa.department_slug = i.department_slug
				AND (oa.district_id IS NULL OR oa.district_id = i.district_id)
			WHERE i.id = $1 AND i.duplicate_of_id IS NULL
		)`, issueID, userID).Scan(&ok)
	return ok, err
}

// OfficialInScopeIDs filters ids down to the ones within userID's official scope
// (see officialScopeSubquery) — used by bulk actions to pre-check which of a
// batch of issue ids the caller may actually act on, before looping SetStatus
// over the allowed subset.
func (s *IssueStore) OfficialInScopeIDs(ctx context.Context, userID string, ids []int) (map[int]bool, error) {
	out := map[int]bool{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := s.pool.Query(ctx, `
		SELECT i.id FROM issues i
		WHERE i.id = ANY($2) AND i.id IN (`+officialScopeSubquery+`)`, userID, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

// officialScopedQuery builds the SELECT (scope + status/category/district filters
// + sort + limit/offset) shared by OfficialQueue/OfficialQueueExport and their
// generic PortalQueue/PortalQueueExport siblings. scopeSQL is a self-contained
// boolean SQL fragment (e.g. "i.id IN (...)") whose placeholders are exactly
// scopeArgs, numbered from $1 — same convention as portalPoints/portalHotspots.
// Mirrors OfficialQueue's original clamp: an f.Limit outside (0, maxLimit] falls
// back to defaultLimit. The API queue caps at a small page (200/50 default), the
// CSV export caps much higher so an official can pull their whole backlog in one
// file.
func officialScopedQuery(scopeSQL string, scopeArgs []any, f IssueFilter, defaultLimit, maxLimit int) (string, []any) {
	conds := []string{scopeSQL}
	args := append([]any{}, scopeArgs...)
	add := func(tmpl string, val any) {
		args = append(args, val)
		conds = append(conds, fmt.Sprintf(tmpl, len(args)))
	}
	if f.Status != "" {
		add("("+displayStatusExpr+") = $%d", f.Status)
	}
	if f.CategorySlug != "" {
		add("c.slug = $%d", f.CategorySlug)
	}
	if f.DistrictID > 0 {
		add("i.district_id = $%d", f.DistrictID)
	}
	// SLAState narrows to a Right-to-Service triage bucket. The three values are a
	// closed, whitelisted set (switched in Go, not user-interpolated), so these
	// fixed SQL fragments carry no injection risk despite not being parameterised.
	switch f.SLAState {
	case "breached":
		conds = append(conds, "i.service_status NOT IN ('resolved','rejected') AND i.sla_due_at < now()")
	case "due_soon":
		conds = append(conds, "i.service_status NOT IN ('resolved','rejected') AND i.sla_due_at >= now() AND i.sla_due_at < now() + interval '3 days'")
	case "unacknowledged":
		conds = append(conds, "i.service_status NOT IN ('resolved','rejected') AND i.sla_due_at IS NULL")
	}
	limit := f.Limit
	if limit <= 0 || limit > maxLimit {
		limit = defaultLimit
	}
	args = append(args, limit)
	limitPos := len(args)
	args = append(args, f.Offset)
	offsetPos := len(args)

	// Triage default surfaces the most severe first; an explicit sort overrides.
	order := orderClause("severity")
	if f.Sort != "" {
		order = orderClause(f.Sort)
	}
	query := fmt.Sprintf("%s WHERE %s %s LIMIT $%d OFFSET $%d",
		issueSelect, strings.Join(conds, " AND "), order, limitPos, offsetPos)
	return query, args
}

// OfficialQueue returns the issues in an official's department/jurisdiction scope,
// newest first, with the same optional filters as the public list. Delegates to
// portalQueue with the official scope fragment so this runs the byte-identical
// query it always has.
func (s *IssueStore) OfficialQueue(ctx context.Context, userID string, f IssueFilter) ([]Issue, error) {
	sql, _ := OfficialScopeWhere("i", 1)
	return s.portalQueue(ctx, sql, []any{userID}, f, 50, 200)
}

// PortalQueue is the generic, portalscope-gated equivalent of OfficialQueue —
// same query body, scoped via an arbitrary scope fragment instead of always
// officialScopeSubquery (e.g. an admin "acting as" a department lead).
func (s *IssueStore) PortalQueue(ctx context.Context, scopeSQL string, scopeArgs []any, f IssueFilter) ([]Issue, error) {
	return s.portalQueue(ctx, scopeSQL, scopeArgs, f, 50, 200)
}

// OfficialQueueExport is OfficialQueue's SQL with the same scope + filters, but a
// much higher hard cap (10,000 rows) so an official's CSV export isn't clipped to
// the API's small default page.
func (s *IssueStore) OfficialQueueExport(ctx context.Context, userID string, f IssueFilter) ([]Issue, error) {
	sql, _ := OfficialScopeWhere("i", 1)
	return s.portalQueue(ctx, sql, []any{userID}, f, 10000, 10000)
}

// PortalQueueExport is the generic equivalent of OfficialQueueExport.
func (s *IssueStore) PortalQueueExport(ctx context.Context, scopeSQL string, scopeArgs []any, f IssueFilter) ([]Issue, error) {
	return s.portalQueue(ctx, scopeSQL, scopeArgs, f, 10000, 10000)
}

// portalQueue is the shared query body for OfficialQueue(Export)/PortalQueue(Export).
func (s *IssueStore) portalQueue(ctx context.Context, scopeSQL string, scopeArgs []any, f IssueFilter, defaultLimit, maxLimit int) ([]Issue, error) {
	query, args := officialScopedQuery(scopeSQL, scopeArgs, f, defaultLimit, maxLimit)
	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []Issue
	for rows.Next() {
		i, err := scanIssue(rows)
		if err != nil {
			return nil, err
		}
		// Officials may see reporter identities within their scope is NOT desired —
		// keep reporter anonymity (only the reporter sees their own name).
		hideReporter(&i, "")
		items = append(items, i)
	}
	return items, rows.Err()
}

// OfficialSummary returns status counts scoped to an official's assignments.
// Delegates to portalSummary with the official scope fragment so this runs the
// byte-identical query it always has.
func (s *IssueStore) OfficialSummary(ctx context.Context, userID string) (*IssueSummary, error) {
	sql, _ := OfficialScopeWhere("i", 1)
	return s.portalSummary(ctx, sql, []any{userID})
}

// PortalSummary is the generic, portalscope-gated equivalent of OfficialSummary —
// same query body, scoped via an arbitrary scope fragment instead of always
// officialScopeSubquery.
func (s *IssueStore) PortalSummary(ctx context.Context, scopeSQL string, scopeArgs []any) (*IssueSummary, error) {
	return s.portalSummary(ctx, scopeSQL, scopeArgs)
}

// portalSummary is the shared query body for OfficialSummary/PortalSummary.
// scopeSQL is a self-contained boolean SQL fragment (e.g. "i.id IN (...)") whose
// placeholders are exactly scopeArgs, numbered from $1.
func (s *IssueStore) portalSummary(ctx context.Context, scopeSQL string, scopeArgs []any) (*IssueSummary, error) {
	var out IssueSummary
	err := s.pool.QueryRow(ctx, `
		SELECT
			COUNT(*),
			COUNT(*) FILTER (WHERE report_status = 'pending' AND fix_status = 'none'),
			COUNT(*) FILTER (WHERE report_status = 'verified' AND fix_status = 'none'),
			COUNT(*) FILTER (WHERE fix_status = 'pending'),
			COUNT(*) FILTER (WHERE fix_status = 'verified'),
			COUNT(*) FILTER (WHERE report_status = 'disputed' OR fix_status = 'disputed')
		FROM issues i WHERE `+scopeSQL, scopeArgs...).Scan(
		&out.Total, &out.Unverified, &out.Verified, &out.FixPending, &out.Resolved, &out.Disputed)
	if err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT COALESCE(c.slug,''), COALESCE(c.name,'Uncategorised'), COALESCE(c.name_local,''), COALESCE(c.icon,''), COUNT(*)
		FROM issues i
		LEFT JOIN issue_categories c ON c.id = i.category_id
		WHERE `+scopeSQL+`
		GROUP BY c.slug, c.name, c.name_local, c.icon ORDER BY COUNT(*) DESC`, scopeArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out.ByCategory = []CategoryCount{}
	for rows.Next() {
		var cc CategoryCount
		if err := rows.Scan(&cc.Slug, &cc.Name, &cc.NameLocal, &cc.Icon, &cc.Count); err != nil {
			return nil, err
		}
		out.ByCategory = append(out.ByCategory, cc)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Right-to-Service SLA position for the same scope — separate from the
	// community peer-verification counts above (service_status / sla_due_at /
	// acknowledged_at / service_resolved_at / citizen_rating all live on issues,
	// added by ServiceStore.EnsureSchema).
	var sla OfficialSLA
	if err := s.pool.QueryRow(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE i.service_status NOT IN ('resolved','rejected') AND i.sla_due_at IS NULL),
			COUNT(*) FILTER (WHERE i.service_status NOT IN ('resolved','rejected') AND i.sla_due_at >= now() + interval '3 days'),
			COUNT(*) FILTER (WHERE i.service_status NOT IN ('resolved','rejected') AND i.sla_due_at >= now() AND i.sla_due_at < now() + interval '3 days'),
			COUNT(*) FILTER (WHERE i.service_status NOT IN ('resolved','rejected') AND i.sla_due_at < now()),
			COUNT(*) FILTER (WHERE i.service_status = 'resolved'),
			COUNT(*) FILTER (WHERE i.service_status = 'rejected'),
			COALESCE(percentile_cont(0.5) WITHIN GROUP (ORDER BY EXTRACT(EPOCH FROM (i.service_resolved_at - i.created_at))/86400.0) FILTER (WHERE i.service_resolved_at IS NOT NULL), 0),
			COALESCE(AVG(EXTRACT(EPOCH FROM (i.acknowledged_at - i.created_at))/3600.0) FILTER (WHERE i.acknowledged_at IS NOT NULL), 0),
			COALESCE(AVG(i.citizen_rating), 0)
		FROM issues i WHERE `+scopeSQL, scopeArgs...).Scan(
		&sla.Unacknowledged, &sla.OnTime, &sla.DueSoon, &sla.Breached, &sla.Resolved, &sla.Rejected,
		&sla.MedianResolutionDays, &sla.AvgAckHours, &sla.AvgRating); err != nil {
		return nil, err
	}
	out.SLA = &sla

	return &out, nil
}

// HotspotCell is one occupied grid cell in the official's scoped GIS density map:
// aggregate-only (counts, no issue ids), so confidential reports contribute to the
// density signal without leaking their identity.
type HotspotCell struct {
	Lat            float64    `json:"lat"`
	Lng            float64    `json:"lng"`
	Total          int        `json:"total"`
	Open           int        `json:"open"`
	Breached       int        `json:"breached"`
	AvgOpenAgeDays float64    `json:"avgOpenAgeDays"`
	TopCategory    string     `json:"topCategory"`
	BBox           [4]float64 `json:"bbox"` // minLng, minLat, maxLng, maxLat
}

// OfficialHotspots grids the official's scoped, genuinely-geotagged issues (no AC-
// centroid fallback — only real GPS fixes contribute) onto a gridDeg-sized grid and
// returns one cell per occupied bucket, busiest first. Mirrors the ClusterPoints
// grid idiom, extended with SLA + top-category aggregates for the official GIS view.
// Delegates to portalHotspots with the official scope fragment (placeholders
// starting at $1 = userID) so this runs the byte-identical query it always has.
func (s *IssueStore) OfficialHotspots(ctx context.Context, userID string, gridDeg float64) ([]HotspotCell, error) {
	return s.portalHotspots(ctx, "i.id IN ("+officialScopeSubquery+")", []any{userID}, gridDeg)
}

// PortalHotspots is the generic, portalscope-gated equivalent of OfficialHotspots —
// same query body, scoped via an arbitrary Scope fragment instead of always
// officialScopeSubquery.
func (s *IssueStore) PortalHotspots(ctx context.Context, scopeSQL string, scopeArgs []any, gridDeg float64) ([]HotspotCell, error) {
	return s.portalHotspots(ctx, scopeSQL, scopeArgs, gridDeg)
}

// portalHotspots is the shared query body for OfficialHotspots/PortalHotspots.
// scopeSQL's placeholders are exactly scopeArgs, numbered from $1; gridDeg is
// bound at $(len(scopeArgs)+1), the first placeholder after the scope args.
func (s *IssueStore) portalHotspots(ctx context.Context, scopeSQL string, scopeArgs []any, gridDeg float64) ([]HotspotCell, error) {
	if gridDeg <= 0 {
		gridDeg = 1.0 / 111.0 // ~1km
	}
	args := append(append([]any{}, scopeArgs...), gridDeg)
	gridPos := len(args)
	rows, err := s.pool.Query(ctx, fmt.Sprintf(`
		SELECT
			AVG(i.latitude), AVG(i.longitude), COUNT(*) AS total,
			COUNT(*) FILTER (WHERE i.service_status NOT IN ('resolved','rejected')) AS open,
			COUNT(*) FILTER (WHERE i.service_status NOT IN ('resolved','rejected') AND i.sla_due_at < now()) AS breached,
			COALESCE(AVG(EXTRACT(EPOCH FROM (now() - i.created_at))/86400.0) FILTER (WHERE i.service_status NOT IN ('resolved','rejected')), 0) AS avg_age,
			mode() WITHIN GROUP (ORDER BY c.name) AS top_cat,
			MIN(i.longitude), MIN(i.latitude), MAX(i.longitude), MAX(i.latitude)
		FROM issues i
		LEFT JOIN issue_categories c ON c.id = i.category_id
		WHERE %s AND i.latitude IS NOT NULL
		GROUP BY ROUND(i.latitude / $%d), ROUND(i.longitude / $%d)
		ORDER BY open DESC, total DESC
		LIMIT 40`, scopeSQL, gridPos, gridPos), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []HotspotCell
	for rows.Next() {
		var c HotspotCell
		var topCat *string
		if err := rows.Scan(&c.Lat, &c.Lng, &c.Total, &c.Open, &c.Breached, &c.AvgOpenAgeDays, &topCat,
			&c.BBox[0], &c.BBox[1], &c.BBox[2], &c.BBox[3]); err != nil {
			return nil, err
		}
		if topCat != nil {
			c.TopCategory = *topCat
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// geoStatsLevels whitelists the level values OfficialGeoStats accepts — a
// controlled fragment, never user SQL.
var geoStatsLevels = map[string]bool{"district": true}

// GeoUnit is one administrative unit's aggregate issue stats in the official's
// scope — resolution counts only, no issue-level detail.
type GeoUnit struct {
	ID             int     `json:"id"`
	LGDCode        string  `json:"lgdCode"`
	Name           string  `json:"name"`
	Total          int     `json:"total"`
	Open           int     `json:"open"`
	Resolved       int     `json:"resolved"`
	ResolutionRate float64 `json:"resolutionRate"`
	Breached       int     `json:"breached"`
}

// OfficialGeoStats aggregates the official's scoped issues by administrative unit
// (currently: district). level is whitelisted against geoStatsLevels; an unknown
// or empty level defaults to "district". Delegates to portalGeoStats with the
// official scope fragment (placeholders starting at $1 = userID) so this runs
// the byte-identical query it always has.
func (s *IssueStore) OfficialGeoStats(ctx context.Context, userID, level string) (string, []GeoUnit, error) {
	return s.portalGeoStats(ctx, "i.id IN ("+officialScopeSubquery+")", []any{userID}, level)
}

// PortalGeoStats is the generic, portalscope-gated equivalent of OfficialGeoStats —
// same query body, scoped via an arbitrary Scope fragment instead of always
// officialScopeSubquery.
func (s *IssueStore) PortalGeoStats(ctx context.Context, scopeSQL string, scopeArgs []any, level string) (string, []GeoUnit, error) {
	return s.portalGeoStats(ctx, scopeSQL, scopeArgs, level)
}

// portalGeoStats is the shared query body for OfficialGeoStats/PortalGeoStats.
// scopeSQL's placeholders are exactly scopeArgs, numbered from $1.
func (s *IssueStore) portalGeoStats(ctx context.Context, scopeSQL string, scopeArgs []any, level string) (string, []GeoUnit, error) {
	if !geoStatsLevels[level] {
		level = "district"
	}
	rows, err := s.pool.Query(ctx, `
		SELECT d.id, COALESCE(d.lgd_code::text, ''), d.name,
			COUNT(*) AS total,
			COUNT(*) FILTER (WHERE i.service_status NOT IN ('resolved','rejected')) AS open,
			COUNT(*) FILTER (WHERE i.service_status = 'resolved') AS resolved,
			COUNT(*) FILTER (WHERE i.service_status NOT IN ('resolved','rejected') AND i.sla_due_at < now()) AS breached
		FROM issues i
		JOIN districts d ON d.id = i.district_id
		WHERE `+scopeSQL+`
		GROUP BY d.id, d.lgd_code, d.name
		ORDER BY total DESC`, scopeArgs...)
	if err != nil {
		return level, nil, err
	}
	defer rows.Close()
	var out []GeoUnit
	for rows.Next() {
		var u GeoUnit
		var resolved int
		if err := rows.Scan(&u.ID, &u.LGDCode, &u.Name, &u.Total, &u.Open, &resolved, &u.Breached); err != nil {
			return level, nil, err
		}
		u.Resolved = resolved
		if u.Total > 0 {
			u.ResolutionRate = float64(resolved) / float64(u.Total)
		}
		out = append(out, u)
	}
	return level, out, rows.Err()
}

// ─────────────────────────────────────────────────────────────────────────────
// Elected representatives (MLA / MP) — constituency-scoped queue + badged replies.
// ─────────────────────────────────────────────────────────────────────────────

// repScopeSubquery matches public issues in a representative's constituency: an
// MLA's assembly constituency, or the districts of an MP's parliamentary seat.
const repScopeSubquery = `
	SELECT i2.id FROM issues i2
	JOIN representative_assignments ra ON ra.user_id = $1 AND ra.active
		AND (
			(ra.kind = 'mla' AND ra.ac_id = i2.ac_id)
			OR (ra.kind = 'mp' AND EXISTS (SELECT 1 FROM pc_districts pd WHERE pd.pc_id = ra.pc_id AND pd.district_id = i2.district_id))
		)
	WHERE i2.is_public`

// RepresentativeQueue returns the issues in a representative's constituency scope.
func (s *IssueStore) RepresentativeQueue(ctx context.Context, userID string, f IssueFilter) ([]Issue, error) {
	conds := []string{"i.id IN (" + repScopeSubquery + ")"}
	args := []any{userID}
	add := func(tmpl string, val any) {
		args = append(args, val)
		conds = append(conds, fmt.Sprintf(tmpl, len(args)))
	}
	if f.Status != "" {
		add("("+displayStatusExpr+") = $%d", f.Status)
	}
	if f.CategorySlug != "" {
		add("c.slug = $%d", f.CategorySlug)
	}
	if f.VerifiedOnly {
		conds = append(conds, "i.report_status = 'verified' AND i.fix_status = 'none'")
	}
	if f.Unanswered {
		conds = append(conds, "NOT EXISTS (SELECT 1 FROM issue_updates iu WHERE iu.issue_id = i.id AND iu.official_kind IN ('mla','mp'))")
	}
	if f.WardID > 0 {
		add("i.ward_id = $%d", f.WardID)
	}
	limit := f.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	args = append(args, limit)
	limitPos := len(args)
	args = append(args, f.Offset)
	offsetPos := len(args)
	order := orderClause("severity")
	if f.Sort != "" {
		order = orderClause(f.Sort)
	}
	query := fmt.Sprintf("%s WHERE %s %s LIMIT $%d OFFSET $%d",
		issueSelect, strings.Join(conds, " AND "), order, limitPos, offsetPos)
	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []Issue
	for rows.Next() {
		i, err := scanIssue(rows)
		if err != nil {
			return nil, err
		}
		hideReporter(&i, "")
		items = append(items, i)
	}
	return items, rows.Err()
}

// RepresentativeSummary returns status counts scoped to a representative's seat.
func (s *IssueStore) RepresentativeSummary(ctx context.Context, userID string) (*IssueSummary, error) {
	var out IssueSummary
	err := s.pool.QueryRow(ctx, `
		SELECT
			COUNT(*),
			COUNT(*) FILTER (WHERE report_status = 'pending' AND fix_status = 'none'),
			COUNT(*) FILTER (WHERE report_status = 'verified' AND fix_status = 'none'),
			COUNT(*) FILTER (WHERE fix_status = 'pending'),
			COUNT(*) FILTER (WHERE fix_status = 'verified'),
			COUNT(*) FILTER (WHERE report_status = 'disputed' OR fix_status = 'disputed')
		FROM issues i WHERE i.id IN (`+repScopeSubquery+`)`, userID).Scan(
		&out.Total, &out.Unverified, &out.Verified, &out.FixPending, &out.Resolved, &out.Disputed)
	if err != nil {
		return nil, err
	}
	out.ByCategory = []CategoryCount{}
	rows, err := s.pool.Query(ctx, `
		SELECT COALESCE(c.slug,''), COALESCE(c.name,'Uncategorised'), COALESCE(c.name_local,''), COALESCE(c.icon,''), COUNT(*)
		FROM issues i LEFT JOIN issue_categories c ON c.id = i.category_id
		WHERE i.id IN (`+repScopeSubquery+`)
		GROUP BY c.slug, c.name, c.name_local, c.icon ORDER BY COUNT(*) DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var cc CategoryCount
		if err := rows.Scan(&cc.Slug, &cc.Name, &cc.NameLocal, &cc.Icon, &cc.Count); err != nil {
			return nil, err
		}
		out.ByCategory = append(out.ByCategory, cc)
	}
	return &out, rows.Err()
}

// AddRepresentativeReply posts an MLA/MP badged reply (comment-only).
func (s *IssueStore) AddRepresentativeReply(ctx context.Context, issueID int, userID, body, photoURL, kind, label string) (*IssueUpdate, error) {
	dept := "MLA"
	if kind == "mp" {
		dept = "MP"
	}
	var id int
	err := s.pool.QueryRow(ctx, `
		INSERT INTO issue_updates (issue_id, user_id, body, photo_url, update_type, is_official, official_label, official_dept, official_kind)
		VALUES ($1, $2, $3, $4, 'official_reply', TRUE, $5, $6, $7)
		RETURNING id`,
		issueID, userID, body, photoURL, label, dept, kind).Scan(&id)
	if err != nil {
		return nil, err
	}
	if photoURL != "" {
		s.syncMediaIfHidden(ctx, issueID)
	}
	u, err := s.getUpdate(ctx, id)
	if err != nil {
		return nil, err
	}
	who := dept
	if label != "" {
		who = label
	}
	s.notifyIssue(ctx, issueID, userID, "representative_reply",
		"Your "+dept+" responded", who+" responded to an issue you follow.")
	return u, nil
}

// ─────────────────────────────────────────────────────────────────────────────
// Police work-desk — assignment-scoped issue queue + summary.
// ─────────────────────────────────────────────────────────────────────────────

// womenSafetyIssueExpr is the SQL predicate that is TRUE when an issue belongs
// to the women-safety category. Controlled fragment (no user input), safe to
// interpolate. Used to exclude women-safety issues from the queues of police
// assignments that are NOT women-scoped (see policeScopeCondition).
const womenSafetyIssueExpr = `(i.category_id IN (SELECT id FROM issue_categories WHERE slug = 'women-safety'))`

// assignmentIsWomenScoped reports whether a single police assignment is
// permitted to handle women-safety issues. Per the women-safety guard, only an
// All-Women Police Station (station scope, station_type='all_women') or the
// Singappenn Padai wing (wing scope, wing_slug='singappenn-padai') qualifies.
// The wing case is decidable from the assignment alone; the station case needs
// the station's type, resolved here via a cheap lookup so policeScopeCondition
// can stay pure. unit/state scopes are never women-scoped.
// AssignmentIsWomenScoped is the exported form of assignmentIsWomenScoped, for
// the portalscope package to reuse when it resolves a police officer's Scope
// outside of policeScopeExpr's own ctx-bound loop.
func (s *IssueStore) AssignmentIsWomenScoped(ctx context.Context, a PoliceAssignment) bool {
	return s.assignmentIsWomenScoped(ctx, a)
}

func (s *IssueStore) assignmentIsWomenScoped(ctx context.Context, a PoliceAssignment) bool {
	switch a.Scope {
	case "wing":
		return strings.TrimSpace(a.WingSlug) == "singappenn-padai"
	case "station":
		if a.StationID == nil {
			return false
		}
		var stype string
		_ = s.pool.QueryRow(ctx, `SELECT COALESCE(station_type,'') FROM police_stations WHERE id = $1`, *a.StationID).Scan(&stype)
		return stype == "all_women"
	default:
		return false
	}
}

// policeScopeCondition builds the OR fragment and appends args for a single
// active PoliceAssignment. Returns ("", nil) when the assignment cannot be
// resolved to a WHERE condition (e.g. a unit with no district).
//
// womenScoped tells the builder whether THIS assignment is permitted to handle
// women-safety issues (an All-Women station or the Singappenn Padai wing). When
// false, the women-safety category is excluded from the assignment's match set,
// so a non-women-scoped officer (e.g. state/unit/ordinary station/other wing)
// never sees women-safety issues in their queue — matching CanActOnIssue.
//
// Scope semantics:
//
//	station → issues.police_station_id = stationID
//	wing    → issues.wing_slug = wingSlug
//	unit    → issues.police_station_id IN (
//	              SELECT id FROM police_stations
//	              WHERE district_id = (SELECT revenue_district_id FROM police_units WHERE id = unitID)
//	          )
//	          If the unit has no revenue_district_id (special unit), contributes no rows.
//	state   → police_station_id IS NOT NULL OR (wing_slug IS NOT NULL AND wing_slug <> '')
func policeScopeCondition(a PoliceAssignment, womenScoped bool, args []any) (string, []any) {
	// guard wraps a per-assignment condition with the women-safety exclusion when
	// the assignment is not women-scoped. women-scoped assignments are unaffected.
	guard := func(cond string) string {
		if womenScoped {
			return cond
		}
		return "(" + cond + " AND NOT " + womenSafetyIssueExpr + ")"
	}

	switch a.Scope {
	case "station":
		if a.StationID == nil {
			return "", args
		}
		args = append(args, *a.StationID)
		return guard(fmt.Sprintf("i.police_station_id = $%d", len(args))), args

	case "wing":
		slug := strings.TrimSpace(a.WingSlug)
		if slug == "" {
			return "", args
		}
		args = append(args, slug)
		return guard(fmt.Sprintf("i.wing_slug = $%d", len(args))), args

	case "unit":
		if a.UnitID == nil {
			return "", args
		}
		args = append(args, *a.UnitID)
		// Sub-select resolves the unit's revenue district at query time.
		// If revenue_district_id IS NULL the sub-select returns no rows,
		// so the IN clause is empty and the assignment contributes nothing —
		// exactly the desired semantics for special units without a district.
		return guard(fmt.Sprintf(`i.police_station_id IN (
			SELECT ps.id FROM police_stations ps
			WHERE ps.district_id = (
				SELECT pu.revenue_district_id FROM police_units pu WHERE pu.id = $%d
			)
		)`, len(args))), args

	case "state":
		return guard("(i.police_station_id IS NOT NULL OR (i.wing_slug IS NOT NULL AND i.wing_slug <> ''))"), args

	default:
		return "", args
	}
}

// policeScopeExpr builds the combined scope WHERE fragment (OR of all active
// assignments). Returns "", nil when there are no resolvable assignments. Each
// assignment's women-scoped status is resolved here (per assignment) so the
// women-safety guard is applied consistently with CanActOnIssue: a women-safety
// issue is only matched by an All-Women station or the Singappenn Padai wing.
func (s *IssueStore) policeScopeExpr(ctx context.Context, assignments []PoliceAssignment, args []any) (string, []any) {
	var clauses []string
	for _, a := range assignments {
		if !a.Active {
			continue
		}
		clause, newArgs := policeScopeCondition(a, s.assignmentIsWomenScoped(ctx, a), args)
		if clause == "" {
			continue
		}
		clauses = append(clauses, clause)
		args = newArgs
	}
	if len(clauses) == 0 {
		return "", args
	}
	return "(" + strings.Join(clauses, " OR ") + ")", args
}

// PoliceQueue returns the issues visible to the given police assignments,
// newest first (or by severity when no explicit sort), with the same optional
// filters as the public list.  Reporter identity is always anonymised.
func (s *IssueStore) PoliceQueue(ctx context.Context, assignments []PoliceAssignment, f IssueFilter) ([]Issue, error) {
	scopeExpr, args := s.policeScopeExpr(ctx, assignments, nil)
	if scopeExpr == "" {
		// No resolvable active assignments → empty queue, not an error.
		return []Issue{}, nil
	}
	conds := []string{scopeExpr}
	add := func(tmpl string, val any) {
		args = append(args, val)
		conds = append(conds, fmt.Sprintf(tmpl, len(args)))
	}
	if f.Status != "" {
		add("("+displayStatusExpr+") = $%d", f.Status)
	}
	if f.CategorySlug != "" {
		add("c.slug = $%d", f.CategorySlug)
	}
	if f.Severity != "" {
		add("i.severity = $%d", f.Severity)
	}
	if f.DistrictID > 0 {
		add("i.district_id = $%d", f.DistrictID)
	}
	if kw := strings.TrimSpace(f.Q); kw != "" {
		args = append(args, "%"+kw+"%")
		conds = append(conds, fmt.Sprintf("(i.title ILIKE $%d OR i.description ILIKE $%d)", len(args), len(args)))
	}
	limit := f.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	args = append(args, limit)
	limitPos := len(args)
	args = append(args, f.Offset)
	offsetPos := len(args)

	// Triage default surfaces the most severe first; explicit sort overrides.
	order := orderClause("severity")
	if f.Sort != "" {
		order = orderClause(f.Sort)
	}
	query := fmt.Sprintf("%s WHERE %s %s LIMIT $%d OFFSET $%d",
		issueSelect, strings.Join(conds, " AND "), order, limitPos, offsetPos)
	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []Issue
	for rows.Next() {
		i, err := scanIssue(rows)
		if err != nil {
			return nil, err
		}
		// Police officers see reporter identity anonymised (same as officials).
		hideReporter(&i, "")
		items = append(items, i)
	}
	return items, rows.Err()
}

// PoliceSummary returns status + category counts scoped to the given police
// assignments.  Returns zeroed counts (not an error) when there are no
// resolvable active assignments.
func (s *IssueStore) PoliceSummary(ctx context.Context, assignments []PoliceAssignment) (*IssueSummary, error) {
	var out IssueSummary
	out.ByCategory = []CategoryCount{}

	scopeExpr, args := s.policeScopeExpr(ctx, assignments, nil)
	if scopeExpr == "" {
		return &out, nil
	}

	if err := s.pool.QueryRow(ctx, fmt.Sprintf(`
		SELECT
			COUNT(*),
			COUNT(*) FILTER (WHERE i.report_status = 'pending' AND i.fix_status = 'none'),
			COUNT(*) FILTER (WHERE i.report_status = 'verified' AND i.fix_status = 'none'),
			COUNT(*) FILTER (WHERE i.fix_status = 'pending'),
			COUNT(*) FILTER (WHERE i.fix_status = 'verified'),
			COUNT(*) FILTER (WHERE i.report_status = 'disputed' OR i.fix_status = 'disputed')
		FROM issues i WHERE %s`, scopeExpr), args...).Scan(
		&out.Total, &out.Unverified, &out.Verified, &out.FixPending, &out.Resolved, &out.Disputed); err != nil {
		return nil, err
	}

	rows, err := s.pool.Query(ctx, fmt.Sprintf(`
		SELECT COALESCE(c.slug,''), COALESCE(c.name,'Uncategorised'), COALESCE(c.name_local,''), COALESCE(c.icon,''), COUNT(*)
		FROM issues i
		LEFT JOIN issue_categories c ON c.id = i.category_id
		WHERE %s
		GROUP BY c.slug, c.name, c.name_local, c.icon ORDER BY COUNT(*) DESC`, scopeExpr), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var cc CategoryCount
		if err := rows.Scan(&cc.Slug, &cc.Name, &cc.NameLocal, &cc.Icon, &cc.Count); err != nil {
			return nil, err
		}
		out.ByCategory = append(out.ByCategory, cc)
	}
	return &out, rows.Err()
}

// CanActOnIssue reports whether the police user (identified by userID) has at
// least one active assignment whose scope covers the given issue. The check
// mirrors the shared policeScopeCondition predicate used by PoliceQueue so
// scope semantics are identical for both the queue and the act gate.
//
// Women-safety guard: a women-safety issue (category slug 'women-safety') is
// actionable ONLY by an assignment whose station is of type 'all_women', OR
// whose wing_slug is 'singappenn-padai'. unit / state scopes (and any other
// station/wing) cannot act on women-safety. This guard is keyed on the
// women-safety SLUG specifically — NOT the generic confidential flag, which is
// also set on crime-reporting and corruption-bribery (those stay actionable by
// state/unit/wing officers, e.g. DVAC, Cyber, drug crimes). The same guard is
// applied in policeScopeCondition so PoliceQueue honours it identically.
func (s *IssueStore) CanActOnIssue(ctx context.Context, userID string, issueID int, assignments []PoliceAssignment) (bool, error) {
	if userID == "" || len(assignments) == 0 {
		return false, nil
	}

	// Load the columns we need to evaluate scope + the women-safety guard.
	var policeStationID *int
	var wingSlug *string
	var isWomenSafety bool
	if err := s.pool.QueryRow(ctx, `
		SELECT i.police_station_id, i.wing_slug,
			(c.slug = 'women-safety')
		FROM issues i
		LEFT JOIN issue_categories c ON c.id = i.category_id
		WHERE i.id = $1`, issueID).Scan(&policeStationID, &wingSlug, &isWomenSafety); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, ErrIssueNotFound
		}
		return false, err
	}

	stationID := 0
	if policeStationID != nil {
		stationID = *policeStationID
	}
	wing := ""
	if wingSlug != nil {
		wing = *wingSlug
	}

	for _, a := range assignments {
		if !a.Active {
			continue
		}
		switch a.Scope {
		case "station":
			if a.StationID == nil || *a.StationID == 0 {
				continue
			}
			if stationID != *a.StationID {
				continue
			}
			// Women-safety guard: only an All-Women Police Station may act via station scope.
			if isWomenSafety {
				var stype string
				_ = s.pool.QueryRow(ctx, `SELECT COALESCE(station_type,'') FROM police_stations WHERE id = $1`, *a.StationID).Scan(&stype)
				if stype != "all_women" {
					continue
				}
			}
			return true, nil

		case "wing":
			slug := strings.TrimSpace(a.WingSlug)
			if slug == "" || wing == "" || wing != slug {
				continue
			}
			// Women-safety guard: only the Singappenn Padai wing may act on women-safety via wing scope.
			if isWomenSafety && slug != "singappenn-padai" {
				continue
			}
			return true, nil

		case "unit":
			if a.UnitID == nil || stationID == 0 {
				continue
			}
			// unit scope never covers women-safety (only AWPS station or Singappenn Padai wing do).
			if isWomenSafety {
				continue
			}
			// The unit covers an issue when the issue's station is in the unit's revenue district.
			var inUnit bool
			if err := s.pool.QueryRow(ctx, `
				SELECT EXISTS(
					SELECT 1 FROM police_stations ps
					WHERE ps.id = $1
					  AND ps.district_id = (
						SELECT pu.revenue_district_id FROM police_units pu WHERE pu.id = $2
					  )
				)`, stationID, *a.UnitID).Scan(&inUnit); err != nil || !inUnit {
				continue
			}
			return true, nil

		case "state":
			if stationID == 0 && wing == "" {
				continue
			}
			// state scope never covers women-safety (only AWPS station or Singappenn Padai
			// wing do). Crime, corruption, cyber, drug etc. remain actionable by state scope.
			if isWomenSafety {
				continue
			}
			return true, nil
		}
	}
	return false, nil
}

// PoliceActionInput is the validated payload for a police action on an issue.
type PoliceActionInput struct {
	IssueID      int
	UserID       string
	AssignmentID int    // the matching assignment (for audit); 0 if unset
	Status       string // acknowledged | in_progress | action_taken | resolved
	Note         string // citizen-visible note (optional)
	FirRef       string // FIR / CSR reference (optional)
	ScopeLabel   string // display label from the matching assignment
}

// validPoliceStatuses are the allowed values for PoliceActionInput.Status.
var validPoliceStatuses = map[string]bool{
	"acknowledged": true,
	"in_progress":  true,
	"action_taken": true,
	"resolved":     true,
}

// ValidPoliceStatus reports whether s is a recognised police status value.
func ValidPoliceStatus(s string) bool { return validPoliceStatuses[s] }

// PoliceAction updates the police track on an issue (atomically) and appends a
// citizen-visible update_type='police_action' row to the thread. It also
// notifies the reporter + followers. Returns the updated issue detail.
func (s *IssueStore) PoliceAction(ctx context.Context, in PoliceActionInput) (*IssueDetail, error) {
	if !ValidPoliceStatus(in.Status) {
		return nil, errors.New("invalid police status: must be one of acknowledged, in_progress, action_taken, resolved")
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// Lock the issue row for update and load current timestamps to guard
	// "first-transition" semantics (acknowledged_at / resolved_at only set once).
	var curPoliceStatus string
	var curAcknowledgedAt, curResolvedAt *time.Time
	if err := tx.QueryRow(ctx, `
		SELECT COALESCE(police_status,''), police_acknowledged_at, police_resolved_at
		FROM issues WHERE id = $1 FOR UPDATE`, in.IssueID).Scan(&curPoliceStatus, &curAcknowledgedAt, &curResolvedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrIssueNotFound
		}
		return nil, err
	}

	now := time.Now()
	var acknowledgedAt, resolvedAt *time.Time
	if curAcknowledgedAt != nil {
		acknowledgedAt = curAcknowledgedAt // preserve first-transition value
	} else if in.Status == "acknowledged" {
		acknowledgedAt = &now
	}
	if curResolvedAt != nil {
		resolvedAt = curResolvedAt // preserve first-transition value
	} else if in.Status == "resolved" {
		resolvedAt = &now
	}

	firRef := strings.TrimSpace(in.FirRef)

	// Update the police track columns.
	if _, err := tx.Exec(ctx, `
		UPDATE issues SET
			police_status         = $2,
			police_status_at      = now(),
			police_acknowledged_at = COALESCE($3, police_acknowledged_at),
			police_resolved_at    = COALESCE($4, police_resolved_at),
			police_fir_ref        = CASE WHEN $5 <> '' THEN $5 ELSE police_fir_ref END,
			police_acted_by       = $6,
			-- Phase 3: mirror onto the canonical service track so the police-action
			-- endpoint (and older clients) keep service_status in sync. $2 is a valid
			-- service status; service first-transition timestamps mirror the police ones.
			service_status        = $2,
			acknowledged_at       = COALESCE(acknowledged_at, $3),
			service_resolved_at   = COALESCE(service_resolved_at, $4),
			updated_at            = now()
		WHERE id = $1`,
		in.IssueID, in.Status, acknowledgedAt, resolvedAt, firRef, in.UserID); err != nil {
		return nil, err
	}

	// Build the citizen-visible update body.
	actionLabel := map[string]string{
		"acknowledged": "Police Acknowledged",
		"in_progress":  "Under Investigation",
		"action_taken": "Action Taken",
		"resolved":     "Resolved by Police",
	}[in.Status]
	body := actionLabel
	if note := strings.TrimSpace(in.Note); note != "" {
		body = actionLabel + ": " + note
	}
	if firRef != "" {
		body += " (Ref: " + firRef + ")"
	}
	label := in.ScopeLabel
	if label == "" {
		label = "TN Police"
	}

	// Append citizen-visible update row (kind = police_action, badged as official).
	var updateID int
	if err := tx.QueryRow(ctx, `
		INSERT INTO issue_updates
			(issue_id, user_id, body, update_type, is_official, official_label, official_dept, official_kind)
		VALUES ($1, $2, $3, 'police_action', TRUE, $4, 'home', 'police')
		RETURNING id`,
		in.IssueID, in.UserID, body, label).Scan(&updateID); err != nil {
		return nil, err
	}

	// Audit log row (insert into police_action_log).
	if _, err := tx.Exec(ctx, `
		INSERT INTO police_action_log
			(issue_id, user_id, assignment_id, action, fir_ref, note)
		VALUES ($1, $2, NULLIF($3, 0), $4, $5, $6)`,
		in.IssueID, in.UserID, in.AssignmentID, in.Status, firRef, strings.TrimSpace(in.Note)); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	// Notify reporter + followers about the police action.
	s.notifyIssue(ctx, in.IssueID, in.UserID, "police_action",
		"Police updated your report", label+" updated the status: "+actionLabel+".")

	return s.Get(ctx, in.IssueID, in.UserID)
}

// ─────────────────────────────────────────────────────────────────────────────
// Accountability leaderboard — civic scorecard of issues per constituency/district.
// ─────────────────────────────────────────────────────────────────────────────

// LeaderboardRow is one ranked area (assembly constituency or district) with its
// issue counts, resolution rate, and the elected representative responsible.
type LeaderboardRow struct {
	Scope          string  `json:"scope"` // "ac" | "district"
	ACID           int     `json:"acId,omitempty"`
	ACNumber       int     `json:"acNumber,omitempty"`
	ACName         string  `json:"acName,omitempty"`
	DistrictID     int     `json:"districtId,omitempty"`
	DistrictName   string  `json:"districtName,omitempty"`
	RepName        string  `json:"repName,omitempty"` // MLA (ac scope)
	RepParty       string  `json:"repParty,omitempty"`
	RepPhotoUrl    string  `json:"repPhotoUrl,omitempty"` // MLA headshot path (ac scope)
	Total          int     `json:"total"`
	Open           int     `json:"open"`           // reported but not resolved
	Resolved       int     `json:"resolved"`       // fix verified
	ResolutionRate float64 `json:"resolutionRate"` // resolved / total, %
}

// Leaderboard ranks areas by reported civic issues. scope is "ac" (assembly
// constituency → MLA) or "district". sort is total|open|best|worst. minReports
// hides thin samples. Areas with zero reports are omitted.
func (s *IssueStore) Leaderboard(ctx context.Context, scope, sort string, minReports, limit int) ([]LeaderboardRow, error) {
	if minReports < 1 {
		minReports = 1
	}
	if limit <= 0 || limit > 500 {
		limit = 250
	}
	order := "total DESC"
	switch sort {
	case "open":
		order = "open DESC, total DESC"
	case "best":
		order = "resolution_rate DESC, total DESC"
	case "worst":
		order = "resolution_rate ASC, total DESC"
	}

	var query string
	if scope == "district" {
		query = `
			SELECT 'district' AS scope, 0, 0, '', d.id, COALESCE(d.name,''), '', '', '',
				COUNT(i.id) AS total,
				COUNT(i.id) FILTER (WHERE i.fix_status <> 'verified') AS open,
				COUNT(i.id) FILTER (WHERE i.fix_status = 'verified') AS resolved,
				ROUND(100.0 * COUNT(i.id) FILTER (WHERE i.fix_status = 'verified') / NULLIF(COUNT(i.id),0), 1) AS resolution_rate
			FROM districts d
			JOIN issues i ON i.district_id = d.id AND i.is_public
			GROUP BY d.id, d.name
			HAVING COUNT(i.id) >= $1
			ORDER BY ` + order + ` LIMIT $2`
	} else {
		query = `
			SELECT 'ac' AS scope, ac.id, COALESCE(ac.ac_number,0), COALESCE(ac.name,''),
				COALESCE(d.id,0), COALESCE(d.name,''), COALESCE(ac.mla_name,''), COALESCE(ac.mla_party,''),
				COALESCE(ac.mla_photo_url,''),
				COUNT(i.id) AS total,
				COUNT(i.id) FILTER (WHERE i.fix_status <> 'verified') AS open,
				COUNT(i.id) FILTER (WHERE i.fix_status = 'verified') AS resolved,
				ROUND(100.0 * COUNT(i.id) FILTER (WHERE i.fix_status = 'verified') / NULLIF(COUNT(i.id),0), 1) AS resolution_rate
			FROM assembly_constituencies ac
			LEFT JOIN districts d ON d.id = ac.district_id
			JOIN issues i ON i.ac_id = ac.id AND i.is_public
			GROUP BY ac.id, ac.ac_number, ac.name, ac.mla_name, ac.mla_party, ac.mla_photo_url, d.id, d.name
			HAVING COUNT(i.id) >= $1
			ORDER BY ` + order + ` LIMIT $2`
	}

	rows, err := s.pool.Query(ctx, query, minReports, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []LeaderboardRow
	for rows.Next() {
		var r LeaderboardRow
		var rate *float64
		if err := rows.Scan(&r.Scope, &r.ACID, &r.ACNumber, &r.ACName, &r.DistrictID, &r.DistrictName,
			&r.RepName, &r.RepParty, &r.RepPhotoUrl, &r.Total, &r.Open, &r.Resolved, &rate); err != nil {
			return nil, err
		}
		if rate != nil {
			r.ResolutionRate = *rate
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// seedCategories is the curated issue taxonomy + category -> responsible department
// routing map. Department slugs match db/init/004_departments seed (deptdata).
var seedCategories = []IssueCategory{
	{Slug: "roads-potholes", Name: "Roads & Potholes", NameLocal: "சாலைகள் & பள்ளங்கள்", DepartmentSlug: "highways", Icon: "construction", DefaultSeverity: "medium", DisplayOrder: 1, Description: "Damaged roads, potholes, broken pavements"},
	{Slug: "streetlights", Name: "Street Lights", NameLocal: "தெரு விளக்குகள்", DepartmentSlug: "municipal-admin", Icon: "lightbulb", DefaultSeverity: "low", DisplayOrder: 2, Description: "Non-working or missing street lighting"},
	{Slug: "water-supply", Name: "Water Supply", NameLocal: "குடிநீர் வழங்கல்", DepartmentSlug: "municipal-admin", Icon: "droplets", DefaultSeverity: "high", DisplayOrder: 3, Description: "No water, contaminated supply, leaks"},
	{Slug: "electricity", Name: "Electricity / Power", NameLocal: "மின்சாரம்", DepartmentSlug: "energy", Icon: "zap", DefaultSeverity: "high", DisplayOrder: 4, Description: "Power cuts, faulty lines, transformer issues"},
	{Slug: "drainage-sewage", Name: "Drainage & Sewage", NameLocal: "வடிகால் & கழிவுநீர்", DepartmentSlug: "municipal-admin", Icon: "waves", DefaultSeverity: "medium", DisplayOrder: 5, Description: "Blocked or overflowing drains and sewage"},
	{Slug: "garbage-sanitation", Name: "Garbage & Sanitation", NameLocal: "குப்பை & சுகாதாரம்", DepartmentSlug: "municipal-admin", Icon: "trash-2", DefaultSeverity: "medium", DisplayOrder: 6, Description: "Uncollected garbage, sanitation problems"},
	{Slug: "public-health", Name: "Public Health", NameLocal: "பொது சுகாதாரம்", DepartmentSlug: "health", Icon: "heart-pulse", DefaultSeverity: "high", DisplayOrder: 7, Description: "Hospital, mosquito/disease, food-safety issues"},
	{Slug: "public-transport", Name: "Public Transport", NameLocal: "பொது போக்குவரத்து", DepartmentSlug: "transport", Icon: "bus", DefaultSeverity: "medium", DisplayOrder: 8, Description: "Buses, routes, overcharging, safety"},
	{Slug: "ration-pds", Name: "Ration / PDS", NameLocal: "ரேஷன் / பொது விநியோகம்", DepartmentSlug: "cooperation-food", Icon: "shopping-cart", DefaultSeverity: "medium", DisplayOrder: 9, Description: "Ration shop denial, quality, weights"},
	{Slug: "education", Name: "Schools & Education", NameLocal: "பள்ளிகள் & கல்வி", DepartmentSlug: "school-education", Icon: "book-open", DefaultSeverity: "medium", DisplayOrder: 10, Description: "School infrastructure, teachers, mid-day meal"},
	{Slug: "land-revenue", Name: "Land & Revenue Records", NameLocal: "நிலம் & வருவாய் பதிவுகள்", DepartmentSlug: "revenue-disaster-management", Icon: "land-plot", DefaultSeverity: "medium", DisplayOrder: 11, Description: "Patta, encroachment, revenue records"},
	{Slug: "environment", Name: "Pollution & Environment", NameLocal: "மாசு & சுற்றுச்சூழல்", DepartmentSlug: "environment-forests", Icon: "leaf", DefaultSeverity: "medium", DisplayOrder: 12, Description: "Air/water/noise pollution, tree felling"},
	{Slug: "corruption-bribery", Name: "Corruption / Bribery", NameLocal: "ஊழல் / லஞ்சம்", DepartmentSlug: "home", Icon: "triangle-alert", DefaultSeverity: "high", DisplayOrder: 13, Confidential: true, Description: "Bribery or misuse of office (handled confidentially)"},
	{Slug: "women-safety", Name: "Women & Child Safety", NameLocal: "பெண்கள் & குழந்தைகள் பாதுகாப்பு", DepartmentSlug: "home", Icon: "shield-alert", DefaultSeverity: "critical", DisplayOrder: 14, Confidential: true, Description: "Harassment, stalking, or safety threats (confidential — not an emergency service)"},
	{Slug: "stray-animals", Name: "Stray Animals & Menace", NameLocal: "தெருநாய் & விலங்கு தொல்லை", DepartmentSlug: "municipal-admin", Icon: "dog", DefaultSeverity: "medium", DisplayOrder: 15, Description: "Stray dogs, cattle on roads, monkey menace, dead animals"},
	{Slug: "encroachment", Name: "Encroachment & Illegal Construction", NameLocal: "ஆக்கிரமிப்பு & சட்டவிரோத கட்டுமானம்", DepartmentSlug: "municipal-admin", Icon: "fence", DefaultSeverity: "medium", DisplayOrder: 16, Description: "Footpath/road encroachment, unauthorised construction, illegal hoardings"},
	{Slug: "public-safety-hazards", Name: "Public Safety & Hazards", NameLocal: "பொது பாதுகாப்பு & அபாயங்கள்", DepartmentSlug: "municipal-admin", Icon: "siren", DefaultSeverity: "high", DisplayOrder: 17, Description: "Open manholes, fallen trees, exposed live wires, stagnant water"},
	{Slug: "crime-reporting", Name: "Crime Reporting", NameLocal: "குற்ற புகார்", DepartmentSlug: "home", Icon: "badge-alert", DefaultSeverity: "high", DisplayOrder: 18, Confidential: true, Description: "Theft, assault, fraud, cybercrime and other crimes (confidential — not an emergency service, call 100 for crimes in progress)"},
	{Slug: "heritage-monuments", Name: "Heritage & Monuments", NameLocal: "மரபு & நினைவுச்சின்னங்கள்", DepartmentSlug: "tourism-culture", Icon: "landmark", DefaultSeverity: "medium", DisplayOrder: 19, Description: "Damage, defacement, encroachment or poor upkeep at heritage sites, monuments and tourist places"},
	{Slug: "bridges-flyovers", Name: "Bridges & Flyovers", NameLocal: "பாலங்கள் & மேம்பாலங்கள்", DepartmentSlug: "highways", Icon: "route", DefaultSeverity: "medium", DisplayOrder: 20, Description: "Damaged bridges, culverts, flyovers and pedestrian subways"},
	{Slug: "road-safety", Name: "Road Safety", NameLocal: "சாலை பாதுகாப்பு", DepartmentSlug: "highways", Icon: "traffic-cone", DefaultSeverity: "medium", DisplayOrder: 21, Description: "Missing signage, faded markings, broken medians or guardrails, accident-prone spots"},
	{Slug: "water-bodies", Name: "Water Bodies", NameLocal: "நீர்நிலைகள்", DepartmentSlug: "public-works", Icon: "waves", DefaultSeverity: "medium", DisplayOrder: 22, Description: "Tank, lake or canal encroachment, silting, pollution, bund damage"},
	{Slug: "dams-canals", Name: "Dams & Canals", NameLocal: "அணைகள் & கால்வாய்கள்", DepartmentSlug: "public-works", Icon: "dam", DefaultSeverity: "high", DisplayOrder: 23, Description: "Dam, barrage or canal problems — leakage, shutter faults, unsafe structures"},
	{Slug: "flooding-drainage", Name: "Flooding & Waterlogging", NameLocal: "வெள்ளம் & நீர் தேக்கம்", DepartmentSlug: "public-works", Icon: "cloud-rain", DefaultSeverity: "high", DisplayOrder: 24, Description: "Flooding from canal overflow, tank breach or blocked storm drains"},
	{Slug: "govt-buildings", Name: "Government Buildings", NameLocal: "அரசு கட்டிடங்கள்", DepartmentSlug: "public-works", Icon: "building-2", DefaultSeverity: "medium", DisplayOrder: 25, Description: "Unsafe or dilapidated government buildings, schools and offices"},
	{Slug: "port-facilities", Name: "Port Facilities", NameLocal: "துறைமுக வசதிகள்", DepartmentSlug: "highways", Icon: "anchor", DefaultSeverity: "medium", DisplayOrder: 26, Description: "Minor-port infrastructure — jetties, breakwaters, fish landing centres"},
	// Natural Resources (Directorate of Geology & Mining). Confidential: illegal-mining
	// reporting carries retaliation risk, so — like corruption / crime — community
	// voting is suppressed and the reporter's identity is never shown to anyone else.
	{Slug: "mining-quarrying", Name: "Mining & Quarrying", NameLocal: "சுரங்கம் & கல்குவாரி", DepartmentSlug: "natural-resources", Icon: "land-plot", DefaultSeverity: "high", DisplayOrder: 27, Confidential: true, Description: "Illegal mining, quarrying or riverbed sand extraction — reported confidentially to protect you"},
	{Slug: "other", Name: "Other", NameLocal: "மற்றவை", DepartmentSlug: "mudhalvarin-mugavari", Icon: "circle-ellipsis", DefaultSeverity: "low", DisplayOrder: 99, Description: "Anything not covered above"},
}

// categoryFields declares the category-specific parameters collected by the report
// form when a category is selected. Keyed by category slug; merged into the API
// response by ListCategories. Bribery keeps its dedicated columns (not declared
// here). Keep women-safety fields minimal and non-identifying.
var categoryFields = map[string][]CategoryField{
	"roads-potholes": {
		// roadClass drives NammaTN's department classification (see
		// roadClassDepartment): highways are associated with NH/SH/district roads,
		// municipalities with town streets, and panchayats with village roads.
		// Optional — unset falls back to the category default.
		{Key: "roadClass", Label: "Type of road", LabelLocal: "சாலை வகை", Type: "select",
			Options: []string{"National highway", "State highway", "District road", "City / town street", "Village / panchayat road"},
			Help:    "Helps classify the report for public reference — highways are associated with the Highways department; town streets with the municipality. NammaTN does not send it to either office."},
		{Key: "damageType", Label: "Type of damage", LabelLocal: "சேத வகை", Type: "select",
			Options: []string{"Pothole", "Erosion / washout", "Broken pavement / shoulder", "Incomplete or abandoned work", "Unmarked / damaged speed breaker"}},
	},
	"bridges-flyovers": {
		{Key: "structureType", Label: "Structure", LabelLocal: "கட்டமைப்பு", Type: "select", Required: true,
			Options: []string{"Bridge", "Culvert", "Flyover", "Pedestrian subway / footbridge"}},
		{Key: "hazardLevel", Label: "How serious is it", LabelLocal: "எவ்வளவு தீவிரம்", Type: "select",
			Options: []string{"Visible damage — still passable", "Cracks / sinking — risky", "Unsafe — should be closed"}},
		{Key: "landmark", Label: "Nearest landmark / road", LabelLocal: "அருகிலுள்ள அடையாளம்", Type: "text", Placeholder: "e.g. on SH-49 near Kelambakkam junction"},
	},
	"road-safety": {
		{Key: "hazardType", Label: "Type of hazard", LabelLocal: "அபாய வகை", Type: "select", Required: true,
			Options: []string{"Missing / damaged signage", "Faded road markings", "Broken median / guardrail", "Accident-prone spot (black spot)", "No lighting on highway stretch", "Unsafe pedestrian crossing"}},
		{Key: "accidentsSeen", Label: "Accidents have happened here", Type: "checkbox"},
	},
	"water-bodies": {
		{Key: "waterbodyType", Label: "Water body", LabelLocal: "நீர்நிலை வகை", Type: "select", Required: true,
			Options: []string{"Tank / ery", "Lake", "Pond", "Canal", "River / stream"}},
		{Key: "issueType", Label: "What's wrong", LabelLocal: "என்ன பிரச்சனை", Type: "select", Required: true,
			Options: []string{"Encroachment", "Silting / shrinking", "Pollution / sewage inflow", "Bund / embankment damage", "Illegal dumping"}},
		{Key: "waterbodyName", Label: "Name of the water body", LabelLocal: "நீர்நிலையின் பெயர்", Type: "text", Placeholder: "e.g. Velachery ery"},
	},
	"dams-canals": {
		{Key: "structureType", Label: "Structure", LabelLocal: "கட்டமைப்பு", Type: "select", Required: true,
			Options: []string{"Dam", "Barrage / anicut", "Canal", "Sluice / shutter"}},
		{Key: "issueType", Label: "What's wrong", LabelLocal: "என்ன பிரச்சனை", Type: "select", Required: true,
			Options: []string{"Leakage / seepage", "Damaged shutter / sluice", "Structural cracks", "Canal breach / overflow", "Blocked / silted canal"}},
		{Key: "structureName", Label: "Name of the dam / canal", LabelLocal: "அணை / கால்வாய் பெயர்", Type: "text", Placeholder: "e.g. Chembarambakkam, Buckingham canal"},
	},
	"flooding-drainage": {
		{Key: "cause", Label: "Likely cause", LabelLocal: "காரணம்", Type: "select", Required: true,
			Options: []string{"Canal overflow", "Tank / lake breach or overflow", "Blocked storm drain", "Low-lying area — no drainage", "Not sure"}},
		{Key: "waterLevel", Label: "Water level", LabelLocal: "நீர் மட்டம்", Type: "select",
			Options: []string{"Ankle deep", "Knee deep", "Waist deep or more"}},
		{Key: "homesAffected", Label: "Homes / shops are flooded", Type: "checkbox"},
	},
	"govt-buildings": {
		{Key: "buildingType", Label: "Building", LabelLocal: "கட்டிட வகை", Type: "select", Required: true,
			Options: []string{"School / college", "Hospital / PHC building", "Government office", "Community hall", "Staff quarters", "Other public building"}},
		{Key: "riskLevel", Label: "Condition", LabelLocal: "நிலை", Type: "select",
			Options: []string{"Needs repair", "Leaking / damp", "Structurally unsafe"}},
		{Key: "buildingName", Label: "Building name", LabelLocal: "கட்டிடத்தின் பெயர்", Type: "text", Placeholder: "e.g. Govt Higher Secondary School, Tambaram"},
	},
	"port-facilities": {
		{Key: "facilityType", Label: "Facility", LabelLocal: "வசதி வகை", Type: "select", Required: true,
			Options: []string{"Jetty / wharf", "Breakwater", "Harbour road / approach", "Fish landing centre", "Lighting / safety equipment", "Other"}},
		{Key: "portName", Label: "Port", LabelLocal: "துறைமுகம்", Type: "text", Placeholder: "e.g. Cuddalore, Nagapattinam"},
	},
	"heritage-monuments": {
		// Which heritage site / monument the report is about. The web form offers
		// the curated heritage catalog as type-ahead suggestions, but the value
		// stays free text so citizens can name sites not (yet) in the catalog.
		{Key: "site", Label: "Heritage site / monument", LabelLocal: "மரபுத் தளம் / நினைவுச்சின்னம்", Type: "text",
			Placeholder: "e.g. Brihadisvara Temple, Thanjavur",
			Help:        "Pick from the suggestions or type the name if it isn't listed."},
	},
	"public-health": {
		// Which government facility the report is about — prefilled when a citizen
		// taps "Report an issue at this hospital" from a hospital page, but freely
		// editable for any public-health report.
		{Key: "facility", Label: "Hospital / facility", LabelLocal: "மருத்துவமனை / வசதி", Type: "text", Placeholder: "e.g. Government General Hospital"},
	},
	"mining-quarrying": {
		// Non-identifying by design (this is a confidential category): the fields
		// describe the activity and the material, never the reporter. vehicleNumber
		// is optional and helps the flying squad, but is never required.
		{Key: "activity", Label: "What's happening", LabelLocal: "என்ன நடக்கிறது", Type: "select", Required: true,
			Options: []string{"Unlicensed quarry / mine", "Quarrying beyond permitted boundary", "Riverbed / beach sand mining", "Over-extraction / excess depth", "Transport without permit", "Blasting or hours violation", "Abandoned pit left unfenced"}},
		{Key: "mineral", Label: "Material being taken", LabelLocal: "எடுக்கப்படும் பொருள்", Type: "select",
			Options: []string{"River sand", "Gravel / earth", "Rough stone / granite", "Limestone", "Other / not sure"}},
		{Key: "vehicleNumber", Label: "Vehicle number (if seen)", LabelLocal: "வாகன எண் (தெரிந்தால்)", Type: "text",
			Placeholder: "e.g. TN 00 XX 0000", Help: "Optional — a lorry or JCB number helps enforcement act faster."},
	},
	"women-safety": {
		{Key: "incidentType", Label: "What happened", LabelLocal: "என்ன நடந்தது", Type: "select", Required: true,
			Options: []string{"Harassment / eve-teasing", "Stalking", "Domestic violence", "Workplace harassment", "Cyber harassment", "Child safety", "Trafficking", "Other"}},
		{Key: "immediateDanger", Label: "Someone is in immediate danger", Type: "checkbox", Help: "If yes, please call 112 right now — this app does not dispatch help."},
		{Key: "minorInvolved", Label: "A child (under 18) is involved", Type: "checkbox"},
	},
	"stray-animals": {
		{Key: "animalType", Label: "Animal", LabelLocal: "விலங்கு", Type: "select", Required: true,
			Options: []string{"Dog", "Cattle / Buffalo", "Goat", "Monkey", "Pig", "Dead animal", "Other"}},
		{Key: "aggressive", Label: "Aggressive / has bitten someone", Type: "checkbox"},
		{Key: "count", Label: "Approx. how many", Type: "number", Placeholder: "e.g. 3"},
	},
	"encroachment": {
		{Key: "encroachmentType", Label: "Type of encroachment", LabelLocal: "ஆக்கிரமிப்பு வகை", Type: "select", Required: true,
			Options: []string{"Footpath / road", "Government land", "Water body", "Unauthorised construction", "Illegal hoarding / banner", "Shop / street vendor"}},
		{Key: "landmark", Label: "Nearest landmark / details", Type: "text", Placeholder: "e.g. opposite bus stand"},
	},
	"public-safety-hazards": {
		{Key: "hazardType", Label: "Type of hazard", LabelLocal: "அபாய வகை", Type: "select", Required: true,
			Options: []string{"Open manhole / drain", "Fallen tree", "Exposed live wire", "Weak / collapsed structure", "Stagnant water (mosquito)", "Flooding", "Other"}},
		{Key: "activeDanger", Label: "Actively dangerous right now", Type: "checkbox"},
	},
	"crime-reporting": {
		{Key: "crimeType", Label: "Type of crime", LabelLocal: "குற்ற வகை", Type: "select", Required: true,
			Options: []string{
				"Theft / Burglary",
				"Chain snatching / Robbery",
				"Physical assault",
				"Cybercrime / Online fraud",
				"Drug trafficking / Peddling",
				"Gambling / Illegal betting",
				"Land fraud / Property cheating",
				"Chit fund / Ponzi / Deposit fraud",
				"Idol / antique / temple theft",
				"Missing adult",
				"Vandalism / Property damage",
				"Communal tension / Hate crime",
				"Illegal weapons / Arms",
				"Other crime",
			}},
		{Key: "suspectKnown", Label: "Suspect is known to me", Type: "checkbox"},
		{Key: "crimeLocation", Label: "Where did it happen", LabelLocal: "எங்கு நடந்தது", Type: "text", Placeholder: "e.g. Near Ambattur bus stand"},
		{Key: "filedPoliceReport", Label: "Police complaint already filed (FIR / complaint no.)", Type: "checkbox"},
		{Key: "policeComplaintNo", Label: "FIR / complaint number (if filed)", Type: "text", Placeholder: "e.g. FIR 45/2026"},
	},
}

// ── Admin category CRUD ───────────────────────────────────────────────────────

// AdminListCategories returns all categories including inactive ones, for admin management.
func (s *IssueStore) AdminListCategories(ctx context.Context) ([]IssueCategory, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, slug, name, COALESCE(name_local,''), COALESCE(description,''),
			COALESCE(department_slug,''), COALESCE(icon,''), default_severity, display_order,
			confidential, active, admin_modified, COALESCE(fields, '[]'::jsonb)
		FROM issue_categories
		ORDER BY display_order, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []IssueCategory
	for rows.Next() {
		var c IssueCategory
		var fieldsJSON []byte
		if err := rows.Scan(&c.ID, &c.Slug, &c.Name, &c.NameLocal, &c.Description,
			&c.DepartmentSlug, &c.Icon, &c.DefaultSeverity, &c.DisplayOrder,
			&c.Confidential, &c.Active, &c.AdminModified, &fieldsJSON); err != nil {
			return nil, err
		}
		if len(fieldsJSON) > 2 {
			_ = json.Unmarshal(fieldsJSON, &c.Fields)
		}
		if len(c.Fields) == 0 {
			c.Fields = categoryFields[c.Slug]
		}
		items = append(items, c)
	}
	return items, rows.Err()
}

// generateSlug converts a name to a URL-safe slug.
func generateSlug(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == ' ' || r == '-' || r == '_':
			b.WriteByte('-')
		}
	}
	return strings.Trim(b.String(), "-")
}

// AdminCreateCategory creates a new issue category. Slug is auto-generated from name.
func (s *IssueStore) AdminCreateCategory(ctx context.Context, in AdminCategoryInput) (*IssueCategory, error) {
	if strings.TrimSpace(in.Name) == "" {
		return nil, fmt.Errorf("name is required")
	}
	if in.DefaultSeverity == "" {
		in.DefaultSeverity = "medium"
	}
	slug := generateSlug(in.Name)
	if slug == "" {
		return nil, fmt.Errorf("could not derive slug from name")
	}
	fieldsJSON, err := json.Marshal(in.Fields)
	if err != nil {
		fieldsJSON = []byte("[]")
	}
	var c IssueCategory
	err = s.pool.QueryRow(ctx, `
		INSERT INTO issue_categories
			(slug, name, name_local, description, department_slug, icon, default_severity,
			 display_order, confidential, fields, active, admin_modified)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,TRUE,TRUE)
		RETURNING id, slug, name, COALESCE(name_local,''), COALESCE(description,''),
			COALESCE(department_slug,''), COALESCE(icon,''), default_severity, display_order,
			confidential, active, admin_modified`,
		slug, in.Name, in.NameLocal, in.Description, in.DepartmentSlug, in.Icon,
		in.DefaultSeverity, in.DisplayOrder, in.Confidential, fieldsJSON,
	).Scan(&c.ID, &c.Slug, &c.Name, &c.NameLocal, &c.Description,
		&c.DepartmentSlug, &c.Icon, &c.DefaultSeverity, &c.DisplayOrder,
		&c.Confidential, &c.Active, &c.AdminModified)
	if err != nil {
		return nil, err
	}
	c.Fields = in.Fields
	return &c, nil
}

// AdminUpdateCategory updates an existing category and marks it admin_modified so
// the seed will not overwrite it on next restart.
func (s *IssueStore) AdminUpdateCategory(ctx context.Context, id int, in AdminCategoryInput) (*IssueCategory, error) {
	if strings.TrimSpace(in.Name) == "" {
		return nil, fmt.Errorf("name is required")
	}
	if in.DefaultSeverity == "" {
		in.DefaultSeverity = "medium"
	}
	fieldsJSON, err := json.Marshal(in.Fields)
	if err != nil {
		fieldsJSON = []byte("[]")
	}
	var c IssueCategory
	err = s.pool.QueryRow(ctx, `
		UPDATE issue_categories SET
			name=$2, name_local=$3, description=$4, department_slug=$5, icon=$6,
			default_severity=$7, display_order=$8, confidential=$9, fields=$10,
			active=$11, admin_modified=TRUE, updated_at=now()
		WHERE id=$1
		RETURNING id, slug, name, COALESCE(name_local,''), COALESCE(description,''),
			COALESCE(department_slug,''), COALESCE(icon,''), default_severity, display_order,
			confidential, active, admin_modified`,
		id, in.Name, in.NameLocal, in.Description, in.DepartmentSlug, in.Icon,
		in.DefaultSeverity, in.DisplayOrder, in.Confidential, fieldsJSON, in.Active,
	).Scan(&c.ID, &c.Slug, &c.Name, &c.NameLocal, &c.Description,
		&c.DepartmentSlug, &c.Icon, &c.DefaultSeverity, &c.DisplayOrder,
		&c.Confidential, &c.Active, &c.AdminModified)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("category not found")
		}
		return nil, err
	}
	c.Fields = in.Fields
	return &c, nil
}
