package store

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"nammatn/backend/internal/deptdata"
	"nammatn/backend/internal/hrmdata"
)

//go:embed data/reference-2026-10-13.json
var reviewedReferenceJSON []byte

type referenceSource struct{ URL, RetrievedOn, SHA256 string }

type referenceSnapshot struct {
	Version   string
	CheckedOn string
	Sources   []referenceSource
	Assembly  []struct {
		ACNumber                             int
		Constituency, Name, Party, SourceURL string
	}
	Secretaries  []struct{ Slug, Department, Name, Designation, SourceURL string }
	Collectors   []CollectorInput
	Heads        []HeadInput
	Achievements []struct{ Key, DepartmentSlug, Title, Description, AchievedDate, SourceURL string }
}

func loadReferenceSnapshot() (referenceSnapshot, error) {
	var s referenceSnapshot
	if err := json.Unmarshal(reviewedReferenceJSON, &s); err != nil {
		return s, err
	}
	if len(s.Assembly) != 234 || len(s.Secretaries) != 40 || len(s.Collectors) != 38 || s.CheckedOn != "2026-10-13" {
		return s, fmt.Errorf("incomplete reviewed reference snapshot")
	}
	seen := map[int]bool{}
	for _, a := range s.Assembly {
		if a.ACNumber < 1 || a.ACNumber > 234 || seen[a.ACNumber] || a.Name == "" || !strings.HasPrefix(a.SourceURL, "https://") {
			return s, fmt.Errorf("invalid Assembly record %d", a.ACNumber)
		}
		seen[a.ACNumber] = true
	}
	spatial, err := loadReferenceSpatialSnapshot()
	if err != nil {
		return s, err
	}
	s.Sources = append(s.Sources, spatial.Sources...)
	return s, nil
}

// ApplyReviewedReferenceRefresh applies a dated, reviewed snapshot once. All
// changes and the completion marker share one transaction: a partial failure
// rolls back, retries are safe, and a restart cannot undo later administrator
// edits or live source syncs. It never contacts a remote service during startup.
func ApplyReviewedReferenceRefresh(ctx context.Context, pool *pgxpool.Pool) (bool, error) {
	s, err := loadReferenceSnapshot()
	if err != nil {
		return false, err
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(20261013,1)`); err != nil {
		return false, err
	}
	if _, err = tx.Exec(ctx, `CREATE TABLE IF NOT EXISTS reference_data_refreshes (version TEXT PRIMARY KEY, checked_on DATE NOT NULL, sources JSONB NOT NULL, applied_at TIMESTAMPTZ NOT NULL DEFAULT now())`); err != nil {
		return false, err
	}
	var exists bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM reference_data_refreshes WHERE version=$1)`, s.Version).Scan(&exists); err != nil {
		return false, err
	}
	if exists {
		return false, tx.Commit(ctx)
	}
	if err = applyReviewedReferenceSnapshot(ctx, tx, s); err != nil {
		return false, err
	}
	sources, _ := json.Marshal(s.Sources)
	if _, err = tx.Exec(ctx, `INSERT INTO reference_data_refreshes(version,checked_on,sources) VALUES($1,$2::date,$3)`, s.Version, s.CheckedOn, sources); err != nil {
		return false, err
	}
	return true, tx.Commit(ctx)
}

var referenceNameParts = regexp.MustCompile(`[A-Za-z]+`)

type referenceIASIdentity struct {
	ID, BatchYear, SortOrder int
	Name                     string
}

