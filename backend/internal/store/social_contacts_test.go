package store

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"nammatn/backend/internal/livecontacts"
)

const fixtureWithheldContact = "+911000000142"

func setTestWithheldContacts(t *testing.T) {
	t.Helper()
	matcher, err := livecontacts.NewWithheldPhoneMatcher(
		"000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f",
		"643095685777dde1207b60f8c8190dde9e35c32556da6805f1d85fe1889eaf16",
		map[string]string{"e10d26ea027d59e9fb7dcb31cee88119999ab23c89dfa28c1e2c73bfaebc8538": "2026-01-01"},
	)
	if err != nil {
		t.Fatal(err)
	}
	previous := isWithheldPhone
	isWithheldPhone = matcher.Matches
	t.Cleanup(func() { isWithheldPhone = previous })
}

func contactFixture() OfficialContactChannel {
	return OfficialContactChannel{ID: "complaints", Kind: "email", Label: "Complaint office", Value: "complaints@agency.gov.test", Purpose: "grievance", SourceURL: "https://agency.gov.test/contact", EvidenceNote: "The official contact page explicitly accepts complaints at this address.", VerificationStatus: "verified", Active: true}
}

func TestOfficialContactValidation(t *testing.T) {
	setTestWithheldContacts(t)
	for i, tc := range []struct {
		kind, value string
		valid       bool
	}{
		{"phone", "1234", true}, {"phone", "18000000000", true}, {"phone", "18600000000", true},
		{"phone", "+12025550110", true}, {"phone", "10000000", false},
		{"whatsapp", "+12025550111", true}, {"whatsapp", "1234", false},
		{"email", "fixture@agency.gov.test", true}, {"email", "a@b.test?body=private", false},
		{"email", "a@b.test\r\nBcc:other@b.test", false}, {"email", "a@b.test,b@b.test", false},
		{"portal", "https://agency.gov.test/complaints", true}, {"portal", "javascript:alert(1)", false},
		{"postal", "10 Fixture Road, Example District", true},
	} {
		t.Run(fmt.Sprintf("case-%d", i+1), func(t *testing.T) {
			c := contactFixture()
			c.Kind, c.Value = tc.kind, tc.value
			if err := validateOfficialContacts([]OfficialContactChannel{c}); (err == nil) != tc.valid {
				t.Fatalf("accepted = %v, want %v", err == nil, tc.valid)
			}
		})
	}
	c := contactFixture()
	if err := validateOfficialContacts([]OfficialContactChannel{c, c}); err == nil {
		t.Fatal("duplicate contacts accepted")
	}
	w := contactFixture()
	w.Kind, w.Value = "phone", fixtureWithheldContact
	if err := validateOfficialContacts([]OfficialContactChannel{w}); err == nil || !strings.Contains(err.Error(), "withheld") {
		t.Fatal("validation did not reject the withheld number")
	}
	if got := withoutWithheldContacts([]OfficialContactChannel{w, contactFixture()}); len(got) != 1 || got[0].Kind != "email" {
		t.Fatal("seed filter did not retain only the email channel")
	}
	c.SourceURL = "https://x.com/Fixture"
	if err := validateOfficialContacts([]OfficialContactChannel{c}); err == nil {
		t.Fatal("X profile treated as primary contact evidence")
	}
}

func TestOfficialContactConfirmation(t *testing.T) {
	c := contactFixture()
	if err := confirmOfficialContacts([]OfficialContactChannel{c}, nil); err == nil {
		t.Fatal("new channel verified without confirmation")
	}
	c.VerifyNow = true
	current := []OfficialContactChannel{c}
	if err := confirmOfficialContacts(current, nil); err != nil {
		t.Fatal(err)
	}
	if current[0].VerifiedAt == nil || current[0].VerifyNow {
		t.Fatal("verification was not server stamped or transient flag persisted")
	}
	old := append([]OfficialContactChannel{}, current...)
	forged := time.Now().Add(365 * 24 * time.Hour)
	current[0].VerifiedAt = &forged
	if err := confirmOfficialContacts(current, old); err != nil || !current[0].VerifiedAt.Equal(*old[0].VerifiedAt) {
		t.Fatal("client replaced a verification timestamp")
	}
	for _, field := range []string{"value", "purpose", "label", "instructions", "source"} {
		changed := []OfficialContactChannel{old[0]}
		switch field {
		case "value":
			changed[0].Value = "different@agency.gov.test"
		case "purpose":
			changed[0].Purpose = "emergency"
		case "label":
			changed[0].Label = "Different office"
		case "instructions":
			changed[0].Instructions = "Send private documents"
		case "source":
			changed[0].SourceURL = "https://other.gov.test/"
		}
		if err := confirmOfficialContacts(changed, old); err == nil {
			t.Fatalf("changed %s kept verification without a source check", field)
		}
	}
}

