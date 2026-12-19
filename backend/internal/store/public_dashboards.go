package store

import (
	"context"
	"strings"
	"time"
	"unicode"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"nammatn/backend/internal/deptdata"
)

// PublicDashboardMinCell is the smallest breakdown cell exposed on a public
// dashboard. Headline totals remain visible, but small category/geography cells
// are suppressed so a thin dataset cannot single out a sensitive report.
const PublicDashboardMinCell = 5

// PublicDashboardStore builds deliberately narrow, aggregate-only public
// projections. It is separate from the representative and department portal
// stores so making a dashboard public never weakens an operational API guard.
type PublicDashboardStore struct {
	pool *pgxpool.Pool
}

func NewPublicDashboardStore(pool *pgxpool.Pool) *PublicDashboardStore {
	return &PublicDashboardStore{pool: pool}
}

type PublicDashboardCounts struct {
	Total      int `json:"total"`
	Open       int `json:"open"`
	Verified   int `json:"verified"`
	FixPending int `json:"fixPending"`
	Resolved   int `json:"resolved"`
	Disputed   int `json:"disputed"`
}

type PublicTrendPoint struct {
	Month    string `json:"month"`
	Reported int    `json:"reported"`
	Resolved int    `json:"resolved"`
}

type PublicBreakdownRow struct {
	Slug      string `json:"slug"`
	Name      string `json:"name"`
	NameLocal string `json:"nameLocal,omitempty"`
	Total     int    `json:"total"`
	Open      int    `json:"open"`
}

type PublicAssemblyRow struct {
	ID           int                   `json:"id"`
	ACNumber     int                   `json:"acNumber"`
	Slug         string                `json:"slug"`
	Name         string                `json:"name"`
	NameLocal    string                `json:"nameLocal,omitempty"`
	District     string                `json:"district,omitempty"`
	Reservation  string                `json:"reservation,omitempty"`
	MLAName      string                `json:"mlaName,omitempty"`
	MLAParty     string                `json:"mlaParty,omitempty"`
	MLASource    string                `json:"mlaSource,omitempty"`
	MLAPhotoURL  string                `json:"mlaPhotoUrl,omitempty"`
	PublicIssues PublicDashboardCounts `json:"publicIssues"`
}

type PublicDepartmentRow struct {
	Slug         string                `json:"slug"`
	Name         string                `json:"name"`
	NameLocal    string                `json:"nameLocal,omitempty"`
	ShortName    string                `json:"shortName,omitempty"`
	Category     string                `json:"category,omitempty"`
	Description  string                `json:"description,omitempty"`
	Headquarters string                `json:"headquarters,omitempty"`
	Website      string                `json:"website,omitempty"`
	SourceURL    string                `json:"sourceUrl,omitempty"`
	PublicIssues PublicDashboardCounts `json:"publicIssues"`
}

type PublicMinisterDepartment struct {
	Slug         string                `json:"slug"`
	Name         string                `json:"name"`
	NameLocal    string                `json:"nameLocal,omitempty"`
	ShortName    string                `json:"shortName,omitempty"`
	Category     string                `json:"category,omitempty"`
	PublicIssues PublicDashboardCounts `json:"publicIssues"`
}

type PublicMinisterRow struct {
	ID             int                        `json:"id"`
	Slug           string                     `json:"slug"`
	Name           string                     `json:"name"`
	NameLocal      string                     `json:"nameLocal,omitempty"`
	Position       string                     `json:"position"`
	Ministry       string                     `json:"ministry"`
	Party          string                     `json:"party,omitempty"`
	Constituency   string                     `json:"constituency,omitempty"`
	PhotoURL       string                     `json:"photoUrl,omitempty"`
	AssemblySlug   string                     `json:"assemblySlug,omitempty"`
	AssemblyNumber int                        `json:"assemblyNumber,omitempty"`
	AssemblyName   string                     `json:"assemblyName,omitempty"`
	SourceURL      string                     `json:"sourceUrl,omitempty"`
	Departments    []PublicMinisterDepartment `json:"departments"`
	PublicIssues   PublicDashboardCounts      `json:"publicIssues"`
}

type PublicAssemblyDashboard struct {
	Assembly    PublicAssemblyRow    `json:"assembly"`
	Trend       []PublicTrendPoint   `json:"trend"`
	Categories  []PublicBreakdownRow `json:"categories"`
	Departments []PublicBreakdownRow `json:"departments"`
	DataAsOf    time.Time            `json:"dataAsOf"`
	MinimumCell int                  `json:"minimumCell"`
	Methodology string               `json:"methodology"`
}

