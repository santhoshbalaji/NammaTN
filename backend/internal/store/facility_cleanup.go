package store

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Display-name hygiene + exact-duplicate merge for the public facility map
// layers (police stations, government hospitals). Both passes run at boot and
// are idempotent, so a fresh OSM / Places re-sync gets cleaned again on the next
// start rather than drifting back into the citizen-facing map.
//
// The source data is community/importer sourced, so it arrives shouted
// ("ESIC HOSPITAL ARAKKONAM"), lowercased ("kanjanur police station"),
// double-spaced, and with a few recurring misspellings.

// FacilityStore owns cross-table facility data hygiene.
type FacilityStore struct {
	pool *pgxpool.Pool
}

func NewFacilityStore(pool *pgxpool.Pool) *FacilityStore {
	return &FacilityStore{pool: pool}
}

var (
	// Kept upper-cased: medical/administrative acronyms that would otherwise be
	// title-cased into "Esic" / "Phc".
	facilityAcronyms = map[string]bool{
		"esi": true, "esic": true, "phc": true, "uphc": true, "chc": true,
		"gh": true, "ps": true, "srmc": true, "hvf": true, "tb": true,
		"ent": true, "icu": true, "ccu": true, "ii": true, "iii": true, "iv": true,
	}
	// Kept lower-cased mid-name so a re-cased entry reads like the hand-entered
	// ones ("Office of Deputy Superintendent of Police"), never "Office Of ... Of".
	facilitySmallWords = map[string]bool{
		"of": true, "the": true, "and": true, "for": true, "in": true,
		"on": true, "at": true, "to": true, "a": true, "an": true,
	}
	// Chennai stations are named by code — B1, E6, T15, N4, W2 — keep them upper.
	facilityCodeRe = regexp.MustCompile(`^[a-z]{1,2}[0-9]{1,3}$`)
	// Only ASCII runs are re-cased; Tamil text in a name is left untouched.
	facilityWordRe = regexp.MustCompile(`[A-Za-z0-9]+`)

	reSuperintendent = regexp.MustCompile(`(?i)\bsuperitendent\b`)
	reGovernment     = regexp.MustCompile(`(?i)\bgoverment\b`)
	reHeadquarters   = regexp.MustCompile(`(?i)\bhead\s*quat\.?`)
	// Canonical-name helpers for the duplicate check.
	reNonAlnum = regexp.MustCompile(`[^a-z0-9]+`)
)

// NormalizeFacilityName cleans one display name: collapse whitespace, restore
// Title Case for entries that arrived entirely shouted or entirely lowercased
// (keeping acronyms and station codes upper), and fix known misspellings. A
// mixed-case name is assumed deliberate and only gets whitespace + spelling
// fixes. Idempotent: normalising an already-normal name is a no-op.
func NormalizeFacilityName(in string) string {
	out := strings.Join(strings.Fields(in), " ")
	if out == "" {
		return in
	}
	// Re-case only single-case strings, so "Govt Hospital, Kooram" is left alone.
	if out == strings.ToUpper(out) || out == strings.ToLower(out) {
		first := true
		out = facilityWordRe.ReplaceAllStringFunc(out, func(w string) string {
			lw := strings.ToLower(w)
			leading := first
			first = false
			switch {
			case facilityAcronyms[lw] || facilityCodeRe.MatchString(lw):
				return strings.ToUpper(w)
			case !leading && facilitySmallWords[lw]:
				return lw
			case len(w) == 1:
				return strings.ToUpper(w)
			default:
				return strings.ToUpper(w[:1]) + strings.ToLower(w[1:])
			}
		})
	}
	// Spelling fixes run after the re-casing so they survive it.
	out = reSuperintendent.ReplaceAllString(out, "Superintendent")
	out = reGovernment.ReplaceAllString(out, "Government")
	out = reHeadquarters.ReplaceAllString(out, "Headquarters")
	return out
}

// canonicalFacilityName is the comparison key for the duplicate check: lowercase,
// punctuation-free, with the abbreviations that vary between importers expanded
// so "Govt Hosp" and "Government Hospital" collapse to one key.
func canonicalFacilityName(in string) string {
	s := reNonAlnum.ReplaceAllString(strings.ToLower(in), " ")
	repl := [][2]string{
		{"govt", "government"}, {"goverment", "government"}, {"hosp", "hospital"},
		{"hqrs", "headquarters"}, {"hq", "headquarters"}, {"head quarters", "headquarters"},
		{"head quat", "headquarters"}, {"superitendent", "superintendent"},
	}
	for _, r := range repl {
		s = regexp.MustCompile(`\b`+r[0]+`\b`).ReplaceAllString(s, r[1])
	}
	return strings.Join(strings.Fields(s), " ")
}