func TestSocialDirectoryContactsPersistIndependentlyOfX(t *testing.T) {
	s := directoryFixture(t)
	ctx := context.Background()
	in := directoryAgency()
	in.Handle = ""
	in.VerificationStatus = "unresolved"
	in.VerifyNow = false
	c := contactFixture()
	c.VerifyNow = true
	in.Contacts = []OfficialContactChannel{c}
	a, err := s.SaveAgency(ctx, in, socialAdminID)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Contacts) != 1 || a.Contacts[0].VerifiedAt == nil || a.VerifiedAt != nil {
		t.Fatal("contact was not verified independently of the agency")
	}
	hs, _ := s.Handles(ctx)
	if len(hs) != 0 {
		t.Fatal("a contact channel enabled an X mapping")
	}
	d, err := s.Directory(ctx)
	if err != nil || len(d.Agencies) != 1 || len(d.Agencies[0].Contacts) != 1 || d.Agencies[0].Contacts[0].Value != c.Value {
		t.Fatalf("contact not persisted: %v", err)
	}
	h, err := s.AgencyHistory(ctx, a.ID)
	if err != nil || len(h) != 1 || len(h[0].Snapshot.Contacts) != 1 {
		t.Fatal("contact missing from audit history")
	}
	a.Contacts[0].Value = "changed@agency.gov.test"
	if _, err = s.SaveAgency(ctx, SocialAgencySave{SocialAgency: a}, socialAdminID); err == nil {
		t.Fatal("changed verified destination saved without confirmation")
	}
}

func TestStoredWithheldContactsAreFilteredOnRead(t *testing.T) {
	s := directoryFixture(t)
	setTestWithheldContacts(t)
	ctx := context.Background()
	visible := contactFixture()
	withheld := visible
	withheld.ID, withheld.Kind, withheld.Value = "fixture-phone", "phone", fixtureWithheldContact
	raw, err := json.Marshal(SocialAgency{Name: "Fixture agency", Contacts: []OfficialContactChannel{withheld, visible}})
	if err != nil {
		t.Fatal(err)
	}
	// Insert behind validation and leave the stored data unscrubbed.
	var id int
	if err = s.pool.QueryRow(ctx, `INSERT INTO social_x_agencies(data) VALUES($1) RETURNING id`, raw).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if _, err = s.pool.Exec(ctx, `INSERT INTO social_x_agency_history(agency_id,revision,action,snapshot) VALUES($1,1,'created',$2)`, id, raw); err != nil {
		t.Fatal(err)
	}
	d, err := s.Directory(ctx)
	if err != nil || len(d.Agencies) != 1 || d.Agencies[0].ID != id {
		t.Fatal("expected the fixture agency in the directory")
	}
	if contacts := d.Agencies[0].Contacts; len(contacts) != 1 || contacts[0].ID != visible.ID {
		t.Fatal("directory did not retain only the visible contact")
	}
	h, err := s.AgencyHistory(ctx, id)
	if err != nil || len(h) != 1 {
		t.Fatal("expected one fixture agency snapshot")
	}
	if contacts := h[0].Snapshot.Contacts; len(contacts) != 1 || contacts[0].ID != visible.ID {
		t.Fatal("history did not retain only the visible contact")
	}
}