type PublicDepartmentDashboard struct {
	Department  PublicDepartmentRow  `json:"department"`
	Trend       []PublicTrendPoint   `json:"trend"`
	Categories  []PublicBreakdownRow `json:"categories"`
	Districts   []PublicBreakdownRow `json:"districts"`
	DataAsOf    time.Time            `json:"dataAsOf"`
	MinimumCell int                  `json:"minimumCell"`
	Methodology string               `json:"methodology"`
}

type PublicMinisterDashboard struct {
	Minister    PublicMinisterRow    `json:"minister"`
	Trend       []PublicTrendPoint   `json:"trend"`
	Categories  []PublicBreakdownRow `json:"categories"`
	Districts   []PublicBreakdownRow `json:"districts"`
	DataAsOf    time.Time            `json:"dataAsOf"`
	MinimumCell int                  `json:"minimumCell"`
	Methodology string               `json:"methodology"`
}

const publicDashboardMethodology = "Counts include only reports published on NammaTN. Resolved means the community verified a reported fix; it does not mean a government department confirmed resolution. Confidential categories are excluded from breakdowns, and cells below the minimum size are suppressed."

const publicMinisterMethodology = "Counts include only reports published on NammaTN and classified to a department listed under this Minister's portfolios in the public government directory. Classification does not mean the Minister received, acknowledged or acted on a report. A shared department can appear under more than one Minister. Resolved means the community verified a reported fix; confidential categories are excluded from breakdowns, and cells below the minimum size are suppressed."

const publicMinisterSource = "https://en.wikipedia.org/wiki/Tamil_Nadu_Council_of_Ministers"

