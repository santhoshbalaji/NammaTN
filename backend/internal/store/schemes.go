package store

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SchemeStore manages Tamil Nadu government welfare & development schemes.
// Each scheme is a named programme with a budget allocation, seeded from the
// annual Budget Citizen's Guide. All money values are in ₹ crore.
type SchemeStore struct {
	pool *pgxpool.Pool
}

func NewSchemeStore(pool *pgxpool.Pool) *SchemeStore { return &SchemeStore{pool: pool} }

// ---- Schema ------------------------------------------------------------------

func (s *SchemeStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schemes (
			id              SERIAL PRIMARY KEY,
			slug            TEXT NOT NULL,
			fiscal_year     TEXT NOT NULL,
			name            TEXT NOT NULL,
			department_slug TEXT NOT NULL,
			sector          TEXT NOT NULL,
			allocation      DOUBLE PRECISION NOT NULL DEFAULT 0,
			status          TEXT NOT NULL DEFAULT 'on-going',
			category        TEXT NOT NULL DEFAULT '',
			description     TEXT NOT NULL DEFAULT '',
			geography_scope TEXT NOT NULL DEFAULT 'statewide',
			district_slugs  TEXT[] NOT NULL DEFAULT '{}',
			amount_type     TEXT NOT NULL DEFAULT 'annual_allocation',
			amount_note     TEXT NOT NULL DEFAULT '',
			source_url      TEXT NOT NULL DEFAULT '',
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE UNIQUE INDEX IF NOT EXISTS idx_scheme_unique ON schemes (fiscal_year, slug);
		CREATE INDEX IF NOT EXISTS idx_scheme_year ON schemes (fiscal_year);
		ALTER TABLE schemes ADD COLUMN IF NOT EXISTS geography_scope TEXT NOT NULL DEFAULT 'statewide';
		ALTER TABLE schemes ADD COLUMN IF NOT EXISTS district_slugs TEXT[] NOT NULL DEFAULT '{}';
		ALTER TABLE schemes ADD COLUMN IF NOT EXISTS amount_type TEXT NOT NULL DEFAULT 'annual_allocation';
		ALTER TABLE schemes ADD COLUMN IF NOT EXISTS amount_note TEXT NOT NULL DEFAULT '';`)
	return err
}

// ---- Types -------------------------------------------------------------------

// Scheme is one government programme/scheme with its budget allocation.
type Scheme struct {
	ID             int      `json:"id"`
	Slug           string   `json:"slug"`
	FiscalYear     string   `json:"fiscalYear"`
	Name           string   `json:"name"`
	DepartmentSlug string   `json:"departmentSlug"`
	DepartmentName string   `json:"departmentName"`
	Sector         string   `json:"sector"`
	Allocation     float64  `json:"allocation"`
	Status         string   `json:"status"`
	Category       string   `json:"category"`
	Description    string   `json:"description"`
	GeographyScope string   `json:"geographyScope"`
	DistrictSlugs  []string `json:"districtSlugs"`
	AmountType     string   `json:"amountType"`
	AmountNote     string   `json:"amountNote,omitempty"`
	SourceURL      string   `json:"sourceUrl"`
}

// ---- Writes ------------------------------------------------------------------

// CreateScheme inserts a new scheme. The slug is derived from the name if not
// supplied. Returns a clear duplicate error when (fiscal_year, slug) already exists.
func (s *SchemeStore) CreateScheme(ctx context.Context, sc Scheme) (Scheme, error) {
	if strings.TrimSpace(sc.Slug) == "" {
		sc.Slug = toKebabCase(sc.Name)
	}
	// Ensure slug uniqueness within the FY by appending a counter when needed.
	base := sc.Slug
	for i := 2; ; i++ {
		var exists bool
		_ = s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM schemes WHERE fiscal_year=$1 AND slug=$2)`, sc.FiscalYear, sc.Slug).Scan(&exists)
		if !exists {
			break
		}
		if i > 99 {
			return Scheme{}, errors.New("could not generate a unique slug — try a different name")
		}
		sc.Slug = fmt.Sprintf("%s-%d", base, i)
	}

	var created Scheme
	err := s.pool.QueryRow(ctx, `
		INSERT INTO schemes
			(slug, fiscal_year, name, department_slug, sector, allocation, status, category, description,
			 geography_scope, district_slugs, amount_type, amount_note, source_url)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)
		RETURNING id, slug, fiscal_year, name, department_slug,
		          (SELECT COALESCE(d.name, $4) FROM departments d WHERE d.slug=$4 LIMIT 1),
		          sector, allocation, status, category, description,
		          geography_scope, district_slugs, amount_type, amount_note, source_url`,
		sc.Slug, sc.FiscalYear, sc.Name, sc.DepartmentSlug, sc.Sector,
		sc.Allocation, sc.Status, sc.Category, sc.Description,
		defaultSchemeGeography(sc.GeographyScope), defaultSchemeDistricts(sc.DistrictSlugs),
		defaultSchemeAmountType(sc.AmountType), sc.AmountNote, sc.SourceURL,
	).Scan(
		&created.ID, &created.Slug, &created.FiscalYear, &created.Name,
		&created.DepartmentSlug, &created.DepartmentName,
		&created.Sector, &created.Allocation, &created.Status,
		&created.Category, &created.Description, &created.GeographyScope,
		&created.DistrictSlugs, &created.AmountType, &created.AmountNote, &created.SourceURL,
	)
	if err != nil {
		return Scheme{}, err
	}
	return created, nil
}

