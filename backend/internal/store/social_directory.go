package store

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"nammatn/backend/internal/xsocial"
)

//go:embed social_directory_schema.sql
var socialDirectorySchema string

//go:embed data/social-agencies-tamil-nadu.json
var socialDirectorySeed []byte

type SocialAgency struct {
	ID              int      `json:"id"`
	SeedKey         string   `json:"seedKey,omitempty"`
	Name            string   `json:"name"`
	NameTamil       string   `json:"nameTamil"`
	Kind            string   `json:"kind"`
	GovernmentLevel string   `json:"governmentLevel"`
	ParentName      string   `json:"parentName"`
	OfficialWebsite string   `json:"officialWebsite"`
	DepartmentSlugs []string `json:"departmentSlugs"`
	// CategorySlugs narrows a multi-purpose department mapping to the issue
	// categories this body handles (e.g. Metro Water: water-supply, drainage).
	// Empty = every category of its departments.
	CategorySlugs      []string                 `json:"categorySlugs,omitempty"`
	Scope              string                   `json:"scope"`
	DistrictID         int                      `json:"districtId"`
	LocalBodyID        int                      `json:"localBodyId"`
	DistrictName       string                   `json:"districtName"`
	LocalBodyName      string                   `json:"localBodyName"`
	Handle             string                   `json:"handle"`
	VerificationStatus string                   `json:"verificationStatus"`
	SourceURLs         []string                 `json:"sourceUrls"`
	EvidenceNote       string                   `json:"evidenceNote"`
	ResearchDate       string                   `json:"researchDate"`
	VerifiedAt         *time.Time               `json:"verifiedAt,omitempty"`
	Active             bool                     `json:"active"`
	MentionsAllowed    bool                     `json:"mentionsAllowed"`
	Notes              string                   `json:"notes"`
	Revision           int                      `json:"revision"`
	UpdatedAt          time.Time                `json:"updatedAt"`
	MappingReady       bool                     `json:"mappingReady"`
	Contacts           []OfficialContactChannel `json:"contacts"`
	SourceReview       *SocialSourceReview      `json:"sourceReview,omitempty"`
}
type SocialAgencySave struct {
	SocialAgency
	VerifyNow bool `json:"verifyNow"`
}
type SocialDirectory struct {
	ResearchDate string         `json:"researchDate"`
	Coverage     string         `json:"coverage"`
	Agencies     []SocialAgency `json:"agencies"`
}
type SocialAgencyChange struct {
	Revision  int          `json:"revision"`
	Action    string       `json:"action"`
	ChangedAt time.Time    `json:"changedAt"`
	ChangedBy string       `json:"changedBy"`
	Snapshot  SocialAgency `json:"snapshot"`
}

func (a SocialAgency) mappingReady() bool {
	return len(a.DepartmentSlugs) > 0 && (a.Scope == "state" || a.Scope == "national" ||
		(a.Scope == "district" && a.DistrictID > 0) || (a.Scope == "local_body" && a.DistrictID > 0 && a.LocalBodyID > 0))
}
func socialDirectoryDefaults(a *SocialAgency) {
	if a.DepartmentSlugs == nil {
		a.DepartmentSlugs = []string{}
	}
	if a.SourceURLs == nil {
		a.SourceURLs = []string{}
	}
	if a.Contacts == nil {
		a.Contacts = []OfficialContactChannel{}
	}
	a.MappingReady = a.mappingReady()
}
func scanSocialAgency(row pgx.Row) (SocialAgency, error) {
	var a SocialAgency
	var raw []byte
	var key string
	var id, revision int
	var updated time.Time
	err := row.Scan(&id, &key, &raw, &revision, &updated)
	if err != nil {
		return a, err
	}
	if err = json.Unmarshal(raw, &a); err != nil {
		return a, err
	}
	a.Contacts = withoutWithheldContacts(a.Contacts)
	a.ID = id
	a.SeedKey = key
	a.Revision = revision
	a.UpdatedAt = updated
	socialDirectoryDefaults(&a)
	return a, nil
}

