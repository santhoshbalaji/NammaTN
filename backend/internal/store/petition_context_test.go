package store

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// moneyFieldName matches a struct field or JSON name that could carry money.
var moneyFieldName = regexp.MustCompile(`(?i)amount|alloc|budget|crore|lakh|rupee|inr|cost|fund|spend|expend|price|fee|sanction|outlay|grant|money`)

// TestPetitionContextHasNoMoneyFields walks every type the context serializes:
// none may have a field that could carry an amount.
func TestPetitionContextHasNoMoneyFields(t *testing.T) {
	seen := map[reflect.Type]bool{}
	var walk func(reflect.Type, string)
	walk = func(ty reflect.Type, path string) {
		for ty.Kind() == reflect.Pointer || ty.Kind() == reflect.Slice || ty.Kind() == reflect.Array || ty.Kind() == reflect.Map {
			ty = ty.Elem()
		}
		if ty.Kind() != reflect.Struct || seen[ty] {
			return
		}
		seen[ty] = true
		for i := range ty.NumField() {
			f := ty.Field(i)
			tag := strings.Split(f.Tag.Get("json"), ",")[0]
			if moneyFieldName.MatchString(f.Name) || moneyFieldName.MatchString(tag) {
				t.Errorf("%s.%s (json %q) looks like a money field", path, f.Name, tag)
			}
			walk(f.Type, path+"."+f.Name)
		}
	}
	walk(reflect.TypeOf(PetitionContext{}), "PetitionContext")
	for _, want := range []reflect.Type{
		reflect.TypeOf(PetitionDecider{}), reflect.TypeOf(PetitionContextPanel{}), reflect.TypeOf(PetitionContextColumn{}),
		reflect.TypeOf(PetitionContextReport{}), reflect.TypeOf(PetitionContextLink{}), reflect.TypeOf(SimilarPetition{}),
	} {
		if !seen[want] {
			t.Errorf("walk did not reach %s", want)
		}
	}
}

func TestMoneyMention(t *testing.T) {
	for _, s := range []string{"Give ₹500 to each family", "Rs. 2 crore for roads", "Rs 500 pension", "10 lakh houses",
		"ரூ.500 உதவித்தொகை", "100 கோடி திட்டம்", "Pay 300 rupees"} {
		if !moneyMention.MatchString(s) {
			t.Errorf("moneyMention(%q) = false", s)
		}
	}
	for _, s := range []string{"More doctors at Karur PHC", "பேரூராட்சி", "திருவாரூர்", "கரூர் மருத்துவமனையில் மருத்துவர்கள்", "Officers should visit", "Repair the bus stand"} {
		if moneyMention.MatchString(s) {
			t.Errorf("moneyMention(%q) = true", s)
		}
	}
}

// twoCollectorDistricts are two districts with a collector on record.
func twoCollectorDistricts(t *testing.T, f *petitionFixture) [2]int {
	t.Helper()
	rows, err := f.pool.Query(context.Background(), `SELECT d.id FROM districts d WHERE EXISTS (SELECT 1 FROM district_collectors c
		WHERE c.name <> '' AND (c.district_id = d.id OR lower(trim(c.district)) = lower(trim(d.name)))) ORDER BY d.id LIMIT 2`)
	if err != nil {
		t.Fatalf("districts: %v", err)
	}
	defer rows.Close()
	var out [2]int
	n := 0
	for rows.Next() {
		if err := rows.Scan(&out[n]); err != nil {
			t.Fatal(err)
		}
		n++
	}
	if n < 2 {
		t.Skip("needs two districts with collectors on record")
	}
	return out
}

func roles(c *PetitionContext, role string) []PetitionDecider {
	out := []PetitionDecider{}
	for _, d := range c.Decides {
		if d.Role == role {
			out = append(out, d)
		}
	}
	return out
}