// UpdateScheme updates the mutable fields of an existing scheme identified by
// (fiscalYear, slug). The slug itself is immutable — it is the stable key.
func (s *SchemeStore) UpdateScheme(ctx context.Context, fiscalYear, slug string, fields Scheme) (Scheme, error) {
	var updated Scheme
	err := s.pool.QueryRow(ctx, `
		UPDATE schemes SET
			name            = $3,
			department_slug = $4,
			sector          = $5,
			allocation      = $6,
			status          = $7,
			category        = $8,
			description     = $9,
			geography_scope = $10,
			district_slugs  = $11,
			amount_type     = $12,
			amount_note     = $13,
			source_url      = $14
		WHERE fiscal_year=$1 AND slug=$2
		RETURNING id, slug, fiscal_year, name, department_slug,
		          (SELECT COALESCE(d.name, department_slug) FROM departments d WHERE d.slug=department_slug LIMIT 1),
		          sector, allocation, status, category, description,
		          geography_scope, district_slugs, amount_type, amount_note, source_url`,
		fiscalYear, slug,
		fields.Name, fields.DepartmentSlug, fields.Sector,
		fields.Allocation, fields.Status, fields.Category,
		fields.Description, defaultSchemeGeography(fields.GeographyScope), defaultSchemeDistricts(fields.DistrictSlugs),
		defaultSchemeAmountType(fields.AmountType), fields.AmountNote, fields.SourceURL,
	).Scan(
		&updated.ID, &updated.Slug, &updated.FiscalYear, &updated.Name,
		&updated.DepartmentSlug, &updated.DepartmentName,
		&updated.Sector, &updated.Allocation, &updated.Status,
		&updated.Category, &updated.Description, &updated.GeographyScope,
		&updated.DistrictSlugs, &updated.AmountType, &updated.AmountNote, &updated.SourceURL,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Scheme{}, pgx.ErrNoRows
		}
		return Scheme{}, err
	}
	return updated, nil
}

func defaultSchemeGeography(value string) string {
	if strings.TrimSpace(value) == "" {
		return "statewide"
	}
	return value
}

func defaultSchemeAmountType(value string) string {
	if strings.TrimSpace(value) == "" {
		return "annual_allocation"
	}
	return value
}

func defaultSchemeDistricts(value []string) []string {
	if value == nil {
		return []string{}
	}
	return value
}