const socialAgencySelect = `SELECT id,COALESCE(seed_key,''),data,revision,updated_at FROM social_x_agencies `

func (s *SocialStore) Directory(ctx context.Context) (SocialDirectory, error) {
	var seed SocialDirectory
	if err := json.Unmarshal(socialDirectorySeed, &seed); err != nil {
		return seed, err
	}
	seed.Agencies = []SocialAgency{}
	rows, err := s.pool.Query(ctx, socialAgencySelect+`ORDER BY lower(data->>'name'),id`)
	if err != nil {
		return seed, err
	}
	defer rows.Close()
	for rows.Next() {
		a, err := scanSocialAgency(rows)
		if err != nil {
			return seed, err
		}
		seed.Agencies = append(seed.Agencies, a)
	}
	return seed, rows.Err()
}

func validSocialHTTPS(raw string) bool {
	u, e := url.Parse(raw)
	return e == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && len(raw) <= 2048
}
func validateSocialAgency(a *SocialAgency) error {
	a.Name = strings.TrimSpace(a.Name)
	a.NameTamil = strings.TrimSpace(a.NameTamil)
	a.Handle = strings.TrimPrefix(strings.TrimSpace(a.Handle), "@")
	a.OfficialWebsite = strings.TrimSpace(a.OfficialWebsite)
	if a.ID < 0 || a.Revision < 0 {
		return fmt.Errorf("invalid record identity")
	}
	if a.Name == "" || len(a.Name) > 240 || len(a.NameTamil) > 500 || len(a.ParentName) > 240 || len(a.Notes) > 3000 || len(a.EvidenceNote) > 2000 || len(a.DistrictName) > 200 || len(a.LocalBodyName) > 200 {
		return fmt.Errorf("provide an agency name and keep the notes within their limits")
	}
	if !validSocialHTTPS(a.OfficialWebsite) {
		return fmt.Errorf("provide an HTTPS official website")
	}
	if a.Handle != "" && !xsocial.HandlePattern.MatchString(a.Handle) {
		return fmt.Errorf("X handles must contain 1–15 letters, numbers or underscores")
	}
	switch a.Kind {
	case "department", "ministry", "municipal_corporation", "municipality", "town_panchayat", "district", "board", "agency", "utility", "police", "transport", "constitutional_body":
	default:
		return fmt.Errorf("select a valid agency type")
	}
	switch a.GovernmentLevel {
	case "state", "union", "local":
	default:
		return fmt.Errorf("select a government level")
	}
	switch a.Scope {
	case "state", "national":
		a.DistrictID = 0
		a.LocalBodyID = 0
		a.DistrictName = ""
		a.LocalBodyName = ""
	case "district":
		a.LocalBodyID = 0
		a.LocalBodyName = ""
	case "local_body":
	default:
		return fmt.Errorf("select a valid jurisdiction")
	}
	if a.DistrictID < 0 || a.LocalBodyID < 0 {
		return fmt.Errorf("invalid jurisdiction")
	}
	if len(a.DepartmentSlugs) > 60 || len(a.SourceURLs) > 8 {
		return fmt.Errorf("too many department mappings or evidence sources")
	}
	seen := map[string]bool{}
	depts := []string{}
	for _, d := range a.DepartmentSlugs {
		d = strings.TrimSpace(d)
		if d == "" {
			return fmt.Errorf("invalid department mapping")
		}
		if !seen[d] {
			depts = append(depts, d)
			seen[d] = true
		}
	}
	sort.Strings(depts)
	a.DepartmentSlugs = depts
	if len(a.CategorySlugs) > 40 {
		return fmt.Errorf("too many issue categories")
	}
	cats := []string{}
	seenCat := map[string]bool{}
	for _, c := range a.CategorySlugs {
		c = strings.ToLower(strings.TrimSpace(c))
		if c != "" && !seenCat[c] {
			seenCat[c] = true
			cats = append(cats, c)
		}
	}
	sort.Strings(cats)
	a.CategorySlugs = cats
	primary := false
	for i, raw := range a.SourceURLs {
		raw = strings.TrimSpace(raw)
		if !validSocialHTTPS(raw) {
			return fmt.Errorf("evidence sources must be HTTPS links")
		}
		a.SourceURLs[i] = raw
		u, _ := url.Parse(raw)
		host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
		if host != "x.com" && host != "twitter.com" {
			primary = true
		} else if xEvidencePost(u.Path, a.Handle) {
			// A post by another (official) account tagging this handle,
			// e.g. a @TNDIPRNEWS release. An account can't vouch for itself.
			primary = true
		}
	}
	switch a.VerificationStatus {
	case "verified":
		if a.Handle == "" || !primary || strings.TrimSpace(a.EvidenceNote) == "" {
			return fmt.Errorf("a verified handle needs primary-source evidence and a verification note")
		}
	case "candidate":
		if a.Handle == "" {
			return fmt.Errorf("a candidate record needs a handle; use unresolved when it is unknown")
		}
		a.VerifiedAt = nil
		a.MentionsAllowed = false
	case "unresolved":
		if a.Handle != "" {
			return fmt.Errorf("use candidate or verified when a handle is entered")
		}
		a.VerifiedAt = nil
		a.MentionsAllowed = false
	default:
		return fmt.Errorf("select a verification status")
	}
	if a.ResearchDate != "" {
		if _, e := time.Parse("2006-01-02", a.ResearchDate); e != nil {
			return fmt.Errorf("research date must use YYYY-MM-DD")
		}
	}
	if !a.Active {
		a.MentionsAllowed = false
	}
	if err := validateOfficialContacts(a.Contacts); err != nil {
		return err
	}
	socialDirectoryDefaults(a)
	return nil
}