// A deployed directory can contain both the official baseline row and an older
// seeded/generated spelling of the same identity. Prefer the baseline only when
// every extra row is a known legacy seed or an unbatched generated alias. Legacy
// seed batch guesses are not identity evidence. Keep those rows
// and their existing links; an unrecognised or conflicting identity still aborts.
func referenceIASIdentityIDs(key string, matches []referenceIASIdentity) []int {
	ids := make([]int, 0, len(matches))
	for _, m := range matches {
		ids = append(ids, m.ID)
	}
	if len(matches) < 2 {
		return ids
	}
	canonicalName, canonicalBatch, sourceMatches := "", 0, 0
	for _, o := range hrmdata.IASOfficers() {
		if referenceOfficerKey(o.Name) == key {
			canonicalName, canonicalBatch = o.Name, o.BatchYear
			sourceMatches++
		}
	}
	if sourceMatches != 1 || canonicalBatch == 0 {
		return ids
	}
	canonicalID := 0
	for _, m := range matches {
		if m.Name == canonicalName && m.BatchYear == canonicalBatch {
			if canonicalID != 0 {
				return ids
			}
			canonicalID = m.ID
			continue
		}
		knownAlias := m.BatchYear == 0 && m.SortOrder == 900
		for _, old := range aisSeed {
			if old.Service == "IAS" && old.Name == m.Name && old.SortOrder == m.SortOrder && old.BatchYear == m.BatchYear {
				knownAlias = true
			}
		}
		if !knownAlias {
			return ids
		}
	}
	if canonicalID == 0 {
		return ids
	}
	return []int{canonicalID}
}

// Initials may precede or follow the name in official directories. Only a unique
// exact token match is reused; ambiguous matches abort instead of conflating people.
func referenceOfficerKey(name string) string {
	parts := referenceNameParts.FindAllString(strings.ToLower(cleanPostName(name)), -1)
	var initials, words []string
	for _, part := range parts {
		if len(part) == 1 {
			initials = append(initials, part)
		} else {
			words = append(words, part)
		}
	}
	sort.Strings(initials)
	// Initials can move before/after a name; full name-word order cannot.
	return strings.Join(initials, " ") + "|" + strings.Join(words, " ")
}