// DeleteScheme removes a scheme by (fiscalYear, slug). Returns pgx.ErrNoRows
// if no matching row exists.
func (s *SchemeStore) DeleteScheme(ctx context.Context, fiscalYear, slug string) error {
	tag, err := s.pool.Exec(ctx,
		`DELETE FROM schemes WHERE fiscal_year=$1 AND slug=$2`, fiscalYear, slug)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

// ---- Reads -------------------------------------------------------------------

// List returns all schemes for a fiscal year, optionally filtered by department.
// When fiscalYear is empty the latest year present is used. Results are ordered
// by allocation descending (largest schemes first).
func (s *SchemeStore) List(ctx context.Context, fiscalYear, departmentSlug string) ([]Scheme, error) {
	fy, err := s.resolveYear(ctx, fiscalYear)
	if err != nil {
		return nil, err
	}
	args := []any{fy}
	where := `WHERE s.fiscal_year = $1`
	if departmentSlug != "" {
		args = append(args, departmentSlug)
		where += ` AND s.department_slug = $2`
	}
	rows, err := s.pool.Query(ctx, `
		SELECT s.id, s.slug, s.fiscal_year, s.name, s.department_slug,
		       COALESCE(d.name, s.department_slug),
		       s.sector, s.allocation, s.status, s.category, s.description,
		       s.geography_scope, s.district_slugs, s.amount_type, s.amount_note, s.source_url
		FROM schemes s
		LEFT JOIN departments d ON d.slug = s.department_slug
		`+where+`
		ORDER BY s.allocation DESC`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Scheme{}
	for rows.Next() {
		var sc Scheme
		if err := rows.Scan(
			&sc.ID, &sc.Slug, &sc.FiscalYear, &sc.Name, &sc.DepartmentSlug,
			&sc.DepartmentName, &sc.Sector, &sc.Allocation,
			&sc.Status, &sc.Category, &sc.Description, &sc.GeographyScope,
			&sc.DistrictSlugs, &sc.AmountType, &sc.AmountNote, &sc.SourceURL,
		); err != nil {
			return nil, err
		}
		out = append(out, sc)
	}
	return out, rows.Err()
}

// Get returns one scheme by fiscal year + slug. Returns pgx.ErrNoRows when not found.
func (s *SchemeStore) Get(ctx context.Context, fiscalYear, slug string) (*Scheme, error) {
	fy, err := s.resolveYear(ctx, fiscalYear)
	if err != nil {
		return nil, err
	}
	var sc Scheme
	err = s.pool.QueryRow(ctx, `
		SELECT s.id, s.slug, s.fiscal_year, s.name, s.department_slug,
		       COALESCE(d.name, s.department_slug),
		       s.sector, s.allocation, s.status, s.category, s.description,
		       s.geography_scope, s.district_slugs, s.amount_type, s.amount_note, s.source_url
		FROM schemes s
		LEFT JOIN departments d ON d.slug = s.department_slug
		WHERE s.fiscal_year = $1 AND s.slug = $2`, fy, slug).Scan(
		&sc.ID, &sc.Slug, &sc.FiscalYear, &sc.Name, &sc.DepartmentSlug,
		&sc.DepartmentName, &sc.Sector, &sc.Allocation,
		&sc.Status, &sc.Category, &sc.Description, &sc.GeographyScope,
		&sc.DistrictSlugs, &sc.AmountType, &sc.AmountNote, &sc.SourceURL,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, pgx.ErrNoRows
		}
		return nil, err
	}
	return &sc, nil
}

// Years returns the distinct fiscal years that have scheme data, newest first.
func (s *SchemeStore) Years(ctx context.Context) ([]string, error) {
	rows, err := s.pool.Query(ctx, `SELECT DISTINCT fiscal_year FROM schemes ORDER BY 1 DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var y string
		if err := rows.Scan(&y); err != nil {
			return nil, err
		}
		out = append(out, y)
	}
	return out, rows.Err()
}

// resolveYear returns fiscalYear as-is when non-empty; otherwise queries the
// latest year present in the schemes table (falling back to "2026-27").
func (s *SchemeStore) resolveYear(ctx context.Context, fiscalYear string) (string, error) {
	if fy := strings.TrimSpace(fiscalYear); fy != "" {
		return fy, nil
	}
	var fy *string
	err := s.pool.QueryRow(ctx, `SELECT fiscal_year FROM schemes ORDER BY fiscal_year DESC LIMIT 1`).Scan(&fy)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "2026-27", nil
		}
		return "", err
	}
	if fy == nil {
		return "2026-27", nil
	}
	return *fy, nil
}

// ---- Seed --------------------------------------------------------------------

type schemeRow struct {
	name           string
	allocation     float64
	departmentSlug string
	sector         string
	status         string
	category       string
	description    string
	geographyScope string
	districtSlugs  []string
	amountType     string
	amountNote     string
}

func reviewedCitizenBudgetSchemeRow(row schemeRow) schemeRow {
	row.geographyScope = "source_not_published"
	row.districtSlugs = []string{}
	row.description = "Citizen Budget 2026-27 lists this programme among 35 major ongoing schemes. The table publishes the programme name and figure shown, but no administrative district breakdown."
	if row.name == "Assistance to Transport Undertakings" {
		row.description = "Citizen Budget 2026-27 lists free and concessional bus passes, diesel subsidy, Viability Gap Funding, share-capital assistance and loans under this figure; no administrative district breakdown is published."
	}
	return row
}

// Exact figures printed on Citizen Budget 2026-27 pages 20-23. Keeping this
// independent checksum beside the candidate catalogue makes source drift fail
// closed at startup instead of silently publishing a stale amount.
var citizenBudget2026SchemeAmounts = map[string]float64{
	"Perunthalaivar Kamarajar Breakfast Scheme":                    710,
	"Puratchi Thalaivar MGR Nutritious Meal Scheme":                2848,
	"Welfare Schemes for School Children":                          1605,
	"Pre-Matric Scholarship":                                       210,
	"Post-Matric Scholarship":                                      1085,
	"Fees for Students Admitted under 7.5% Preferential Allotment": 594,
	"Annal Ambedkar Overseas Higher Education Assistance Scheme":   131,
	"Providing Laptops to College Students":                        2000,
	"Grants to Universities":                                       1807,
	"Dr. Muthulakshmi Reddy Maternity Benefit Scheme":              1092,
	"Integrated Child Development Services Scheme":                 3700,
	"Magalir Urimai Thittam":                                       14414,
	"Social Security Pensions":                                     5475,
	"Free Distribution of Dhotis and Sarees":                       613,
	"Subsidies and Grants for Public Distribution System":          14019,
	"Assistance to Transport Undertakings":                         10108,
	"Welfare of Differently Abled":                                 609,
	"Welfare of Fisherfolk":                                        568,
	"Iyothee Thass Pandithar Habitation Development Scheme":        300,
	"Free Milch Cows to Women":                                     57,
	"National Health Mission":                                      3231,
	"Chief Minister's Comprehensive Health Insurance Scheme":       1647,
	"Supply of Medicine through TNMSC":                             572,
	"Comprehensive Water Resources Development Programme":          2070,
	"Desalination Plant at Perur (400 MLD)":                        1500,
	"Chennai Metro Rail Project - Phase II":                        3731,
	"Micro Irrigation Schemes":                                     1124,
	"Comprehensive Road Infrastructure Development Programme":      9300,
	"Chennai Peripheral Ring Road Project":                         3540,
	"Assistance to Power Utilities":                                22626,
	"Investment Promotion Incentive for Industries":                2500,
	"Assistance to MSME":                                           2021,
	"TN-SHORE Mangrove Afforestation":                              40,
	"Aandror Membattu Thittam":                                     250,
	"HR & CE Temple Renovation Amenities":                          418,
}

func (s *SchemeStore) EnsureSchemes(ctx context.Context) error {
	// Candidate descriptions are kept here for editorial continuity, but only
	// the exact allow-listed entries printed under "Allocations for major
	// on-going schemes" in the 2026-27 Citizen Budget are published below.
	rows := []schemeRow{
		{
			name: "Magalir Urimai Thittam", allocation: 14414,
			departmentSlug: "social-welfare", sector: "Social Welfare", status: "on-going", category: "welfare",
			description: "Monthly financial assistance of ₹1,000 to eligible women household heads across Tamil Nadu.",
		},
		{
			name: "Subsidies and Grants for Public Distribution System", allocation: 14019,
			departmentSlug: "cooperation-food", sector: "Food", status: "on-going", category: "subsidy",
			description: "State subsidy to deliver rice, dal and other essential commodities to ration-card holders at subsidised prices.",
		},
		{
			name: "Assistance to Power Utilities", allocation: 22626,
			departmentSlug: "energy", sector: "Energy", status: "on-going", category: "subsidy",
			description: "Budgetary support to TANGEDCO and allied power utilities covering operational losses and infrastructure costs.",
		},
		{
			name: "Assistance to Transport Undertakings", allocation: 10108,
			departmentSlug: "transport", sector: "Transport", status: "on-going", category: "subsidy",
			description: "Financial assistance to TNSTC and MTC to sustain public bus operations and fleet modernisation.",
		},
		{
			name: "Comprehensive Road Infrastructure Development Programme", allocation: 9300,
			departmentSlug: "highways", sector: "Highways", status: "on-going", category: "infrastructure",
			description: "State highway widening, strengthening and new road construction across Tamil Nadu.",
		},
		{
			name: "Chennai Metro Rail Project - Phase II", allocation: 3731,
			departmentSlug: "transport", sector: "Transport", status: "on-going", category: "infrastructure",
			description:    "Phase II of Chennai Metro Rail, listed as a major ongoing scheme in the 2026-27 Citizen Budget.",
			geographyScope: "named_district_reference", districtSlugs: []string{"chennai"},
		},
		{
			name: "Social Security Pensions", allocation: 5475,
			departmentSlug: "social-welfare", sector: "Social Welfare", status: "on-going", category: "welfare",
			description: "Monthly pensions to the elderly, widows and persons with disabilities under state social-security programmes.",
		},
		{
			name: "Integrated Child Development Services Scheme", allocation: 3700,
			departmentSlug: "social-welfare", sector: "Social Welfare", status: "on-going", category: "welfare",
			description: "Anganwadi-based nutrition, health and early-childhood care for children under 6 and pregnant/lactating mothers.",
		},
		{
			name: "Chennai Peripheral Ring Road Project", allocation: 3540,
			departmentSlug: "highways", sector: "Highways", status: "on-going", category: "infrastructure",
			description:    "New 135 km ring road around Chennai to decongest city traffic and link peripheral districts.",
			geographyScope: "named_district_reference", districtSlugs: []string{"chennai"},
		},
		{
			name: "National Health Mission", allocation: 3231,
			departmentSlug: "health", sector: "Health", status: "on-going", category: "health",
			description: "Centrally-assisted mission improving primary and secondary healthcare infrastructure across rural and urban Tamil Nadu.",
		},
		{
			name: "Puratchi Thalaivar MGR Nutritious Meal Scheme", allocation: 2848,
			departmentSlug: "school-education", sector: "Education", status: "on-going", category: "welfare",
			description: "Free mid-day meals to all government school children to improve nutrition and school attendance.",
		},
		{
			name: "Investment Promotion Incentive for Industries", allocation: 2500,
			departmentSlug: "industries", sector: "Industries", status: "on-going", category: "industry",
			description: "Capital subsidy, GST reimbursement and incentive packages to attract and retain large industrial investments.",
		},
		{
			name: "Mudalvarin Grama Salaigal Membattu Thittam (Rural Roads)", allocation: 2397,
			departmentSlug: "rural-development", sector: "Rural Development", status: "on-going", category: "infrastructure",
			description: "Paving and upgrading rural roads under the Chief Minister's Village Roads Improvement Scheme.",
		},
		{
			name: "Comprehensive Water Resources Development Programme", allocation: 2070,
			departmentSlug: "water-resources", sector: "Water", status: "on-going", category: "infrastructure",
			description: "Construction and repair of dams, canals and water-storage infrastructure for irrigation and drinking water.",
		},
		{
			name: "Providing Laptops to College Students", allocation: 2000,
			departmentSlug: "higher-education", sector: "Education", status: "on-going", category: "education",
			description: "Distribution of free laptops to first-year government college students to bridge the digital divide.",
		},
		{
			name: "Grants to Universities", allocation: 1807,
			departmentSlug: "higher-education", sector: "Education", status: "on-going", category: "education",
			description: "Annual grants to state universities for faculty salaries, research infrastructure and campus development.",
		},
		{
			name: "Chief Minister's Comprehensive Health Insurance Scheme", allocation: 1647,
			departmentSlug: "health", sector: "Health", status: "on-going", category: "health",
			description: "Cashless hospitalisation cover of up to ₹5 lakh per family per year at empanelled hospitals.",
		},
		{
			name: "Welfare Schemes for School Children", allocation: 1605,
			departmentSlug: "school-education", sector: "Education", status: "on-going", category: "education",
			description: "Uniforms, textbooks, footwear, bus passes and scholarships for government school students.",
		},
		{
			name: "Kalaignar Kanavu Illam (Housing)", allocation: 1500,
			departmentSlug: "housing-urban", sector: "Housing", status: "on-going", category: "housing",
			description: "Construction of affordable housing units for homeless and economically weaker families under the CM's housing scheme.",
		},
		{
			name: "Desalination Plant at Perur (400 MLD)", allocation: 1500,
			departmentSlug: "municipal-admin", sector: "Water", status: "on-going", category: "infrastructure",
			description:    "New 400 million-litres-per-day seawater desalination plant at Perur to augment Chennai's drinking water supply.",
			geographyScope: "named_district_reference", districtSlugs: []string{"chennai"},
		},
		{
			name: "Dr. Muthulakshmi Reddy Maternity Benefit Scheme", allocation: 1092,
			departmentSlug: "health", sector: "Health", status: "on-going", category: "welfare",
			description: "Nutritional and financial support to pregnant women and nursing mothers for safe delivery and infant health.",
		},
		{
			name: "Kalaignar Nagarpura Membattu Thittam", allocation: 1000,
			departmentSlug: "municipal-admin", sector: "Urban Development", status: "on-going", category: "infrastructure",
			description: "Urban infrastructure upgrades — roads, drains, parks and street lights — for towns across Tamil Nadu.",
		},
		{
			name: "Perunthalaivar Kamarasar College Development", allocation: 637,
			departmentSlug: "higher-education", sector: "Education", status: "on-going", category: "education",
			description: "Infrastructure improvement and laboratory upgrades for government arts and science colleges.",
		},
		{
			name: "Free Distribution of Dhotis and Sarees", allocation: 613,
			departmentSlug: "cooperation-food", sector: "Social Welfare", status: "on-going", category: "welfare",
			description: "Annual free distribution of dhotis and sarees to ration-card holders ahead of Pongal festival.",
		},
		{
			name: "Welfare of Differently Abled", allocation: 609,
			departmentSlug: "differently-abled", sector: "Social Welfare", status: "on-going", category: "welfare",
			description: "Assistive devices, special schools, scholarships and rehabilitation support for persons with disabilities.",
		},
		{
			name: "Welfare of Fisherfolk", allocation: 568,
			departmentSlug: "fisheries", sector: "Agriculture", status: "on-going", category: "welfare",
			description: "Subsidised boats, nets, accident insurance, savings fund and housing assistance for marine fishermen families.",
		},
		{
			name: "Fees for Students Admitted under 7.5% Preferential Allotment", allocation: 594,
			departmentSlug: "higher-education", sector: "Education", status: "on-going", category: "education",
			description: "Fee reimbursement for government school students admitted to professional colleges under the 7.5% reservation.",
		},
		{
			name: "Supply of Medicine through TNMSC", allocation: 572,
			departmentSlug: "health", sector: "Health", status: "on-going", category: "health",
			description: "Centralised procurement and free supply of medicines, diagnostics and equipment to government hospitals via TNMSC.",
		},
		{
			name: "Pudhumai Penn Thittam (Girls' Stipend)", allocation: 512,
			departmentSlug: "higher-education", sector: "Education", status: "on-going", category: "education",
			description: "Monthly ₹1,000 stipend for girls from government schools who pursue higher education.",
		},
		{
			name: "Perunthalaivar Kamarajar Breakfast Scheme", allocation: 710,
			departmentSlug: "school-education", sector: "Education", status: "on-going", category: "welfare",
			description: "Free nutritious breakfast for government primary school children to improve attendance and cognitive development.",
		},
		{
			name: "Singara Chennai 2.0", allocation: 500,
			departmentSlug: "municipal-admin", sector: "Urban Development", status: "on-going", category: "infrastructure",
			description: "Beautification and infrastructure renewal of public spaces, parks and streetscapes across Chennai.",
		},
		{
			name: "Anaithu Grama Anna Marumalarchi Thittam-II", allocation: 500,
			departmentSlug: "rural-development", sector: "Rural Development", status: "on-going", category: "infrastructure",
			description: "Village-level infrastructure — community halls, burial grounds, drains and water supply — for all gram panchayats.",
		},
		{
			name: "Tamizh Pudhalvan Thittam (Boys' Stipend)", allocation: 492,
			departmentSlug: "higher-education", sector: "Education", status: "on-going", category: "education",
			description: "Monthly ₹1,000 stipend for boys from government schools who pursue higher education.",
		},
		{
			name: "Perasiriyar Anbazhaganar School Development", allocation: 384,
			departmentSlug: "school-education", sector: "Education", status: "on-going", category: "education",
			description: "Classroom construction, smart classrooms and laboratory upgrades for government higher secondary schools.",
		},
		{
			name: "Iyothee Thass Pandithar Habitation Development Scheme", allocation: 300,
			departmentSlug: "adi-dravidar", sector: "Social Welfare", status: "on-going", category: "welfare",
			description: "Basic amenities — roads, drains, streetlights and water supply — in Adi Dravidar and tribal habitations.",
		},
		{
			name: "Museums Development", allocation: 285,
			departmentSlug: "tourism-culture", sector: "Tourism", status: "on-going", category: "infrastructure",
			description: "Renovation, digitisation and expansion of state government museums and heritage galleries.",
		},
		{
			name: "Tholkudi (Archaeology)", allocation: 255,
			departmentSlug: "tamil-development", sector: "Education", status: "on-going", category: "education",
			description: "Archaeological excavations, conservation of ancient Tamil sites and documentation of heritage artefacts.",
		},
		{
			name: "Retrofitting Combined Water Supply Schemes", allocation: 255,
			departmentSlug: "municipal-admin", sector: "Water", status: "on-going", category: "infrastructure",
			description: "Renovation and capacity upgrades to ageing combined drinking water supply schemes serving rural towns.",
		},
		{
			name: "Women Entrepreneurs Development", allocation: 225,
			departmentSlug: "social-welfare", sector: "Social Welfare", status: "on-going", category: "welfare",
			description: "Training, subsidised loans and market linkages to help women start and grow micro-enterprises.",
		},
		{
			name: "Kalaignarin All Village Integrated Agriculture Development", allocation: 175,
			departmentSlug: "agriculture", sector: "Agriculture", status: "on-going", category: "agriculture",
			description: "Soil health cards, farm mechanisation, crop insurance and irrigation support for smallholder farmers.",
		},
		{
			name: "Innuyir Kappom - Nammai Kakkum 48 Thittam", allocation: 175,
			departmentSlug: "health", sector: "Health", status: "on-going", category: "health",
			description: "48-hour emergency response strengthening via upgraded trauma care, ambulances and first-responder training.",
		},
		{
			name: "Annal Ambedkar Business Champions Scheme (AABCS)", allocation: 170,
			departmentSlug: "adi-dravidar", sector: "Social Welfare", status: "on-going", category: "welfare",
			description: "Capital subsidy and mentoring for Scheduled Caste entrepreneurs to set up and scale businesses.",
		},
		{
			name: "TN Semiconductor Mission 2030", allocation: 100,
			departmentSlug: "industries", sector: "Industries", status: "new", category: "industry",
			description: "State initiative to attract semiconductor design and manufacturing investments and build an electronics ecosystem.",
		},
		{
			name: "Naan Mudhalvan", allocation: 100,
			departmentSlug: "higher-education", sector: "Education", status: "on-going", category: "education",
			description: "Skill-development and employability training for college students aligned with industry demands.",
		},
		{
			name: "Mamallan Reservoir", allocation: 100,
			departmentSlug: "water-resources", sector: "Water", status: "new", category: "infrastructure",
			description: "New reservoir project to store surplus monsoon water for irrigation and drinking water needs.",
		},
		{
			name: "CM-ARISE", allocation: 75,
			departmentSlug: "industries", sector: "Industries", status: "new", category: "industry",
			description: "Accelerated R&D and innovation support for startups and MSMEs via state-funded incubation and grants.",
		},
		{
			name: "Micro Cluster Development", allocation: 70,
			departmentSlug: "msme", sector: "Industries", status: "on-going", category: "industry",
			description: "Shared infrastructure, tooling and common-facility centres for artisan and micro-enterprise clusters.",
		},
		{
			name: "Annal Ambedkar Overseas Higher Education Assistance Scheme", allocation: 131,
			departmentSlug: "adi-dravidar", sector: "Social Welfare", status: "on-going", category: "education",
			description: "Full scholarships for Scheduled Caste students to pursue postgraduate and doctoral programmes abroad.",
			amountType:  "estimated_cost", amountNote: "Estimated cost",
		},
		{
			name: "Pre-Matric Scholarship", allocation: 210,
			departmentSlug: "adi-dravidar", sector: "Social Justice", status: "on-going", category: "education",
			description: "Pre-matric scholarship support listed in the 2026-27 Citizen Budget.",
		},
		{
			name: "Post-Matric Scholarship", allocation: 1085,
			departmentSlug: "adi-dravidar", sector: "Social Justice", status: "on-going", category: "education",
			description: "Post-matric scholarship support listed in the 2026-27 Citizen Budget.",
		},
		{
			name: "Free Milch Cows to Women", allocation: 57,
			departmentSlug: "animal-husbandry", sector: "Animal Husbandry", status: "on-going", category: "welfare",
			description: "Provision of milch cows to women, listed as a major ongoing scheme in the 2026-27 Citizen Budget.",
		},
		{
			name: "Micro Irrigation Schemes", allocation: 1124,
			departmentSlug: "agriculture", sector: "Agriculture", status: "on-going", category: "agriculture",
			description: "Micro-irrigation support listed as a major ongoing scheme in the 2026-27 Citizen Budget.",
		},
		{
			name: "Assistance to MSME", allocation: 2021,
			departmentSlug: "msme", sector: "Industries and MSME", status: "on-going", category: "industry",
			description: "Assistance to micro, small and medium enterprises listed in the 2026-27 Citizen Budget.",
		},
		{
			name: "TN-SHORE Mangrove Afforestation", allocation: 40,
			departmentSlug: "environment-forests", sector: "Environment", status: "on-going", category: "environment",
			description: "Mangrove afforestation under TN-SHORE, listed in the 2026-27 Citizen Budget.",
		},
		{
			name: "Aandror Membattu Thittam", allocation: 250,
			departmentSlug: "adi-dravidar", sector: "Social Justice", status: "on-going", category: "welfare",
			description: "Aandror Membattu Thittam, listed as a major ongoing scheme in the 2026-27 Citizen Budget.",
		},
		{
			name: "HR & CE Temple Renovation Amenities", allocation: 418,
			departmentSlug: "hr-ce", sector: "Religious Endowments", status: "on-going", category: "infrastructure",
			description: "Temple renovation amenities reported in the 2026-27 Citizen Budget.",
			amountType:  "total_cost", amountNote: "Total cost",
		},
	}

	officialNames := map[string]struct{}{
		"Perunthalaivar Kamarajar Breakfast Scheme":                    {},
		"Puratchi Thalaivar MGR Nutritious Meal Scheme":                {},
		"Welfare Schemes for School Children":                          {},
		"Pre-Matric Scholarship":                                       {},
		"Post-Matric Scholarship":                                      {},
		"Fees for Students Admitted under 7.5% Preferential Allotment": {},
		"Annal Ambedkar Overseas Higher Education Assistance Scheme":   {},
		"Providing Laptops to College Students":                        {},
		"Grants to Universities":                                       {},
		"Dr. Muthulakshmi Reddy Maternity Benefit Scheme":              {},
		"Integrated Child Development Services Scheme":                 {},
		"Magalir Urimai Thittam":                                       {},
		"Social Security Pensions":                                     {},
		"Free Distribution of Dhotis and Sarees":                       {},
		"Subsidies and Grants for Public Distribution System":          {},
		"Assistance to Transport Undertakings":                         {},
		"Welfare of Differently Abled":                                 {},
		"Welfare of Fisherfolk":                                        {},
		"Iyothee Thass Pandithar Habitation Development Scheme":        {},
		"Free Milch Cows to Women":                                     {},
		"National Health Mission":                                      {},
		"Chief Minister's Comprehensive Health Insurance Scheme":       {},
		"Supply of Medicine through TNMSC":                             {},
		"Comprehensive Water Resources Development Programme":          {},
		"Desalination Plant at Perur (400 MLD)":                        {},
		"Chennai Metro Rail Project - Phase II":                        {},
		"Micro Irrigation Schemes":                                     {},
		"Comprehensive Road Infrastructure Development Programme":      {},
		"Chennai Peripheral Ring Road Project":                         {},
		"Assistance to Power Utilities":                                {},
		"Investment Promotion Incentive for Industries":                {},
		"Assistance to MSME":                                           {},
		"TN-SHORE Mangrove Afforestation":                              {},
		"Aandror Membattu Thittam":                                     {},
		"HR & CE Temple Renovation Amenities":                          {},
	}

	officialRows := make([]schemeRow, 0, len(officialNames))
	officialSlugs := make([]string, 0, len(officialNames))
	for _, row := range rows {
		if _, ok := officialNames[row.name]; !ok {
			continue
		}
		row = reviewedCitizenBudgetSchemeRow(row)
		expectedAmount, ok := citizenBudget2026SchemeAmounts[row.name]
		if !ok || row.allocation != expectedAmount {
			return fmt.Errorf("2026-27 Citizen Budget amount mismatch for %q: got %.2f, want %.2f", row.name, row.allocation, expectedAmount)
		}
		officialRows = append(officialRows, row)
		officialSlugs = append(officialSlugs, toKebabCase(row.name))
	}
	if len(officialRows) != len(officialNames) || len(officialNames) != len(citizenBudget2026SchemeAmounts) {
		return fmt.Errorf("2026-27 Citizen Budget scheme seed mismatch: got %d reviewed rows, want %d", len(officialRows), len(officialNames))
	}

	const legacySourceLabel = "Tamil Nadu Budget 2026-27 (Citizen's Guide)"
	// A prior seed copied 2026-27 values into 2025-26. Remove only those
	// generated rows; separately sourced or staff-authored records are retained.
	if _, err := s.pool.Exec(ctx, `
		DELETE FROM schemes
		WHERE fiscal_year = '2025-26' AND source_url = $1`, legacySourceLabel); err != nil {
		return err
	}
	// Remove generated 2026-27 candidates no longer supported by the Citizen
	// Budget's major-scheme pages, including rows whose official name changed.
	if _, err := s.pool.Exec(ctx, `
		DELETE FROM schemes
		WHERE fiscal_year = $1
		  AND source_url IN ($2, $3)
		  AND NOT (slug = ANY($4::text[]))`,
		transparencyFY, citizenBudgetURL, legacySourceLabel, officialSlugs); err != nil {
		return err
	}

	for _, r := range officialRows {
		slug := toKebabCase(r.name)
		if _, err := s.pool.Exec(ctx, `
			INSERT INTO schemes (
				slug, fiscal_year, name, department_slug, sector, allocation, status, category, description,
				geography_scope, district_slugs, amount_type, amount_note, source_url
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
			ON CONFLICT (fiscal_year, slug) DO UPDATE SET
				name            = EXCLUDED.name,
				department_slug = EXCLUDED.department_slug,
				sector          = EXCLUDED.sector,
				allocation      = EXCLUDED.allocation,
				status          = EXCLUDED.status,
				category        = EXCLUDED.category,
				description     = EXCLUDED.description,
				geography_scope = EXCLUDED.geography_scope,
				district_slugs  = EXCLUDED.district_slugs,
				amount_type     = EXCLUDED.amount_type,
				amount_note     = EXCLUDED.amount_note,
				source_url      = EXCLUDED.source_url`,
			slug, transparencyFY, r.name, r.departmentSlug, r.sector, r.allocation,
			r.status, r.category, r.description, defaultSchemeGeography(r.geographyScope),
			defaultSchemeDistricts(r.districtSlugs), defaultSchemeAmountType(r.amountType), r.amountNote, citizenBudgetURL,
		); err != nil {
			return err
		}
	}
	return nil
}

// toKebabCase converts a scheme name to a URL-safe slug (lower-case, hyphens).
func toKebabCase(s string) string {
	s = strings.ToLower(s)
	var b strings.Builder
	prevWasHyphen := false
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			b.WriteRune(r)
			prevWasHyphen = false
		default:
			if !prevWasHyphen {
				b.WriteByte('-')
				prevWasHyphen = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}