func validateSocialAgencyScope(ctx context.Context, tx pgx.Tx, a *SocialAgency) error {
	var count int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM departments WHERE slug=ANY($1::text[])`, a.DepartmentSlugs).Scan(&count); err != nil {
		return err
	}
	if count != len(a.DepartmentSlugs) {
		return fmt.Errorf("one or more mapped departments do not exist")
	}
	if a.DistrictID > 0 {
		if err := tx.QueryRow(ctx, `SELECT name FROM districts WHERE id=$1`, a.DistrictID).Scan(&a.DistrictName); err != nil {
			return fmt.Errorf("select an existing district")
		}
	}
	if a.LocalBodyID > 0 {
		if err := tx.QueryRow(ctx, `SELECT name FROM local_bodies WHERE id=$1 AND district_id=$2 AND kind<>'ward'`, a.LocalBodyID, a.DistrictID).Scan(&a.LocalBodyName); err != nil {
			return fmt.Errorf("local body must belong to the selected district")
		}
	}
	a.MappingReady = a.mappingReady()
	return nil
}

// This projection is the sole bridge to the publisher. Every previous identity
// is disabled before replacements are activated, so queued mentions are rechecked.
func syncSocialAgencyHandles(ctx context.Context, tx pgx.Tx, a SocialAgency, admin string) error {
	if _, err := tx.Exec(ctx, `UPDATE social_x_handles SET active=false,mentions_allowed=false WHERE agency_id=$1`, a.ID); err != nil {
		return err
	}
	if !a.Active || a.VerificationStatus != "verified" || a.VerifiedAt == nil || !a.mappingReady() {
		return nil
	}
	source := ""
	for _, v := range a.SourceURLs {
		u, _ := url.Parse(v)
		if u == nil {
			continue
		}
		host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
		if host != "x.com" && host != "twitter.com" {
			source = v
			break
		}
	}
	for _, d := range a.DepartmentSlugs {
		var id int
		var owner *int
		err := tx.QueryRow(ctx, `SELECT id,agency_id FROM social_x_handles WHERE lower(handle)=lower($1) AND department_slug=$2 AND COALESCE(district_id,0)=$3 AND COALESCE(local_body_id,0)=$4 FOR UPDATE`, a.Handle, d, a.DistrictID, a.LocalBodyID).Scan(&id, &owner)
		if errors.Is(err, pgx.ErrNoRows) {
			_, err = tx.Exec(ctx, `INSERT INTO social_x_handles(handle,label,department_slug,district_id,local_body_id,source_url,verified_at,verified_by,active,mentions_allowed,agency_id,category_slugs) VALUES($1,$2,$3,NULLIF($4,0),NULLIF($5,0),$6,$7,NULLIF($8,'')::uuid,true,$9,$10,$11)`, a.Handle, a.Name, d, a.DistrictID, a.LocalBodyID, source, a.VerifiedAt, admin, a.MentionsAllowed, a.ID, categoriesOrEmpty(a.CategorySlugs))
		} else if err == nil {
			if owner != nil && *owner != a.ID {
				return fmt.Errorf("this handle and jurisdiction are already mapped to another agency")
			}
			_, err = tx.Exec(ctx, `UPDATE social_x_handles SET agency_id=$2,label=$3,source_url=$4,verified_at=$5,verified_by=NULLIF($6,'')::uuid,active=true,mentions_allowed=$7,category_slugs=$8 WHERE id=$1`, id, a.ID, a.Name, source, a.VerifiedAt, admin, a.MentionsAllowed, categoriesOrEmpty(a.CategorySlugs))
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *SocialStore) SaveAgency(ctx context.Context, in SocialAgencySave, admin string) (SocialAgency, error) {
	a := in.SocialAgency
	if err := validateSocialAgency(&a); err != nil {
		return a, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return a, err
	}
	defer tx.Rollback(ctx)
	var old SocialAgency
	if a.ID > 0 {
		old, err = scanSocialAgency(tx.QueryRow(ctx, socialAgencySelect+`WHERE id=$1 FOR UPDATE`, a.ID))
		if err != nil {
			return a, err
		}
		if old.Revision != a.Revision {
			return a, ErrSocialConflict
		}
		a.SeedKey = old.SeedKey
	} else {
		a.SeedKey = ""
		a.Revision = 0
	}
	// Audit observations are maintained by research imports, not client payloads.
	a.SourceReview = old.SourceReview
	beforeSources, _ := json.Marshal(old.SourceURLs)
	afterSources, _ := json.Marshal(a.SourceURLs)
	if old.Handle != a.Handle || old.OfficialWebsite != a.OfficialWebsite || string(beforeSources) != string(afterSources) || old.VerificationStatus != a.VerificationStatus {
		a.SourceReview = nil
	}
	if err = confirmOfficialContacts(a.Contacts, old.Contacts); err != nil {
		return a, err
	}
	if a.VerificationStatus == "verified" {
		if in.VerifyNow {
			t := time.Now().UTC()
			a.VerifiedAt = &t
			a.ResearchDate = t.Format("2006-01-02")
		} else {
			before, _ := json.Marshal(old.SourceURLs)
			after, _ := json.Marshal(a.SourceURLs)
			if old.VerificationStatus != "verified" || old.VerifiedAt == nil || old.Handle != a.Handle || old.OfficialWebsite != a.OfficialWebsite || string(before) != string(after) {
				return a, fmt.Errorf("confirm that you checked the primary-source evidence before verifying or changing this handle")
			}
			a.VerifiedAt = old.VerifiedAt
		}
	}
	if err = validateSocialAgencyScope(ctx, tx, &a); err != nil {
		return a, err
	}
	a.Revision++
	a.UpdatedAt = time.Now().UTC()
	raw, err := json.Marshal(a)
	if err != nil {
		return a, err
	}
	action := "updated"
	if a.ID == 0 {
		action = "created"
		err = tx.QueryRow(ctx, `INSERT INTO social_x_agencies(data,updated_by,admin_edited) VALUES($1,$2::uuid,true) RETURNING id`, raw, admin).Scan(&a.ID)
	} else {
		_, err = tx.Exec(ctx, `UPDATE social_x_agencies SET data=$2,revision=$3,updated_at=$4,updated_by=$5::uuid,admin_edited=true WHERE id=$1`, a.ID, raw, a.Revision, a.UpdatedAt, admin)
		if old.Active && !a.Active {
			action = "archived"
		}
	}
	if err != nil {
		return a, err
	}
	if err = syncSocialAgencyHandles(ctx, tx, a, admin); err != nil {
		return a, err
	}
	raw, _ = json.Marshal(a)
	if _, err = tx.Exec(ctx, `INSERT INTO social_x_agency_history(agency_id,revision,action,changed_by,snapshot) VALUES($1,$2,$3,$4::uuid,$5)`, a.ID, a.Revision, action, admin, raw); err != nil {
		return a, err
	}
	return a, tx.Commit(ctx)
}

func (s *SocialStore) AgencyHistory(ctx context.Context, id int) ([]SocialAgencyChange, error) {
	rows, err := s.pool.Query(ctx, `SELECT revision,action,changed_at,COALESCE(changed_by::text,''),snapshot FROM social_x_agency_history WHERE agency_id=$1 ORDER BY revision DESC LIMIT 30`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []SocialAgencyChange{}
	for rows.Next() {
		var h SocialAgencyChange
		var raw []byte
		if err = rows.Scan(&h.Revision, &h.Action, &h.ChangedAt, &h.ChangedBy, &raw); err != nil {
			return nil, err
		}
		if err = json.Unmarshal(raw, &h.Snapshot); err != nil {
			return nil, err
		}
		h.Snapshot.Contacts = withoutWithheldContacts(h.Snapshot.Contacts)
		out = append(out, h)
	}
	return out, rows.Err()
}

// Refresh untouched research records by content hash. Administrator edits and
// archives remain authoritative and are never overwritten by a research import.
func (s *SocialStore) SeedSocialDirectory(ctx context.Context) (int, error) {
	var seed SocialDirectory
	if err := json.Unmarshal(socialDirectorySeed, &seed); err != nil {
		return 0, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(748271901)`); err != nil {
		return 0, err
	}
	count := 0
	for _, a := range seed.Agencies {
		if a.SeedKey == "" {
			return 0, fmt.Errorf("directory seed key is required")
		}
		a.Contacts = withoutWithheldContacts(a.Contacts)
		if err = validateSocialAgency(&a); err != nil {
			return 0, fmt.Errorf("directory seed %s: %w", a.SeedKey, err)
		}
		rawSeed, _ := json.Marshal(a)
		// The resolver version is part of the hash so matcher fixes re-resolve
		// untouched research rows once.
		seedHash := fmt.Sprintf("%x", sha256.Sum256(append(rawSeed, []byte(localBodyResolverVersion)...)))
		var oldID, oldRevision int
		var oldHash string
		var edited bool
		err = tx.QueryRow(ctx, `SELECT id,revision,seed_hash,admin_edited FROM social_x_agencies WHERE seed_key=$1 FOR UPDATE`, a.SeedKey).Scan(&oldID, &oldRevision, &oldHash, &edited)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return 0, err
		}
		if oldID > 0 && (edited || oldHash == seedHash) {
			continue
		}
		// Resolve researched names to canonical application IDs, never guess numeric IDs.
		if a.DistrictName != "" {
			var id int
			_ = tx.QueryRow(ctx, `SELECT id FROM districts WHERE lower(regexp_replace(name,'[^a-zA-Z]','','g'))=lower(regexp_replace($1,'[^a-zA-Z]','','g')) LIMIT 1`, a.DistrictName).Scan(&id)
			a.DistrictID = id
		}
		if a.LocalBodyName != "" {
			// Urban bodies are matched across corporation/municipality (TN keeps
			// upgrading municipalities), on the name without generic words, so
			// "Chennai" finds "Greater Chennai Corporation".
			kinds := []string{"corporation", "municipality"}
			if a.Kind == "town_panchayat" {
				kinds = []string{"town_panchayat"}
			}
			var id, districtID, n int
			e := tx.QueryRow(ctx, `SELECT count(*),COALESCE(min(id),0),COALESCE(min(district_id),0) FROM local_bodies
			  WHERE ($1=0 OR district_id=$1) AND kind=ANY($2) AND `+localBodyNameKey("name")+`=`+localBodyNameKey("$3::text"), a.DistrictID, kinds, a.LocalBodyName).Scan(&n, &id, &districtID)
			if e != nil {
				return 0, e
			}
			if n == 1 {
				a.LocalBodyID = id
				a.DistrictID = districtID
			}
		}
		// Keep unresolved scope as a research record; it cannot enter the publishing directory.
		if err = validateSocialAgencyScope(ctx, tx, &a); err != nil {
			return 0, fmt.Errorf("directory seed %s: %w", a.SeedKey, err)
		}
		// A pre-existing administrator-owned mapping wins over a new seed record.
		var mapped bool
		if a.Handle != "" && a.mappingReady() {
			if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM social_x_handles WHERE lower(handle)=lower($1) AND department_slug=ANY($2::text[]) AND COALESCE(district_id,0)=$3 AND COALESCE(local_body_id,0)=$4 AND agency_id IS NOT NULL AND agency_id<>$5)`, a.Handle, a.DepartmentSlugs, a.DistrictID, a.LocalBodyID, oldID).Scan(&mapped); err != nil {
				return 0, err
			}
			if mapped {
				continue
			}
		}
		a.ID = oldID
		a.Revision = oldRevision + 1
		a.UpdatedAt = time.Now().UTC()
		raw, _ := json.Marshal(a)
		action := "researched seed"
		if oldID == 0 {
			err = tx.QueryRow(ctx, `INSERT INTO social_x_agencies(seed_key,data,seed_hash) VALUES($1,$2,$3) RETURNING id`, a.SeedKey, raw, seedHash).Scan(&a.ID)
		} else {
			action = "research refreshed"
			_, err = tx.Exec(ctx, `UPDATE social_x_agencies SET data=$2,revision=$3,seed_hash=$4,updated_at=$5 WHERE id=$1`, a.ID, raw, a.Revision, seedHash, a.UpdatedAt)
		}
		if err != nil {
			return 0, err
		}
		if err = syncSocialAgencyHandles(ctx, tx, a, ""); err != nil {
			return 0, fmt.Errorf("directory seed %s: %w", a.SeedKey, err)
		}
		raw, _ = json.Marshal(a)
		if _, err = tx.Exec(ctx, `INSERT INTO social_x_agency_history(agency_id,revision,action,snapshot) VALUES($1,$2,$3,$4)`, a.ID, a.Revision, action, raw); err != nil {
			return 0, err
		}
		count++
	}
	return count, tx.Commit(ctx)
}

// xEvidencePost reports whether path is /<author>/status/<id> by an account
// other than handle.
func xEvidencePost(path, handle string) bool {
	p := strings.Split(strings.Trim(path, "/"), "/")
	return len(p) >= 3 && p[1] == "status" && xsocial.PostID.MatchString(p[2]) &&
		xsocial.HandlePattern.MatchString(p[0]) && !strings.EqualFold(p[0], handle) && p[0] != "i"
}

// localBodyNameKey normalises a local-body name for matching: generic words
// (greater, city, municipal, corporation, municipality, town, panchayat) and
// non-letters removed, lower-cased.
func localBodyNameKey(expr string) string {
	return `lower(regexp_replace(regexp_replace(` + expr + `,'\m(greater|city|municipal|corporation|municipality|town|panchayat)\M','','gi'),'[^a-zA-Z]','','g'))`
}

// localBodyResolverVersion bumps when local-body name matching changes.
const localBodyResolverVersion = "lb-resolver-2"

func categoriesOrEmpty(c []string) []string {
	if c == nil {
		return []string{}
	}
	return c
}