// NormalizeFacilityNames rewrites police-station and hospital display names in
// place, touching only rows whose name actually changes. Returns the counts.
func (s *FacilityStore) NormalizeFacilityNames(ctx context.Context) (police int, hospitals int, err error) {
	for _, t := range []struct {
		table string
		count *int
	}{{"police_stations", &police}, {"hospitals", &hospitals}} {
		rows, qErr := s.pool.Query(ctx, `SELECT id, name FROM `+t.table)
		if qErr != nil {
			return police, hospitals, qErr
		}
		type row struct {
			id   int
			name string
		}
		var pending []row
		for rows.Next() {
			var r row
			if scanErr := rows.Scan(&r.id, &r.name); scanErr != nil {
				rows.Close()
				return police, hospitals, scanErr
			}
			if clean := NormalizeFacilityName(r.name); clean != r.name {
				pending = append(pending, row{r.id, clean})
			}
		}
		rows.Close()
		if rErr := rows.Err(); rErr != nil {
			return police, hospitals, rErr
		}
		for _, r := range pending {
			if _, uErr := s.pool.Exec(ctx, `UPDATE `+t.table+` SET name = $2 WHERE id = $1`, r.id, r.name); uErr != nil {
				return police, hospitals, uErr
			}
			*t.count++
		}
	}
	return police, hospitals, nil
}

// facilityNameRepairs undoes a regression from the first locality pass (#158):
// it rewrote a matched row from the canonical generic phrase, which discarded
// whatever else the name carried — a Tamil name, an apostrophe, a "Govt."
// period. AppendFacilityLocality no longer does that; these entries restore the
// handful of rows already rewritten on production, keyed by the damaged value so
// the pass is idempotent and a no-op on any database that never saw the bug.
// The restored rows flow through the fixed pass in the same boot.
var facilityNameRepairs = []struct{ table, damaged, original string }{
	{"police_stations", "Womens Police Station, Gingee", "Women's Police Station"},
	{"police_stations", "Womens Police Station, Thanjavur", "Women's Police Station"},
	{"hospitals", "Government Hospital, Belukkurichi", "Government Hospital - அரசு மருத்துவமணை"},
	{"hospitals", "Government Hospital, R.s.mangalam", "அரசு மருத்துவமனை ,Government Hospital"},
	{"hospitals", "Government Hospital, Vadakkupattu", "Government Hospital 🏥"},
	{"hospitals", "Government Primary Health Center, Ammoor", "Government Primary Health Center அரசினர் ஆரம்ப சுகாதார நிலையம்"},
	{"hospitals", "Government Primary Health Centre, Alukuli", "Government Primary Health Centre அரசு ஆரம்ப சுகாதார நிலையம்"},
	{"hospitals", "Govt Hospital, Annavasal", "Govt. Hospital"},
	{"hospitals", "Govt Hospital, Koliyanur", "Govt. hospital"},
	{"hospitals", "Govt Hospital, Thiruvarur", "Govt. Hospital"},
	{"hospitals", "Primary Health Center, Tiruchirappalli", "Primary Health Center, (நகர்ப்புற ஆரம்ப சுகாதார நிலையம்)"},
	{"hospitals", "Urban Primary Health Center, Madurai", "நகர்ப்புற ஆரம்ப சுகாதார மையம் (அருள்தாஸ்புரம்) Urban Primary Health Center"},
}

// RepairFacilityNames restores the rows listed above. Runs before the other
// passes so the restored value is what they then see.
func (s *FacilityStore) RepairFacilityNames(ctx context.Context) (int, error) {
	repaired := 0
	for _, r := range facilityNameRepairs {
		tag, err := s.pool.Exec(ctx,
			`UPDATE `+r.table+` SET name = $1 WHERE name = $2`, r.original, r.damaged)
		if err != nil {
			return repaired, err
		}
		repaired += int(tag.RowsAffected())
	}
	return repaired, nil
}

// Type-only names carried by the importers: a facility whose "name" says only
// what KIND of thing it is. There are ~50 police and ~156 hospital rows like
// this statewide, so the map otherwise shows a dozen identical "Police Station"
// / "Government Hospital" pins with nothing to tell them apart.
var (
	genericPoliceNames = []string{
		"police", "police station", "police booth", "police outpost", "police quarters",
		"police office", "city police office", "district police office",
		"women police station", "womens police station", "all women police station",
		"traffic police station", "west police station", "east police station",
		"north police station", "south police station",
		"sup", "superintendent of police",
	}
	genericHospitalNames = []string{
		"government hospital", "govt hospital", "government dispensary", "esi dispensary",
		"primary health centre", "primary health center",
		"government primary health centre", "government primary health center",
		"urban primary health centre", "urban primary health center",
		"community health centre", "community health center",
		"government secondary health centre", "government secondary health center",
		"district headquarters hospital", "government district headquarters hospital",
		"taluk hospital", "government taluk hospital",
		"health sub centre", "health sub center", "phc", "uphc", "chc",
	}
)