func applyReviewedReferenceSnapshot(ctx context.Context, tx pgx.Tx, s referenceSnapshot) error {
	exec := func(sql string, args ...any) error { _, err := tx.Exec(ctx, sql, args...); return err }
	for _, a := range s.Assembly {
		tag, err := tx.Exec(ctx, `UPDATE assembly_constituencies SET
   mla_photo_url=CASE WHEN regexp_replace(upper(COALESCE(mla_name,'')),'[^A-Z0-9]','','g') IS DISTINCT FROM regexp_replace(upper($2),'[^A-Z0-9]','','g') OR mla_party IS DISTINCT FROM NULLIF($3,'') THEN NULL ELSE mla_photo_url END,
   mla_name=$2,mla_party=NULLIF($3,''),mla_source=$4,updated_at=now() WHERE ac_number=$1`, a.ACNumber, a.Name, a.Party, a.SourceURL)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return fmt.Errorf("missing Assembly constituency %d", a.ACNumber)
		}
	}
	// Update only the political-head nodes, retaining staff hierarchy and IDs.
	for _, d := range deptdata.All() {
		for _, m := range d.Org {
			if m.Level != "Minister" {
				continue
			}
			if err := exec(`UPDATE org_members SET name=$1,designation=$2 WHERE department_id=(SELECT id FROM departments WHERE slug=$3) AND level='Minister' AND (name=$1 OR name='A. Maduraiveeran')`, m.Name, m.Designation, d.Slug); err != nil {
				return err
			}
		}
	}
	// Remove only unchanged legacy seed aliases when the source roster contains
	// the same IAS identity. Preserve all references and user-supplied contacts.
	for _, old := range aisSeed {
		if old.Service != "IAS" {
			continue
		}
		for _, current := range hrmdata.IASOfficers() {
			if referenceOfficerKey(old.Name) != referenceOfficerKey(current.Name) || old.Name == current.Name {
				continue
			}
			var oldID, currentID int
			err := tx.QueryRow(ctx, `SELECT a.id,b.id FROM ais_officers a JOIN ais_officers b ON b.name=$1 AND b.service='IAS' AND b.batch_year=$2
    WHERE a.name=$3 AND a.service='IAS' AND a.batch_year=$4 AND a.designation=$5 AND a.current_posting=$6 AND a.sort_order=$7`,
				current.Name, current.BatchYear, old.Name, old.BatchYear, old.Designation, old.CurrentPosting, old.SortOrder).Scan(&oldID, &currentID)
			if err == pgx.ErrNoRows {
				continue
			}
			if err != nil {
				return err
			}
			for _, query := range []string{
				`UPDATE officer_assignments SET officer_id=$1 WHERE officer_id=$2`,
				`UPDATE district_collectors SET officer_id=$1 WHERE officer_id=$2`,
				`UPDATE police_officers SET officer_id=$1 WHERE officer_id=$2`,
				`UPDATE offices SET current_officer_id=$1 WHERE current_officer_id=$2`,
				`UPDATE ais_officers b SET phone=COALESCE(NULLIF(b.phone,''),a.phone),email=COALESCE(NULLIF(b.email,''),a.email),photo_url=COALESCE(NULLIF(b.photo_url,''),a.photo_url) FROM ais_officers a WHERE b.id=$1 AND a.id=$2`,
			} {
				if err = exec(query, currentID, oldID); err != nil {
					return err
				}
			}
			if err = exec(`DELETE FROM ais_officers WHERE id=$1`, oldID); err != nil {
				return err
			}
		}
	}
	// Cache existing IAS identities before applying current posts. The old full
	// master list remains historical baseline; this refresh covers evidenced posts.
	officers := map[string][]int{}
	identities := map[string][]referenceIASIdentity{}
	rows, err := tx.Query(ctx, `SELECT id,name,COALESCE(batch_year,0),sort_order FROM ais_officers WHERE service='IAS'`)
	if err != nil {
		return err
	}
	for rows.Next() {
		var identity referenceIASIdentity
		if err = rows.Scan(&identity.ID, &identity.Name, &identity.BatchYear, &identity.SortOrder); err != nil {
			rows.Close()
			return err
		}
		key := referenceOfficerKey(identity.Name)
		identities[key] = append(identities[key], identity)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	for key, matches := range identities {
		officers[key] = referenceIASIdentityIDs(key, matches)
	}
	type posting struct {
		name                  string
		titles, places, slugs []string
		orgIDs, collectorIDs  []int
	}
	postings := map[string]*posting{}
	addPosting := func(name, title, place, slug string, orgID, collectorID int) {
		if name == "" || !strings.Contains(strings.ReplaceAll(strings.ToUpper(name), ".", ""), "IAS") {
			return
		}
		key := referenceOfficerKey(name)
		p := postings[key]
		if p == nil {
			p = &posting{name: cleanPostName(name)}
			postings[key] = p
		}
		p.titles = append(p.titles, title)
		p.places = append(p.places, place)
		if slug != "" {
			p.slugs = append(p.slugs, slug)
		}
		if orgID != 0 {
			p.orgIDs = append(p.orgIDs, orgID)
		}
		if collectorID != 0 {
			p.collectorIDs = append(p.collectorIDs, collectorID)
		}
	}
	for _, sec := range s.Secretaries {
		var departmentID int
		if err = tx.QueryRow(ctx, `SELECT id FROM departments WHERE slug=$1`, sec.Slug).Scan(&departmentID); err != nil {
			return fmt.Errorf("secretary department %s: %w", sec.Slug, err)
		}
		if err = exec(`UPDATE departments SET name=$1,source_url=$2 WHERE id=$3`, sec.Department, sec.SourceURL, departmentID); err != nil {
			return err
		}
		var orgID int
		err = tx.QueryRow(ctx, `SELECT id FROM org_members WHERE department_id=$1 AND level='Secretary' AND designation <> 'Chief Secretary to Government' ORDER BY position,id LIMIT 1`, departmentID).Scan(&orgID)
		if err == pgx.ErrNoRows {
			err = tx.QueryRow(ctx, `INSERT INTO org_members(department_id,parent_id,name,designation,level,office,position) VALUES($1,(SELECT id FROM org_members WHERE department_id=$1 AND parent_id IS NULL ORDER BY position,id LIMIT 1),'','','Secretary',$2,-1) RETURNING id`, departmentID, secretariatOffice).Scan(&orgID)
		}
		if err != nil {
			return err
		}
		if err = exec(`UPDATE org_members SET name=$1,designation=$2,email=NULL,phone=NULL,office=$3 WHERE id=$4`, sec.Name, sec.Designation, secretariatOffice, orgID); err != nil {
			return err
		}
		if err = exec(`DELETE FROM officer_assignments WHERE target_type='org_member' AND target_id=$1`, orgID); err != nil {
			return err
		}
		addPosting(sec.Name, sec.Designation, sec.Department, sec.Slug, orgID, 0)
	}
	districts := map[string]int{}
	rows, err = tx.Query(ctx, `SELECT id,name FROM districts`)
	if err != nil {
		return err
	}
	for rows.Next() {
		var id int
		var name string
		if err = rows.Scan(&id, &name); err != nil {
			rows.Close()
			return err
		}
		districts[NormalizeName(name)] = id
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	for i, c := range s.Collectors {
		districtID := districts[NormalizeName(c.District)]
		if districtID == 0 {
			return fmt.Errorf("collector district not found: %s", c.District)
		}
		var id int
		if err = tx.QueryRow(ctx, `INSERT INTO district_collectors(district,name,sort_order,district_id) VALUES($1,$2,$3,$4) ON CONFLICT(district) DO UPDATE SET name=EXCLUDED.name,phone=NULL,district_id=EXCLUDED.district_id,officer_id=NULL,updated_at=now() RETURNING id`, c.District, c.Name, i, districtID).Scan(&id); err != nil {
			return err
		}
		addPosting(c.Name, "District Collector", c.District+" District Collectorate", "", 0, id)
	}
	for key, p := range postings {
		ids := officers[key]
		if len(ids) > 1 {
			return fmt.Errorf("ambiguous IAS identity %q", p.name)
		}
		var id int
		if len(ids) == 1 {
			id = ids[0]
		} else {
			if err = tx.QueryRow(ctx, `INSERT INTO ais_officers(name,service,cadre,status) VALUES($1,'IAS','Tamil Nadu','Active') RETURNING id`, p.name).Scan(&id); err != nil {
				return err
			}
		}
		slug := ""
		if len(uniqueReferenceStrings(p.slugs)) == 1 {
			slug = p.slugs[0]
		}
		if err = exec(`UPDATE ais_officers SET designation=$1,current_posting=$2,department_slug=$3,status='Active',updated_at=now() WHERE id=$4`, strings.Join(uniqueReferenceStrings(p.titles), "; "), strings.Join(uniqueReferenceStrings(p.places), "; "), slug, id); err != nil {
			return err
		}
		for _, orgID := range p.orgIDs {
			if err = exec(`INSERT INTO officer_assignments(officer_id,target_type,target_id) VALUES($1,'org_member',$2) ON CONFLICT(target_type,target_id) DO UPDATE SET officer_id=EXCLUDED.officer_id,updated_at=now()`, id, orgID); err != nil {
				return err
			}
		}
		for _, collectorID := range p.collectorIDs {
			if err = exec(`UPDATE district_collectors SET officer_id=$1 WHERE id=$2`, id, collectorID); err != nil {
				return err
			}
			if err = exec(`INSERT INTO officer_assignments(officer_id,target_type,target_id) SELECT $1,'district_collector',district_id FROM district_collectors WHERE id=$2 ON CONFLICT(target_type,target_id) DO UPDATE SET officer_id=EXCLUDED.officer_id,updated_at=now()`, id, collectorID); err != nil {
				return err
			}
		}
	}
	for i, h := range s.Heads {
		if err = exec(`INSERT INTO constitutional_heads(office,name,title,sort_order) VALUES($1,$2,$3,$4) ON CONFLICT(office) DO UPDATE SET name=EXCLUDED.name,title=EXCLUDED.title,updated_at=now()`, h.Office, h.Name, h.Title, i); err != nil {
			return err
		}
	}
	// Police units and officers are not seeded: they come only from the
	// public Contact Us pages (handler/police_sync.go).
	for _, a := range s.Achievements {
		// The release URL and department identify the event; do not reset any
		// manifesto status merely because a related launch took place.
		if err = exec(`INSERT INTO achievements(department_slug,title,description,achieved_on,achieved_date,source_url) SELECT $1,$2,$3,$4::text,$4::text::date,$5 WHERE NOT EXISTS(SELECT 1 FROM achievements WHERE department_slug=$1 AND source_url=$5)`, a.DepartmentSlug, a.Title, a.Description, a.AchievedDate, a.SourceURL); err != nil {
			return err
		}
	}
	spatial, err := loadReferenceSpatialSnapshot()
	if err != nil {
		return err
	}
	return applyReviewedSpatialSnapshot(ctx, tx, spatial)
}

func uniqueReferenceStrings(items []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, v := range items {
		if v != "" && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}
