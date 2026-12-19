package livecontacts

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"maps"
	"strings"
)

// withheldHashes maps the HMAC of each national 10-digit number to the date
// its holder asked for removal. Matching numbers are withheld from public results.
var withheldHashes = map[string]string{
	"2f43b6bda250f1173b9f4404c4cbd7ed270da3de42d83e93d968d4a3ce08e4e3": "2026-11-24",
	"85184f4ee8e9bb7fb988345d951388f9dbe204a01100375c0fad11c9d8ac508e": "2026-11-27",
}

const withheldPhoneCanary = "83874b2362dfe2cca4154fd96d8e4874ddd2f07867232cbe19b1fe91027c2023"

var withheldPhoneMatcher *WithheldPhoneMatcher

// ConfigureWithheldPhones enables the keyed list after validating the boot key.
// Call it before starting the server or seeding the directory.
func ConfigureWithheldPhones(keyHex string) error {
	var err error
	withheldPhoneMatcher, err = NewWithheldPhoneMatcher(keyHex, withheldPhoneCanary, withheldHashes)
	return err
}

// WithheldPhoneMatcher checks a keyed list of withheld national phone numbers.
// A nil matcher has no matches.
type WithheldPhoneMatcher struct {
	key    []byte
	hashes map[string]string
}

// NewWithheldPhoneMatcher validates the key against the digest of the canary
// before accepting the hash list.
func NewWithheldPhoneMatcher(keyHex, canary string, hashes map[string]string) (*WithheldPhoneMatcher, error) {
	if keyHex == "" {
		return nil, errors.New("withheld phones: key MISSING")
	}
	key, err := hex.DecodeString(keyHex)
	if err != nil || len(key) != 32 {
		return nil, errors.New("withheld phones: key must be 32 bytes encoded as hex")
	}
	if !hmac.Equal([]byte(phoneDigest(key, "0000000000")), []byte(canary)) {
		return nil, errors.New("withheld phones: key canary mismatch")
	}
	return &WithheldPhoneMatcher{key: key, hashes: maps.Clone(hashes)}, nil
}

func phoneDigest(key []byte, digits string) string {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(digits))
	return hex.EncodeToString(mac.Sum(nil))
}

// Matches reports whether s contains a number on the keyed list. Strip
// non-ASCII digits and check each 10-digit window to handle prefixes,
// punctuation, and fields containing several numbers.
func (m *WithheldPhoneMatcher) Matches(s string) bool {
	if m == nil {
		return false
	}
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, s)
	for i := 0; i+10 <= len(digits); i++ {
		if _, ok := m.hashes[phoneDigest(m.key, digits[i:i+10])]; ok {
			return true
		}
	}
	return false
}

// IsWithheldPhone reports whether s contains a withheld phone number.
func IsWithheldPhone(s string) bool {
	return withheldPhoneMatcher.Matches(s)
}

// WithholdContacts drops every contact row that lists a withheld number. The
// whole row goes, email included: a row that pins someone's phone on the
// wrong post can't be trusted for its other details either. The input (often
// a cached slice) is never modified.
func WithholdContacts(cs []Contact) []Contact {
	keep := true
	for _, c := range cs {
		if IsWithheldPhone(c.Phone) {
			keep = false
			break
		}
	}
	if keep {
		return cs
	}
	out := make([]Contact, 0, len(cs))
	for _, c := range cs {
		if !IsWithheldPhone(c.Phone) {
			out = append(out, c)
		}
	}
	return out
}