// genericNameSQL reduces a display name to the comparison key used against the
// lists above: letters and single spaces only ("Women's Police Station" →
// "womens police station").
const genericNameSQL = `regexp_replace(btrim(regexp_replace(lower(%s), '[^a-z ]', '', 'g')), '\s+', ' ', 'g')`

// AppendFacilityLocality gives type-only names a place, resolved spatially from
// the finest layer that contains the point: revenue village → taluk → district.
// (Chennai has no revenue villages, so its stations fall through to genuinely
// useful taluk names like Aminjikarai or Velachery.) Census classifiers are
// stripped, so "Madurai (m Corp.)" labels as "Madurai".
//
// Idempotent: once "Police Station" becomes "Police Station, Denad" its key no
// longer matches the generic list, so a later boot leaves it alone. Rows whose
// name already contains the locality, or that resolve to nothing, are skipped.
func (s *FacilityStore) AppendFacilityLocality(ctx context.Context) (police int, hospitals int, err error) {
	specs := []struct {
		table, point string
		generic      []string
		count        *int
	}{
		{"police_stations", "p.geom", genericPoliceNames, &police},
		{"hospitals", "ST_SetSRID(ST_MakePoint(p.longitude, p.latitude), 4326)", genericHospitalNames, &hospitals},
	}
	for _, spec := range specs {
		// The matched row is rewritten from the canonical rendering of its generic
		// phrase, so sloppy mixed-case entries ("All women police station",
		// "Police booth") come out correctly cased too — NormalizeFacilityName
		// already knows the acronym and small-word rules.
		display := make([]string, len(spec.generic))
		for i, k := range spec.generic {
			display[i] = NormalizeFacilityName(k)
		}
		q := `
			WITH gen AS (SELECT key, display FROM unnest($1::text[], $2::text[]) AS g(key, display)),
			loc AS (
			  SELECT p.id, gen.display, COALESCE(
			           (SELECT btrim(regexp_replace(v.name, '\s*\([^)]*\)\s*$', ''))
			              FROM villages v WHERE v.geom IS NOT NULL AND ST_Contains(v.geom, ` + spec.point + `) LIMIT 1),
			           (SELECT t.name FROM taluks t WHERE t.geom IS NOT NULL AND ST_Contains(t.geom, ` + spec.point + `) LIMIT 1),
			           (SELECT d.name FROM districts d WHERE d.geom IS NOT NULL AND ST_Contains(d.geom, ` + spec.point + `) LIMIT 1)
			         ) AS label
			    FROM ` + spec.table + ` p
			    JOIN gen ON gen.key = ` + fmt.Sprintf(genericNameSQL, "p.name") + `
			   WHERE ` + spec.point + ` IS NOT NULL
			     -- A name carrying non-ASCII text (its Tamil name, an emoji) is not a
			     -- bare type-only label: the key strips that text, so matching here
			     -- would rewrite the row and discard it.
			     AND p.name ~ '^[[:ascii:]]*$'
			)
			UPDATE ` + spec.table + ` p
			   SET name = CASE
			                -- Only swap in the canonical phrase when the row differs
			                -- from it by case/whitespace alone. Anything else the name
			                -- carries (an apostrophe, "Govt.") must survive.
			                WHEN lower(regexp_replace(btrim(p.name), '\s+', ' ', 'g')) = lower(loc.display)
			                THEN loc.display
			                ELSE regexp_replace(btrim(p.name), '\s+', ' ', 'g')
			              END || ', ' || loc.label
			  FROM loc
			 WHERE loc.id = p.id
			   AND loc.label IS NOT NULL AND btrim(loc.label) <> ''
			   AND position(lower(loc.label) in lower(p.name)) = 0`
		tag, execErr := s.pool.Exec(ctx, q, spec.generic, display)
		if execErr != nil {
			return police, hospitals, execErr
		}
		*spec.count = int(tag.RowsAffected())
	}
	return police, hospitals, nil
}

type facilityPoint struct {
	id       int
	name     string
	lat, lng float64
}

// dedupeRadiusMetres bounds the duplicate check: two rows only merge when they
// carry the SAME canonical name AND sit essentially on top of each other.
const dedupeRadiusMetres = 250

func metresApart(a, b facilityPoint) float64 {
	dLat := (a.lat - b.lat) * 111320
	dLng := (a.lng - b.lng) * 111320 * math.Cos(a.lat*math.Pi/180)
	return math.Hypot(dLat, dLng)
}

