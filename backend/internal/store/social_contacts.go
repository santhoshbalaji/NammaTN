package store

import (
	"context"
	"encoding/json"
	"fmt"
	"net/mail"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"nammatn/backend/internal/livecontacts"
)

// Contact channels are published destinations for manual use. They never grant
// permission to transmit a report, and are not consumed by the X publisher.
type OfficialContactChannel struct {
	ID                 string     `json:"id"`
	Kind               string     `json:"kind"`
	Label              string     `json:"label"`
	Value              string     `json:"value"`
	Purpose            string     `json:"purpose"`
	Instructions       string     `json:"instructions"`
	SourceURL          string     `json:"sourceUrl"`
	EvidenceNote       string     `json:"evidenceNote"`
	VerificationStatus string     `json:"verificationStatus"`
	VerifiedAt         *time.Time `json:"verifiedAt,omitempty"`
	Active             bool       `json:"active"`
	VerifyNow          bool       `json:"verifyNow,omitempty"`
}

// A source check is an audit observation, not a statement that an account is
// controlled by the government or that a phone/email has been live-tested.
type SocialSourceReview struct {
	CheckedAt time.Time `json:"checkedAt"`
	Outcome   string    `json:"outcome"`
	Note      string    `json:"note"`
}

// Directory reads and writes share the live contact matcher.
var isWithheldPhone = livecontacts.IsWithheldPhone

var contactIDPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,100}$`)
var contactPhonePattern = regexp.MustCompile(`^(\+[1-9][0-9]{7,14}|[0-9]{3,6}|18[06]0[0-9]{6,9})$`)
var contactWhatsAppPattern = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)

func validateOfficialContacts(contacts []OfficialContactChannel) error {
	if len(contacts) > 24 {
		return fmt.Errorf("keep at most 24 contact channels per agency")
	}
	ids := map[string]bool{}
	destinations := map[string]bool{}
	for i := range contacts {
		c := &contacts[i]
		c.Label, c.Value = strings.TrimSpace(c.Label), strings.TrimSpace(c.Value)
		c.SourceURL = strings.TrimSpace(c.SourceURL)
		if isWithheldPhone(c.Value) {
			return fmt.Errorf("this number has been withheld at its holder's request and cannot be published")
		}
		if !contactIDPattern.MatchString(c.ID) || ids[c.ID] {
			return fmt.Errorf("contact channels need distinct stable IDs")
		}
		ids[c.ID] = true
		if c.Label == "" || len(c.Label) > 200 || len(c.Instructions) > 1500 || len(c.EvidenceNote) > 1200 || len(c.Value) > 1000 {
			return fmt.Errorf("provide a contact label and keep contact details within their limits")
		}
		switch c.Purpose {
		case "grievance", "enquiry", "emergency", "information":
		default:
			return fmt.Errorf("select whether the channel is for grievances, enquiries, emergencies or information")
		}
		switch c.Kind {
		case "phone":
			if !contactPhonePattern.MatchString(c.Value) {
				return fmt.Errorf("phone contacts require an international number, a 3–6 digit helpline or an Indian 1800/1860 service number; put extensions in instructions")
			}
		case "whatsapp":
			if !contactWhatsAppPattern.MatchString(c.Value) {
				return fmt.Errorf("WhatsApp contacts require an international phone number explicitly published for WhatsApp")
			}
		case "email":
			address, err := mail.ParseAddress(c.Value)
			if err != nil || address.Address != c.Value || strings.ContainsAny(c.Value, "\r\n,;?&#") || !strings.Contains(c.Value, ".") {
				return fmt.Errorf("provide one email address, without a display name or message parameters")
			}
		case "portal":
			if !validSocialHTTPS(c.Value) {
				return fmt.Errorf("contact portals require an HTTPS URL")
			}
		case "postal":
			if len(c.Value) < 10 {
				return fmt.Errorf("provide the complete published postal address")
			}
		default:
			return fmt.Errorf("select a valid contact channel type")
		}
		key := c.Kind + ":" + strings.ToLower(c.Value)
		if destinations[key] {
			return fmt.Errorf("combine duplicate destinations within an agency into one contact channel")
		}
		destinations[key] = true
		if !validSocialHTTPS(c.SourceURL) {
			return fmt.Errorf("every contact channel needs an HTTPS evidence source")
		}
		switch c.VerificationStatus {
		case "verified":
			u, _ := url.Parse(c.SourceURL)
			host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
			if strings.TrimSpace(c.EvidenceNote) == "" || host == "x.com" || host == "twitter.com" || host == "wa.me" {
				return fmt.Errorf("verified contacts require a primary website source and an explanation of its published purpose")
			}
		case "candidate":
			c.VerifiedAt = nil
		default:
			return fmt.Errorf("contact verification must be verified or candidate")
		}
	}
	return nil
}

func confirmOfficialContacts(current, previous []OfficialContactChannel) error {
	old := map[string]OfficialContactChannel{}
	for _, c := range previous {
		old[c.ID] = c
	}
	for i := range current {
		c := &current[i]
		before := old[c.ID]
		if c.VerificationStatus == "verified" {
			if c.VerifyNow {
				now := time.Now().UTC()
				c.VerifiedAt = &now
			} else if before.VerificationStatus != "verified" || before.VerifiedAt == nil || before.Kind != c.Kind || before.Value != c.Value || before.SourceURL != c.SourceURL || before.Purpose != c.Purpose || before.Label != c.Label || before.Instructions != c.Instructions || before.EvidenceNote != c.EvidenceNote {
				return fmt.Errorf("confirm the official source and intended purpose before verifying or changing contact %q", c.Label)
			} else {
				c.VerifiedAt = before.VerifiedAt
			}
		}
		c.VerifyNow = false
	}
	return nil
}

// withoutWithheldContacts drops channels listing a withheld number on import
// and read, including when a stored record has yet to be scrubbed.
func withoutWithheldContacts(cs []OfficialContactChannel) []OfficialContactChannel {
	out := cs[:0:0]
	for _, c := range cs {
		if !isWithheldPhone(c.Value) {
			out = append(out, c)
		}
	}
	return out
}

// ScrubWithheldContacts removes withheld numbers from every stored agency
// record and its history snapshots, including administrator-edited records
// that the seed never overwrites. Idempotent; a no-op once clean.
func ScrubWithheldContacts(ctx context.Context, pool *pgxpool.Pool) (int64, error) {
	var total int64
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		for _, q := range []struct{ table, column string }{
			{"social_x_agencies", "data"},
			{"social_x_agency_history", "snapshot"},
		} {
			n, err := scrubWithheldContactRows(ctx, tx, q.table, q.column)
			if err != nil {
				return fmt.Errorf("%s: %w", q.table, err)
			}
			total += n
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return total, nil
}

func scrubWithheldContactRows(ctx context.Context, tx pgx.Tx, table, column string) (int64, error) {
	// Lock candidates until the updates commit so a concurrent write cannot
	// replace the contacts between the read and the scrub. Read values as text
	// exactly as the old SQL filter did, while preserving the full JSON entries.
	rows, err := tx.Query(ctx, `SELECT id, `+column+`->'contacts',
		ARRAY(SELECT COALESCE(c.value->>'value','')
			FROM jsonb_array_elements(`+column+`->'contacts') WITH ORDINALITY c
			ORDER BY c.ordinality)
		FROM `+table+`
		WHERE jsonb_typeof(`+column+`->'contacts')='array'
		ORDER BY id FOR UPDATE`)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	type update struct {
		id       int64
		contacts []json.RawMessage
	}
	var updates []update
	for rows.Next() {
		var id int64
		var raw []byte
		var values []string
		if err := rows.Scan(&id, &raw, &values); err != nil {
			return 0, err
		}
		var contacts []json.RawMessage
		if err := json.Unmarshal(raw, &contacts); err != nil {
			return 0, err
		}
		kept := contacts[:0]
		for i, value := range values {
			if !isWithheldPhone(value) {
				kept = append(kept, contacts[i])
			}
		}
		if len(kept) != len(contacts) {
			updates = append(updates, update{id, kept})
		}
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}

	for _, u := range updates {
		if _, err := tx.Exec(ctx, `UPDATE `+table+`
			SET `+column+`=jsonb_set(`+column+`,'{contacts}',$2::jsonb) WHERE id=$1`, u.id, u.contacts); err != nil {
			return 0, err
		}
	}
	return int64(len(updates)), nil
}