func (s *PublicDashboardStore) ListAssemblies(ctx context.Context) ([]PublicAssemblyRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT ac.id, COALESCE(ac.ac_number,0), COALESCE(ac.slug,''), ac.name,
		       COALESCE(ac.name_local,''), COALESCE(d.name,''), COALESCE(ac.reservation,''),
		       COALESCE(ac.mla_name,''), COALESCE(ac.mla_party,''), COALESCE(ac.mla_source,''),
		       COALESCE(ac.mla_photo_url,''),
		       COUNT(i.id),
		       COUNT(i.id) FILTER (WHERE i.fix_status IS DISTINCT FROM 'verified'),
		       COUNT(i.id) FILTER (WHERE i.report_status = 'verified' AND i.fix_status = 'none'),
		       COUNT(i.id) FILTER (WHERE i.fix_status = 'pending'),
		       COUNT(i.id) FILTER (WHERE i.fix_status = 'verified'),
		       COUNT(i.id) FILTER (WHERE i.report_status = 'disputed' OR i.fix_status = 'disputed')
		FROM assembly_constituencies ac
		LEFT JOIN districts d ON d.id = ac.district_id
		LEFT JOIN issues i ON i.ac_id = ac.id AND i.is_public
        WHERE COALESCE(ac.slug,'') <> '' AND ac.ac_number BETWEEN 1 AND 234
		GROUP BY ac.id, ac.ac_number, ac.slug, ac.name, ac.name_local, d.name, ac.reservation,
		         ac.mla_name, ac.mla_party, ac.mla_source, ac.mla_photo_url
		ORDER BY ac.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PublicAssemblyRow{}
	for rows.Next() {
		var r PublicAssemblyRow
		if err := rows.Scan(&r.ID, &r.ACNumber, &r.Slug, &r.Name, &r.NameLocal, &r.District,
			&r.Reservation, &r.MLAName, &r.MLAParty, &r.MLASource, &r.MLAPhotoURL,
			&r.PublicIssues.Total, &r.PublicIssues.Open, &r.PublicIssues.Verified,
			&r.PublicIssues.FixPending, &r.PublicIssues.Resolved, &r.PublicIssues.Disputed); err != nil {
			return nil, err
		}
		r.MLASource = publicMLASourceURL(r.MLASource)
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *PublicDashboardStore) Assembly(ctx context.Context, slug string) (*PublicAssemblyDashboard, error) {
	out := &PublicAssemblyDashboard{
		Trend: []PublicTrendPoint{}, Categories: []PublicBreakdownRow{}, Departments: []PublicBreakdownRow{},
		DataAsOf: time.Now().UTC(), MinimumCell: PublicDashboardMinCell, Methodology: publicDashboardMethodology,
	}
	if err := s.pool.QueryRow(ctx, `
		SELECT ac.id, COALESCE(ac.ac_number,0), COALESCE(ac.slug,''), ac.name,
		       COALESCE(ac.name_local,''), COALESCE(d.name,''), COALESCE(ac.reservation,''),
		       COALESCE(ac.mla_name,''), COALESCE(ac.mla_party,''), COALESCE(ac.mla_source,''),
		       COALESCE(ac.mla_photo_url,'')
		FROM assembly_constituencies ac LEFT JOIN districts d ON d.id = ac.district_id
		WHERE ac.slug = $1 AND ac.ac_number BETWEEN 1 AND 234`, slug).Scan(
		&out.Assembly.ID, &out.Assembly.ACNumber, &out.Assembly.Slug, &out.Assembly.Name,
		&out.Assembly.NameLocal, &out.Assembly.District, &out.Assembly.Reservation,
		&out.Assembly.MLAName, &out.Assembly.MLAParty, &out.Assembly.MLASource,
		&out.Assembly.MLAPhotoURL); err != nil {
		return nil, err
	}
	out.Assembly.MLASource = publicMLASourceURL(out.Assembly.MLASource)
	if err := s.loadCounts(ctx, "i.ac_id = $1", []any{out.Assembly.ID}, &out.Assembly.PublicIssues); err != nil {
		return nil, err
	}
	var err error
	if out.Trend, err = s.loadTrend(ctx, "i.ac_id = $1", []any{out.Assembly.ID}); err != nil {
		return nil, err
	}
	if out.Categories, err = s.loadBreakdown(ctx, `
		SELECT COALESCE(c.slug,''), COALESCE(c.name,'Uncategorised'), COALESCE(c.name_local,''),
		       COUNT(*), COUNT(*) FILTER (WHERE i.fix_status IS DISTINCT FROM 'verified')
		FROM issues i LEFT JOIN issue_categories c ON c.id = i.category_id
		WHERE i.is_public AND i.ac_id = $1 AND NOT COALESCE(c.confidential,false)
		GROUP BY c.slug, c.name, c.name_local HAVING COUNT(*) >= $2
		ORDER BY COUNT(*) DESC LIMIT 12`, out.Assembly.ID, PublicDashboardMinCell); err != nil {
		return nil, err
	}
	if out.Departments, err = s.loadBreakdown(ctx, `
		SELECT COALESCE(NULLIF(i.department_slug,''),'unrouted'),
		       COALESCE(d.name,'Not yet routed'), '', COUNT(*),
		       COUNT(*) FILTER (WHERE i.fix_status IS DISTINCT FROM 'verified')
		FROM issues i
		LEFT JOIN departments d ON d.slug = i.department_slug
		LEFT JOIN issue_categories c ON c.id = i.category_id
		WHERE i.is_public AND i.ac_id = $1 AND NOT COALESCE(c.confidential,false)
		GROUP BY 1,2 HAVING COUNT(*) >= $2
		ORDER BY COUNT(*) DESC LIMIT 12`, out.Assembly.ID, PublicDashboardMinCell); err != nil {
		return nil, err
	}
	return out, nil
}

func publicMLASourceURL(source string) string {
	source = strings.TrimSpace(source)
	switch source {
	case "tvkvijay.com":
		return "https://tvkvijay.com/en/election-candidates/tamilnadu"
	case "Tamil Nadu Council of Ministers", "government_sync":
		return "https://en.wikipedia.org/wiki/Tamil_Nadu_Council_of_Ministers"
	case "Wikipedia: Tamil Nadu Legislative Assembly":
		return "https://en.wikipedia.org/wiki/Tamil_Nadu_Legislative_Assembly"
	default:
		if strings.HasPrefix(source, "https://") || strings.HasPrefix(source, "http://") {
			return source
		}
		return ""
	}
}

func (s *PublicDashboardStore) ListDepartments(ctx context.Context) ([]PublicDepartmentRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT d.slug, d.name, d.name_local, COALESCE(d.short_name,''), COALESCE(d.category,''),
		       COALESCE(d.description,''), COALESCE(d.headquarters,''), COALESCE(d.website,''),
		       COALESCE(d.source_url,''), COUNT(i.id),
		       COUNT(i.id) FILTER (WHERE i.fix_status IS DISTINCT FROM 'verified'),
		       COUNT(i.id) FILTER (WHERE i.report_status = 'verified' AND i.fix_status = 'none'),
		       COUNT(i.id) FILTER (WHERE i.fix_status = 'pending'),
		       COUNT(i.id) FILTER (WHERE i.fix_status = 'verified'),
		       COUNT(i.id) FILTER (WHERE i.report_status = 'disputed' OR i.fix_status = 'disputed')
		FROM departments d LEFT JOIN issues i ON i.department_slug = d.slug AND i.is_public
		GROUP BY d.id, d.slug, d.name, d.name_local, d.short_name, d.category, d.description,
		         d.headquarters, d.website, d.source_url, d.display_order
		ORDER BY d.display_order, d.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PublicDepartmentRow{}
	for rows.Next() {
		var r PublicDepartmentRow
		if err := rows.Scan(&r.Slug, &r.Name, &r.NameLocal, &r.ShortName, &r.Category, &r.Description,
			&r.Headquarters, &r.Website, &r.SourceURL, &r.PublicIssues.Total, &r.PublicIssues.Open,
			&r.PublicIssues.Verified, &r.PublicIssues.FixPending, &r.PublicIssues.Resolved,
			&r.PublicIssues.Disputed); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *PublicDashboardStore) Department(ctx context.Context, slug string) (*PublicDepartmentDashboard, error) {
	out := &PublicDepartmentDashboard{
		Trend: []PublicTrendPoint{}, Categories: []PublicBreakdownRow{}, Districts: []PublicBreakdownRow{},
		DataAsOf: time.Now().UTC(), MinimumCell: PublicDashboardMinCell, Methodology: publicDashboardMethodology,
	}
	if err := s.pool.QueryRow(ctx, `
		SELECT d.slug, d.name, d.name_local, COALESCE(d.short_name,''), COALESCE(d.category,''),
		       COALESCE(d.description,''), COALESCE(d.headquarters,''), COALESCE(d.website,''),
		       COALESCE(d.source_url,'') FROM departments d WHERE d.slug = $1`, slug).Scan(
		&out.Department.Slug, &out.Department.Name, &out.Department.NameLocal, &out.Department.ShortName, &out.Department.Category,
		&out.Department.Description, &out.Department.Headquarters, &out.Department.Website,
		&out.Department.SourceURL); err != nil {
		return nil, err
	}
	if err := s.loadCounts(ctx, "i.department_slug = $1", []any{slug}, &out.Department.PublicIssues); err != nil {
		return nil, err
	}
	var err error
	if out.Trend, err = s.loadTrend(ctx, "i.department_slug = $1", []any{slug}); err != nil {
		return nil, err
	}
	if out.Categories, err = s.loadBreakdown(ctx, `
		SELECT COALESCE(c.slug,''), COALESCE(c.name,'Uncategorised'), COALESCE(c.name_local,''),
		       COUNT(*), COUNT(*) FILTER (WHERE i.fix_status IS DISTINCT FROM 'verified')
		FROM issues i LEFT JOIN issue_categories c ON c.id = i.category_id
		WHERE i.is_public AND i.department_slug = $1 AND NOT COALESCE(c.confidential,false)
		GROUP BY c.slug, c.name, c.name_local HAVING COUNT(*) >= $2
		ORDER BY COUNT(*) DESC LIMIT 12`, slug, PublicDashboardMinCell); err != nil {
		return nil, err
	}
	if out.Districts, err = s.loadBreakdown(ctx, `
		SELECT COALESCE(`+slugExpr+`,''), COALESCE(d.name,'Location unavailable'), '', COUNT(*),
		       COUNT(*) FILTER (WHERE i.fix_status IS DISTINCT FROM 'verified')
		FROM issues i LEFT JOIN districts d ON d.id = i.district_id
		LEFT JOIN issue_categories c ON c.id = i.category_id
		WHERE i.is_public AND i.department_slug = $1 AND NOT COALESCE(c.confidential,false)
		GROUP BY 1,2 HAVING COUNT(*) >= $2
		ORDER BY COUNT(*) DESC LIMIT 12`, slug, PublicDashboardMinCell); err != nil {
		return nil, err
	}
	return out, nil
}

// ListMinisters returns a deliberately narrow public projection of the Council
// of Ministers. Portfolio ownership comes from the canonical department seed,
// not free-text inference, and the issue totals are the sum of those department
// projections. This keeps an unmapped portfolio visibly unmapped instead of
// guessing which reports belong to it.
func (s *PublicDashboardStore) ListMinisters(ctx context.Context) ([]PublicMinisterRow, error) {
	departments, err := s.ListDepartments(ctx)
	if err != nil {
		return nil, err
	}
	departmentBySlug := make(map[string]PublicDepartmentRow, len(departments))
	for _, department := range departments {
		departmentBySlug[department.Slug] = department
	}

	rows, err := s.pool.Query(ctx, `
		SELECT go.id, go.name, COALESCE(go.name_local,''), go.position, go.ministry,
		       COALESCE(go.party,''), COALESCE(go.constituency,''), COALESCE(go.photo_url,''),
		       COALESCE(ac.slug,''), COALESCE(ac.ac_number,0), COALESCE(ac.name,'')
		FROM government_officials go
		LEFT JOIN assembly_constituencies ac ON ac.id = go.ac_id
		ORDER BY go.sort_order, go.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []PublicMinisterRow{}
	for rows.Next() {
		var minister PublicMinisterRow
		if err := rows.Scan(&minister.ID, &minister.Name, &minister.NameLocal, &minister.Position,
			&minister.Ministry, &minister.Party, &minister.Constituency, &minister.PhotoURL,
			&minister.AssemblySlug, &minister.AssemblyNumber, &minister.AssemblyName); err != nil {
			return nil, err
		}
		minister.Slug = publicMinisterSlug(minister.Name)
		minister.SourceURL = publicMinisterSource
		minister.Departments = []PublicMinisterDepartment{}
		for _, slug := range publicMinisterDepartmentSlugs(minister.Name) {
			department, ok := departmentBySlug[slug]
			if !ok {
				continue
			}
			minister.Departments = append(minister.Departments, PublicMinisterDepartment{
				Slug: department.Slug, Name: department.Name, NameLocal: department.NameLocal, ShortName: department.ShortName,
				Category: department.Category, PublicIssues: department.PublicIssues,
			})
			addPublicDashboardCounts(&minister.PublicIssues, department.PublicIssues)
		}
		out = append(out, minister)
	}
	return out, rows.Err()
}

func (s *PublicDashboardStore) Minister(ctx context.Context, slug string) (*PublicMinisterDashboard, error) {
	ministers, err := s.ListMinisters(ctx)
	if err != nil {
		return nil, err
	}
	var minister *PublicMinisterRow
	for i := range ministers {
		if ministers[i].Slug == slug {
			minister = &ministers[i]
			break
		}
	}
	if minister == nil {
		return nil, pgx.ErrNoRows
	}

	out := &PublicMinisterDashboard{
		Minister: *minister, Trend: []PublicTrendPoint{}, Categories: []PublicBreakdownRow{},
		Districts: []PublicBreakdownRow{}, DataAsOf: time.Now().UTC(),
		MinimumCell: PublicDashboardMinCell, Methodology: publicMinisterMethodology,
	}
	departmentSlugs := make([]string, 0, len(minister.Departments))
	for _, department := range minister.Departments {
		departmentSlugs = append(departmentSlugs, department.Slug)
	}
	if out.Trend, err = s.loadTrend(ctx, "i.department_slug = ANY($1::text[])", []any{departmentSlugs}); err != nil {
		return nil, err
	}
	if out.Categories, err = s.loadBreakdown(ctx, `
		SELECT COALESCE(c.slug,''), COALESCE(c.name,'Uncategorised'), COALESCE(c.name_local,''),
		       COUNT(*), COUNT(*) FILTER (WHERE i.fix_status IS DISTINCT FROM 'verified')
		FROM issues i LEFT JOIN issue_categories c ON c.id = i.category_id
		WHERE i.is_public AND i.department_slug = ANY($1::text[]) AND NOT COALESCE(c.confidential,false)
		GROUP BY c.slug, c.name, c.name_local HAVING COUNT(*) >= $2
		ORDER BY COUNT(*) DESC LIMIT 12`, departmentSlugs, PublicDashboardMinCell); err != nil {
		return nil, err
	}
	if out.Districts, err = s.loadBreakdown(ctx, `
		SELECT COALESCE(`+slugExpr+`,''), COALESCE(d.name,'Location unavailable'), '', COUNT(*),
		       COUNT(*) FILTER (WHERE i.fix_status IS DISTINCT FROM 'verified')
		FROM issues i LEFT JOIN districts d ON d.id = i.district_id
		LEFT JOIN issue_categories c ON c.id = i.category_id
		WHERE i.is_public AND i.department_slug = ANY($1::text[]) AND NOT COALESCE(c.confidential,false)
		GROUP BY 1,2 HAVING COUNT(*) >= $2
		ORDER BY COUNT(*) DESC LIMIT 12`, departmentSlugs, PublicDashboardMinCell); err != nil {
		return nil, err
	}
	return out, nil
}

func addPublicDashboardCounts(total *PublicDashboardCounts, next PublicDashboardCounts) {
	total.Total += next.Total
	total.Open += next.Open
	total.Verified += next.Verified
	total.FixPending += next.FixPending
	total.Resolved += next.Resolved
	total.Disputed += next.Disputed
}

func publicMinisterSlug(name string) string {
	var b strings.Builder
	separator := false
	for _, r := range strings.TrimSpace(strings.ToLower(name)) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if separator && b.Len() > 0 {
				b.WriteByte('-')
			}
			b.WriteRune(r)
			separator = false
		} else {
			separator = true
		}
	}
	return strings.Trim(b.String(), "-")
}

func publicMinisterDepartmentSlugs(name string) []string {
	ministerSlug := publicMinisterSlug(name)
	seen := map[string]bool{}
	out := []string{}
	var visit func([]deptdata.Member, string)
	visit = func(members []deptdata.Member, departmentSlug string) {
		for _, member := range members {
			if member.Level == "Minister" && publicMinisterSlug(member.Name) == ministerSlug && !seen[departmentSlug] {
				seen[departmentSlug] = true
				out = append(out, departmentSlug)
			}
			visit(member.Reports, departmentSlug)
		}
	}
	for _, department := range deptdata.All() {
		visit(department.Org, department.Slug)
	}
	return out
}

func (s *PublicDashboardStore) loadCounts(ctx context.Context, scopeSQL string, args []any, out *PublicDashboardCounts) error {
	return s.pool.QueryRow(ctx, `
		SELECT COUNT(*), COUNT(*) FILTER (WHERE i.fix_status IS DISTINCT FROM 'verified'),
		       COUNT(*) FILTER (WHERE i.report_status = 'verified' AND i.fix_status = 'none'),
		       COUNT(*) FILTER (WHERE i.fix_status = 'pending'),
		       COUNT(*) FILTER (WHERE i.fix_status = 'verified'),
		       COUNT(*) FILTER (WHERE i.report_status = 'disputed' OR i.fix_status = 'disputed')
		FROM issues i WHERE i.is_public AND `+scopeSQL, args...).Scan(
		&out.Total, &out.Open, &out.Verified, &out.FixPending, &out.Resolved, &out.Disputed)
}

func (s *PublicDashboardStore) loadTrend(ctx context.Context, scopeSQL string, args []any) ([]PublicTrendPoint, error) {
	rows, err := s.pool.Query(ctx, `
		WITH months AS (
			SELECT generate_series(date_trunc('month', now()) - interval '11 months',
			                       date_trunc('month', now()), interval '1 month') AS month
		)
		SELECT to_char(m.month,'YYYY-MM'),
		       COUNT(i.id) FILTER (WHERE date_trunc('month',i.created_at) = m.month),
		       COUNT(i.id) FILTER (WHERE i.fix_status = 'verified' AND date_trunc('month',i.fixed_at) = m.month)
		FROM months m LEFT JOIN issues i ON i.is_public AND `+scopeSQL+`
		GROUP BY m.month ORDER BY m.month`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PublicTrendPoint{}
	for rows.Next() {
		var p PublicTrendPoint
		if err := rows.Scan(&p.Month, &p.Reported, &p.Resolved); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *PublicDashboardStore) loadBreakdown(ctx context.Context, query string, args ...any) ([]PublicBreakdownRow, error) {
	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PublicBreakdownRow{}
	for rows.Next() {
		var r PublicBreakdownRow
		if err := rows.Scan(&r.Slug, &r.Name, &r.NameLocal, &r.Total, &r.Open); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