// DedupeFacilities merges EXACT duplicates only — rows sharing a canonical name
// within 250 m — keeping the lowest id and re-pointing every reference at it
// first (issues carry plain id columns with no FK, and a hospital delete would
// otherwise CASCADE its manager assignments away).
//
// It deliberately does NOT fuzzy-merge similar neighbours: a co-located
// "All Women Police Station" and "Police Station", a police booth beside its
// station, a blood bank inside a medical college, and a district Siddha hospital
// next to the allopathic headquarters hospital are all genuinely separate
// facilities that a similarity rule would silently destroy.
func (s *FacilityStore) DedupeFacilities(ctx context.Context) (int, error) {
	specs := []struct {
		table, sel string
		refs       [][2]string // {table, column} to re-point before delete
	}{
		{"police_stations",
			`SELECT id, name, ST_Y(geom), ST_X(geom) FROM police_stations WHERE geom IS NOT NULL`,
			[][2]string{{"issues", "police_station_id"}, {"police_assignments", "station_id"}}},
		{"hospitals",
			`SELECT id, name, latitude, longitude FROM hospitals WHERE latitude IS NOT NULL AND longitude IS NOT NULL`,
			[][2]string{{"issues", "hospital_id"}, {"hospital_manager_assignments", "hospital_id"}}},
	}
	merged := 0
	for _, spec := range specs {
		rows, err := s.pool.Query(ctx, spec.sel)
		if err != nil {
			return merged, err
		}
		groups := map[string][]facilityPoint{}
		for rows.Next() {
			var p facilityPoint
			if err := rows.Scan(&p.id, &p.name, &p.lat, &p.lng); err != nil {
				rows.Close()
				return merged, err
			}
			k := canonicalFacilityName(p.name)
			if k != "" {
				groups[k] = append(groups[k], p)
			}
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return merged, err
		}

		for _, g := range groups {
			if len(g) < 2 {
				continue
			}
			gone := map[int]bool{}
			for i := range g {
				if gone[g[i].id] {
					continue
				}
				for j := i + 1; j < len(g); j++ {
					if gone[g[j].id] || metresApart(g[i], g[j]) > dedupeRadiusMetres {
						continue
					}
					keep, drop := g[i], g[j]
					if drop.id < keep.id {
						keep, drop = drop, keep
					}
					if err := s.mergeFacility(ctx, spec.table, spec.refs, keep.id, drop.id); err != nil {
						// One bad pair must never stop boot — log and move on.
						slog.Warn("facility dedupe skipped", "table", spec.table, "keep", keep.id, "drop", drop.id, "err", err)
						continue
					}
					gone[drop.id] = true
					merged++
					slog.Info("merged duplicate facility", "table", spec.table, "name", keep.name, "kept", keep.id, "removed", drop.id)
				}
			}
		}
	}
	return merged, nil
}

// mergeFacility re-points every known reference from drop→keep, then deletes the
// duplicate, all in one transaction so a partial merge can never be committed.
func (s *FacilityStore) mergeFacility(ctx context.Context, table string, refs [][2]string, keep, drop int) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	for _, ref := range refs {
		// Drop rows that would collide with an identical row already on the
		// keeper (e.g. the same manager assigned to both), then re-point the rest.
		if _, err := tx.Exec(ctx,
			`DELETE FROM `+ref[0]+` a WHERE a.`+ref[1]+` = $2
			   AND EXISTS (SELECT 1 FROM `+ref[0]+` b WHERE b.`+ref[1]+` = $1 AND b.id <> a.id)
			   AND to_jsonb(a) - 'id' - '`+ref[1]+`' = (
			         SELECT to_jsonb(b) - 'id' - '`+ref[1]+`' FROM `+ref[0]+` b
			         WHERE b.`+ref[1]+` = $1 LIMIT 1)`, keep, drop); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE `+ref[0]+` SET `+ref[1]+` = $1 WHERE `+ref[1]+` = $2`, keep, drop); err != nil {
			return err
		}
	}
	// The official source link (TNGIS) moves to the keeper too. Without this the
	// newer, official copy was deleted with its link, and the older unofficial
	// copy survived unlinked (how three medical college hospitals were lost).
	if links, ok := facilitySourceLinks[table]; ok {
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT to_regclass($1) IS NOT NULL`, links[0]).Scan(&exists); err != nil {
			return err
		}
		if exists {
			if _, err := tx.Exec(ctx, `UPDATE `+links[0]+` SET `+links[1]+` = $1 WHERE `+links[1]+` = $2`, keep, drop); err != nil {
				return err
			}
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM `+table+` WHERE id = $1`, drop); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// facilitySourceLinks maps a facility table to its {links table, column}:
// source keys (primary key) of the official records each row stands for.
var facilitySourceLinks = map[string][2]string{
	"hospitals":       {"hospital_source_links", "hospital_id"},
	"police_stations": {"police_station_source_links", "station_id"},
}
