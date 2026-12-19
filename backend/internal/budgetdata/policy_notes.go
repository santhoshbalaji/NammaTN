package budgetdata

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// policy_note_candidates_<yyyy>_<yy>.json hold tables extracted from
// departments' annual Policy Notes (cms.tn.gov.in), one file per note year
// (the year in the file name is every row's noteYear). They are candidates
// only: the server imports them as pending and a staff member approves each
// against the PDF page before it is shown. Values are strings exactly as
// printed.
//
//go:embed policy_note_candidates_*.json
var policyNoteFS embed.FS

// officialTNURL accepts only https URLs on tn.gov.in or a subdomain of it.
func officialTNURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil {
		return false
	}
	h := strings.ToLower(u.Hostname())
	return h == "tn.gov.in" || strings.HasSuffix(h, ".tn.gov.in")
}

// PolicyNoteCandidates returns the embedded candidates of every year, oldest
// year first and in file order, each validated.
func PolicyNoteCandidates() ([]PolicyNoteCandidate, error) {
	var all []PolicyNoteCandidate
	err := readYearFiles(policyNoteFS, "policy_note_candidates_", func(name, year string, raw []byte) error {
		var cs []PolicyNoteCandidate
		if err := json.Unmarshal(raw, &cs); err != nil {
			return fmt.Errorf("decode %s: %w", name, err)
		}
		for _, c := range cs {
			if c.NoteYear != year {
				return fmt.Errorf("%s: %q has noteYear %q, want %q", name, c.Title, c.NoteYear, year)
			}
			if err := c.Validate(); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
		}
		all = append(all, cs...)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return all, nil
}

// PolicyNoteCode is the file code of a Policy Note URL, which stays the same
// from one year's edition to the next: ".../police_e_pn_2026_27.pdf" → "police".
func PolicyNoteCode(noteURL string) string {
	f := noteURL[strings.LastIndex(noteURL, "/")+1:]
	if i := strings.Index(f, "_e_pn"); i > 0 {
		return f[:i]
	}
	return strings.TrimSuffix(f, ".pdf")
}

// PolicyNoteCandidate is one extracted table, as imported.
type PolicyNoteCandidate struct {
	DepartmentSlug     string     `json:"departmentSlug"`
	NoteURL            string     `json:"noteUrl"`
	NoteYear           string     `json:"noteYear"`
	PDFPage            int        `json:"pdfPage"`
	PDFPageEnd         int        `json:"pdfPageEnd"`
	PrintedPage        string     `json:"printedPage"`
	Title              string     `json:"title"`
	TitleIsDescriptive bool       `json:"titleIsDescriptive"`
	Unit               string     `json:"unit"`
	Period             string     `json:"period"`
	Scope              string     `json:"scope"`
	Columns            []string   `json:"columns"`
	Rows               [][]string `json:"rows"`
	Notes              string     `json:"notes"`
	SourceText         string     `json:"sourceText"`
	Checks             string     `json:"checks"`
}

// Validate rejects a malformed candidate before it reaches the queue.
func (c PolicyNoteCandidate) Validate() error {
	switch {
	case c.DepartmentSlug == "" || c.Title == "" || c.NoteYear == "":
		return errors.New("departmentSlug, title and noteYear are required")
	case !officialTNURL(c.NoteURL):
		return fmt.Errorf("noteUrl %q is not an official tn.gov.in https URL", c.NoteURL)
	case c.PDFPage < 1 || (c.PDFPageEnd != 0 && c.PDFPageEnd < c.PDFPage):
		return fmt.Errorf("%s: bad page range %d–%d", c.Title, c.PDFPage, c.PDFPageEnd)
	case len(c.Columns) == 0 || len(c.Rows) == 0:
		return fmt.Errorf("%s: no columns or rows", c.Title)
	}
	for i, r := range c.Rows {
		if len(r) != len(c.Columns) {
			return fmt.Errorf("%s: row %d has %d cells for %d columns", c.Title, i+1, len(r), len(c.Columns))
		}
	}
	return nil
}

// Key identifies a candidate across re-imports: the note, its page and title.
func (c PolicyNoteCandidate) Key() string {
	return fmt.Sprintf("%s#page=%d|%s", c.NoteURL, c.PDFPage, strings.ToLower(strings.TrimSpace(c.Title)))
}

// Hash covers everything a reviewer checks; a change sends it back to pending.
func (c PolicyNoteCandidate) Hash() string {
	b, _ := json.Marshal([]any{c.DepartmentSlug, c.NoteURL, c.NoteYear, c.PDFPage, c.PDFPageEnd, c.PrintedPage, c.Title,
		c.TitleIsDescriptive, c.Unit, c.Period, c.Scope, c.Columns, c.Rows, c.Notes})
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