func TestPetitionContext(t *testing.T) {
	f := newPetitionFixture(t)
	ctx := context.Background()
	d := twoCollectorDistricts(t, f)
	author, other := f.user("Kavitha R"), f.user("Ravi")

	one := f.petition(author, "More doctors at the district hospital")
	wide := f.petition(other, "More doctors in every primary health centre")
	multi := f.petition(other, "Night doctors in two districts")
	held := f.petition(author, "Held health petition")
	merged := f.petition(author, "Merged health petition")
	money := f.petition(other, "Give Rs 500 crore to hospitals")
	f.exec(`UPDATE proposals SET district_id=$2, department_slug='health', topic='health' WHERE id=$1`, one, d[0])
	f.exec(`UPDATE proposals SET statewide=true, department_slug='health', topic='health' WHERE id=$1`, wide)
	f.exec(`UPDATE proposals SET statewide=true, department_slug='health', topic='health' WHERE id=$1`, multi)
	f.exec(`INSERT INTO proposal_districts (proposal_id, district_id) VALUES ($1,$2),($1,$3)`, multi, d[0], d[1])
	f.exec(`UPDATE proposals SET district_id=$2, department_slug='health', topic='health', visibility='hidden', hidden_reason='review' WHERE id=$1`, held, d[0])
	f.exec(`UPDATE proposals SET visibility='merged', merged_into_id=$2 WHERE id=$1`, merged, one)
	f.exec(`UPDATE proposals SET district_id=$2, department_slug='health', topic='health' WHERE id=$1`, money, d[0])

	// Reports: one public, one the reporter hid, one in a confidential category.
	mark := f.word + "report"
	var public, private, sensitive int
	for _, r := range []struct {
		id       *int
		category string
		public   bool
	}{{&public, "", true}, {&private, "", false}, {&sensitive, "women-safety", true}} {
		if err := f.pool.QueryRow(ctx, `INSERT INTO issues (title, department_slug, district_id, is_public, category_id)
			VALUES ($1, 'health', $2, $3, (SELECT id FROM issue_categories WHERE slug = NULLIF($4,''))) RETURNING id`,
			mark+" "+r.category, d[0], r.public, r.category).Scan(r.id); err != nil {
			t.Fatalf("issue: %v", err)
		}
	}
	t.Cleanup(func() {
		_, _ = f.pool.Exec(context.Background(), `DELETE FROM issues WHERE title LIKE $1 || '%'`, mark)
	})

	get := func(id int, viewer string, admin bool) (*PetitionContext, error) {
		t.Helper()
		return f.s.PetitionContext(ctx, id, viewer, admin)
	}
	must := func(id int) *PetitionContext {
		t.Helper()
		c, err := get(id, "", false)
		if err != nil {
			t.Fatalf("context %d: %v", id, err)
		}
		return c
	}

	// Held for review: 404 for anyone but its author and admins; merged: 404.
	if _, err := get(held, "", false); !errors.Is(err, ErrNotFound) {
		t.Errorf("held, anonymous: err = %v, want ErrNotFound", err)
	}
	if _, err := get(held, other, false); !errors.Is(err, ErrNotFound) {
		t.Errorf("held, another account: err = %v, want ErrNotFound", err)
	}
	if _, err := get(held, author, false); err != nil {
		t.Errorf("held, its author: %v", err)
	}
	if _, err := get(held, "", true); err != nil {
		t.Errorf("held, admin: %v", err)
	}
	if _, err := get(merged, "", true); !errors.Is(err, ErrNotFound) {
		t.Errorf("merged: err = %v, want ErrNotFound", err)
	}
	if _, err := get(2147483646, "", false); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing: err = %v, want ErrNotFound", err)
	}

	c := must(one)
	if got := roles(c, DeciderDepartment); len(got) != 1 || got[0].Link != "/departments/health" || !strings.HasPrefix(got[0].SourceURL, "https://") {
		t.Errorf("department = %+v", got)
	}
	if got := roles(c, DeciderMinister); len(got) == 0 || got[0].AsOf == "" || got[0].SourceURL == "" ||
		!strings.HasPrefix(got[0].Link, "/government/ministers/") {
		t.Errorf("ministers = %+v", got)
	}
	if got := roles(c, DeciderCollector); len(got) != 1 || got[0].Name == "" || !strings.HasPrefix(got[0].Link, "/districts/") {
		t.Errorf("single district: collectors = %+v, want one", got)
	}
	if got := roles(c, DeciderMLAs); len(got) != 1 || got[0].Count == 0 || !strings.HasPrefix(got[0].Link, "/assemblies?district=") {
		t.Errorf("single district: MLA list = %+v", got)
	}
	for _, p := range c.Panels {
		if p.AsOf == "" || !strings.HasPrefix(p.SourceURL, "https://") || p.Topic != "health" || len(p.Rows) != len(p.RowsLocal) {
			t.Errorf("panel %q: %+v", p.Title, p)
		}
		if len(p.Rows) > petitionContextRows {
			t.Errorf("panel %q has %d rows", p.Title, len(p.Rows))
		}
	}
	if len(c.Panels) == 0 || c.Panels[0].Title != "Government health facilities by type" {
		t.Errorf("health panels = %+v", c.Panels)
	}
	related := []int{}
	for _, p := range c.Petitions {
		related = append(related, p.ID)
		if p.ID == one || p.ID == held || p.ID == merged || p.ID == money {
			t.Errorf("related petitions include %d (itself, hidden, merged or about money): %v", p.ID, related)
		}
	}
	if len(c.Petitions) == 0 || len(c.Petitions) > 3 {
		t.Errorf("related petitions = %v", related)
	}
	reports := map[int]bool{}
	for _, r := range c.Reports {
		reports[r.ID] = true
	}
	if !reports[public] || reports[private] || reports[sensitive] {
		t.Errorf("reports = %+v; want %d, never %d (hidden) or %d (women safety)", c.Reports, public, private, sensitive)
	}
	if c.Links == nil || len(c.Links) != 0 {
		t.Errorf("links = %v, want []", c.Links)
	}

	// Statewide: no collector; the MLA entry is the whole state.
	c = must(wide)
	if got := roles(c, DeciderCollector); len(got) != 0 {
		t.Errorf("statewide: collectors = %+v, want none", got)
	}
	if got := roles(c, DeciderMLAs); len(got) != 1 || got[0].Link != "/assemblies" {
		t.Errorf("statewide: MLA list = %+v", got)
	}
	if len(c.Panels) < 2 || c.Panels[1].Columns[0].Label != "District" {
		t.Errorf("statewide: panels = %+v, want by type and by district", c.Panels)
	}

	// Several districts: one collector and one MLA list per district.
	c = must(multi)
	if got := roles(c, DeciderCollector); len(got) != 2 || got[0].Place == got[1].Place {
		t.Errorf("multi-district: collectors = %+v, want one per district", got)
	}
	if got := roles(c, DeciderMLAs); len(got) != 2 {
		t.Errorf("multi-district: MLA lists = %+v, want two", got)
	}

	// The serialized page never carries money, whatever the topic. ரூ is the
	// rupee only as "ரூ." or "ரூபாய்": inside a Tamil word it is a syllable, as in
	// கரூர் (Karur), திருவாரூர் (Thiruvarur) and பேரூராட்சி (town panchayat).
	moneyJSON := regexp.MustCompile(`₹|Rs\.?|crore|கோடி|ரூ(?:[^\p{Tamil}]|$)|ரூபா`)
	for _, topic := range []string{"health", "safety", "local-amenities", "water", ""} {
		f.exec(`UPDATE proposals SET topic=$2 WHERE id = ANY($1::int[])`, []int{one, wide, multi}, topic)
		for _, id := range []int{one, wide, multi} {
			raw, err := json.Marshal(must(id))
			if err != nil {
				t.Fatal(err)
			}
			text := string(raw)
			if m := moneyJSON.FindString(text); m != "" {
				t.Errorf("topic %q, petition %d: JSON carries %q", topic, id, m)
			}
			if strings.Contains(text, "@") {
				t.Errorf("topic %q, petition %d: JSON carries an email-like value", topic, id)
			}
		}
	}
}