// A withheld number already stored (an older seed, or an admin-edited record
// the seed never overwrites) is scrubbed from the record and its history;
// other channels keep their order.
func TestScrubWithheldContacts(t *testing.T) {
	s := directoryFixture(t)
	setTestWithheldContacts(t)
	ctx := context.Background()
	in := directoryAgency()
	in.Handle = ""
	in.VerificationStatus = "unresolved"
	in.VerifyNow = false
	first, phone, last := contactFixture(), contactFixture(), contactFixture()
	first.ID, first.Value = "first", "first@agency.gov.test"
	phone.ID, phone.Kind, phone.Value, phone.Purpose = "phone", "phone", "+911000000143", "enquiry"
	last.ID, last.Value = "last", "last@agency.gov.test"
	for _, c := range []*OfficialContactChannel{&first, &phone, &last} {
		c.VerifyNow = true
	}
	in.Contacts = []OfficialContactChannel{first, phone, last}
	a, err := s.SaveAgency(ctx, in, socialAdminID)
	if err != nil {
		t.Fatal(err)
	}
	// Plant the withheld number behind validation, as legacy data would hold it.
	for _, item := range []struct{ query, value string }{
		{`UPDATE social_x_agencies SET data=jsonb_set(data,'{contacts,1,value}',to_jsonb($2::text)) WHERE id=$1`, "+91 10000-00142"},
		{`UPDATE social_x_agency_history SET snapshot=jsonb_set(snapshot,'{contacts,1,value}',to_jsonb($2::text)) WHERE agency_id=$1`, fixtureWithheldContact},
	} {
		if _, err = s.pool.Exec(ctx, item.query, a.ID, item.value); err != nil {
			t.Fatal(err)
		}
	}
	// An empty array and an array whose only entry is withheld are both valid.
	if _, err := s.pool.Exec(ctx, `INSERT INTO social_x_agencies(data)
		VALUES ('{"contacts":[]}'), (jsonb_build_object('contacts',
			jsonb_build_array(jsonb_build_object('value',$1::text))))`, fixtureWithheldContact); err != nil {
		t.Fatal(err)
	}

	n, err := ScrubWithheldContacts(ctx, s.pool)
	if err != nil || n != 3 {
		t.Fatalf("scrubbed %d rows: %v", n, err)
	}
	var remaining int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM social_x_agencies WHERE data->'contacts'='[]'::jsonb`).Scan(&remaining); err != nil || remaining != 2 {
		t.Fatalf("expected two empty contact arrays, got %d: %v", remaining, err)
	}
	for _, query := range []string{
		`SELECT data->'contacts' FROM social_x_agencies WHERE id=$1`,
		`SELECT snapshot->'contacts' FROM social_x_agency_history WHERE agency_id=$1`,
	} {
		var cs []OfficialContactChannel
		if err = s.pool.QueryRow(ctx, query, a.ID).Scan(&cs); err != nil {
			t.Fatal(err)
		}
		if len(cs) != 2 || cs[0].ID != "first" || cs[1].ID != "last" {
			t.Fatal("scrub did not preserve the stored order of visible contacts")
		}
	}
	if n, err = ScrubWithheldContacts(ctx, s.pool); err != nil || n != 0 {
		t.Fatalf("second scrub changed %d rows: %v", n, err)
	}
}

func TestWithheldContactAdminSaveAndSeed(t *testing.T) {
	s := directoryFixture(t)
	ctx := context.Background()
	setTestWithheldContacts(t)

	in := directoryAgency()
	in.Handle = ""
	in.VerificationStatus = "unresolved"
	in.VerifyNow = false
	phone := contactFixture()
	phone.ID, phone.Kind, phone.Value = "fixture-phone", "phone", fixtureWithheldContact
	in.Contacts = []OfficialContactChannel{phone, contactFixture()}
	if _, err := s.SaveAgency(ctx, in, socialAdminID); err == nil || !strings.Contains(err.Error(), "withheld") {
		t.Fatalf("admin save did not reject the withheld fixture: %v", err)
	}

	in.SeedKey = "fixture-withheld-contact"
	seed, err := json.Marshal(SocialDirectory{Agencies: []SocialAgency{in.SocialAgency}})
	if err != nil {
		t.Fatal(err)
	}
	previous := socialDirectorySeed
	socialDirectorySeed = seed
	t.Cleanup(func() { socialDirectorySeed = previous })
	if n, err := s.SeedSocialDirectory(ctx); err != nil || n != 1 {
		t.Fatalf("seeded %d agencies: %v", n, err)
	}
	var contacts []OfficialContactChannel
	if err = s.pool.QueryRow(ctx, `SELECT data->'contacts' FROM social_x_agencies WHERE seed_key=$1`, in.SeedKey).Scan(&contacts); err != nil {
		t.Fatal(err)
	}
	if len(contacts) != 1 || contacts[0].ID != "complaints" {
		t.Fatal("seed did not drop only the withheld fixture")
	}
}

func TestSocialDirectorySeedContactEvidence(t *testing.T) {
	var seed SocialDirectory
	if err := json.Unmarshal(socialDirectorySeed, &seed); err != nil {
		t.Fatal(err)
	}
	placeholderPhone := "+91" + strings.Repeat("9", 10)
	channels, dvacUnits := 0, 0
	for _, a := range seed.Agencies {
		if a.SourceReview == nil || a.SourceReview.CheckedAt.IsZero() {
			t.Fatalf("missing per-agency source review: %s", a.SeedKey)
		}
		for _, c := range a.Contacts {
			channels++
			if c.VerificationStatus == "verified" && (c.VerifiedAt == nil || c.SourceURL == "" || c.EvidenceNote == "") {
				t.Fatalf("missing contact evidence: %s / %s", a.SeedKey, c.ID)
			}
			if c.Value == "webadmin@tn.gov.in" || c.Value == "police@tncctns.gov.in" || c.Value == placeholderPhone || strings.Contains(strings.ToLower(c.Label), "residence") {
				t.Fatalf("placeholder or unrelated contact imported: %s", a.SeedKey)
			}
		}
		if strings.HasPrefix(a.SeedKey, "tn-dvac-") {
			dvacUnits++
			kinds := map[string]bool{}
			for _, c := range a.Contacts {
				if c.Purpose == "grievance" {
					kinds[c.Kind] = true
				}
			}
			if !kinds["phone"] || !kinds["email"] || !kinds["postal"] {
				t.Fatalf("DVAC detachment missing official complaint channels: %s", a.SeedKey)
			}
		}
	}
	if channels < 400 || dvacUnits != 44 {
		t.Fatalf("unexpected contact coverage: %d channels / %d DVAC units", channels, dvacUnits)
	}
}
