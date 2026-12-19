package store

import (
	"context"
	"fmt"
	"sort"
)

// Delivery stages of a commitment. A commitment reaches a stage only when a
// dated official document (G.O., Gazette, Assembly statement, budget speech,
// government press release, official statistics) supports it. The party
// manifesto establishes the pledge itself, never its delivery. There is no
// grade: a stage says what can be proved, not how well a government is doing.
const (
	StagePledged    = "pledged"
	StageAnnounced  = "announced"
	StageFunded     = "funded"
	StageOrdered    = "ordered"
	StageLaunched   = "launched"
	StageDelivering = "delivering"
)

// DeliveryStages in order, earliest first.
var DeliveryStages = []string{StagePledged, StageAnnounced, StageFunded, StageOrdered, StageLaunched, StageDelivering}

func stageIndex(s string) int {
	for i, v := range DeliveryStages {
		if v == s {
			return i
		}
	}
	return 0
}

// CommitmentEvidence is one dated official document that supports a stage.
type CommitmentEvidence struct {
	ID           int64  `json:"id"`
	CommitmentID int    `json:"commitmentId"`
	Stage        string `json:"stage"`
	Date         string `json:"date"` // YYYY-MM-DD
	Summary      string `json:"summary"`
	Publisher    string `json:"publisher"`
	URL          string `json:"url"`
	// Coverage is "full" when the document is about the pledge as a whole and
	// "partial" when it covers only part of it (one component, one area, a
	// first phase).
	Coverage string `json:"coverage"`
}

// EnsureEvidenceSchema adds the evidence table and the "government's version"
// columns on commitments.
func (s *ProgressStore) EnsureEvidenceSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		ALTER TABLE commitments ADD COLUMN IF NOT EXISTS gov_version TEXT NOT NULL DEFAULT '';
		ALTER TABLE commitments ADD COLUMN IF NOT EXISTS gov_version_url TEXT NOT NULL DEFAULT '';
		CREATE TABLE IF NOT EXISTS commitment_evidence (
			id            BIGSERIAL PRIMARY KEY,
			commitment_id INTEGER NOT NULL REFERENCES commitments (id) ON DELETE CASCADE,
			stage         TEXT NOT NULL CHECK (stage IN ('announced','funded','ordered','launched','delivering')),
			evidence_date DATE NOT NULL,
			summary       TEXT NOT NULL,
			publisher     TEXT NOT NULL DEFAULT '',
			url           TEXT NOT NULL CHECK (url ~ '^https://'),
			coverage      TEXT NOT NULL DEFAULT 'full' CHECK (coverage IN ('full','partial')),
			reviewed_note TEXT NOT NULL DEFAULT '',
			created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
			UNIQUE (commitment_id, stage, evidence_date, url)
		);
		CREATE INDEX IF NOT EXISTS idx_commitment_evidence_commitment ON commitment_evidence (commitment_id);
		CREATE INDEX IF NOT EXISTS idx_commitment_evidence_date ON commitment_evidence (evidence_date DESC);
		CREATE TABLE IF NOT EXISTS announcement_evidence (
			id            BIGSERIAL PRIMARY KEY,
			fiscal_year   TEXT NOT NULL,
			registry_id   TEXT NOT NULL,
			stage         TEXT NOT NULL CHECK (stage IN ('announced','funded','ordered','launched','delivering')),
			evidence_date DATE NOT NULL,
			summary       TEXT NOT NULL,
			publisher     TEXT NOT NULL DEFAULT '',
			url           TEXT NOT NULL CHECK (url ~ '^https://'),
			coverage      TEXT NOT NULL DEFAULT 'full' CHECK (coverage IN ('full','partial')),
			reviewed_note TEXT NOT NULL DEFAULT '',
			created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
			UNIQUE (fiscal_year, registry_id, stage, evidence_date, url)
		);
		CREATE INDEX IF NOT EXISTS idx_announcement_evidence_item ON announcement_evidence (fiscal_year, registry_id);`)
	return err
}

// AnnouncementEvidence is one dated official document that moves a budget
// announcement past "announced"/"funded" (the speech itself sets those two).
type AnnouncementEvidence struct {
	ID         int64  `json:"id"`
	RegistryID string `json:"registryId"`
	Stage      string `json:"stage"`
	Date       string `json:"date"`
	Summary    string `json:"summary"`
	Publisher  string `json:"publisher"`
	URL        string `json:"url"`
	Coverage   string `json:"coverage"`
}

// AnnouncementStage derives a budget announcement's stage: "announced" (in
// the speech), "funded" when the speech states money in this year's budget,
// then the furthest stage with an official document. partial is set when
// every document at that stage covers only part of the announcement.
func AnnouncementStage(hasCurrentYearMoney bool, ev []AnnouncementEvidence) (stage string, partial bool) {
	base := StageAnnounced
	if hasCurrentYearMoney {
		base = StageFunded
	}
	conv := make([]CommitmentEvidence, len(ev))
	for i, e := range ev {
		conv[i] = CommitmentEvidence{Stage: e.Stage, Coverage: e.Coverage}
	}
	st, p := furthestStage(conv)
	if stageIndex(st) <= stageIndex(base) {
		return base, false
	}
	return st, p
}

// attachDelivery loads each commitment's evidence and "government's version"
// and derives its stage: the furthest stage with evidence ("pledged" when none).
// StagePartial is set when every document at that stage covers only part of
// the pledge.
func (s *ProgressStore) attachDelivery(ctx context.Context, cs []Commitment) error {
	if len(cs) == 0 {
		return nil
	}
	ids := make([]int, len(cs))
	at := map[int]int{}
	for i := range cs {
		ids[i] = cs[i].ID
		at[cs[i].ID] = i
		cs[i].Stage, cs[i].Evidence = StagePledged, []CommitmentEvidence{}
	}
	rows, err := s.pool.Query(ctx, `SELECT id, COALESCE(gov_version,''), COALESCE(gov_version_url,'') FROM commitments WHERE id = ANY($1)`, ids)
	if err != nil {
		return err
	}
	for rows.Next() {
		var id int
		var v, u string
		if err := rows.Scan(&id, &v, &u); err != nil {
			rows.Close()
			return err
		}
		cs[at[id]].GovVersion, cs[at[id]].GovVersionURL = v, u
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	rows, err = s.pool.Query(ctx, `SELECT id, commitment_id, stage, to_char(evidence_date,'YYYY-MM-DD'), summary, publisher, url, coverage
		FROM commitment_evidence WHERE commitment_id = ANY($1) ORDER BY evidence_date, id`, ids)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var e CommitmentEvidence
		if err := rows.Scan(&e.ID, &e.CommitmentID, &e.Stage, &e.Date, &e.Summary, &e.Publisher, &e.URL, &e.Coverage); err != nil {
			return err
		}
		c := &cs[at[e.CommitmentID]]
		c.Evidence = append(c.Evidence, e)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for i := range cs {
		cs[i].Stage, cs[i].StagePartial = furthestStage(cs[i].Evidence)
		if n := len(cs[i].Evidence); n > 0 {
			cs[i].LatestEvidenceDate = cs[i].Evidence[n-1].Date
		}
	}
	return nil
}

// furthestStage returns the furthest stage with evidence and whether every
// document at that stage is partial.
func furthestStage(ev []CommitmentEvidence) (string, bool) {
	best, partial := 0, false
	for _, e := range ev {
		k := stageIndex(e.Stage)
		switch {
		case k > best:
			best, partial = k, e.Coverage == "partial"
		case k == best && k > 0 && e.Coverage != "partial":
			partial = false
		}
	}
	return DeliveryStages[best], partial
}

// stageCounts tallies commitments by stage (every stage present, zero allowed).
func stageCounts(cs []Commitment) map[string]int {
	out := make(map[string]int, len(DeliveryStages))
	for _, st := range DeliveryStages {
		out[st] = 0
	}
	for _, c := range cs {
		out[c.Stage]++
	}
	return out
}

// AllCommitments returns every commitment with its department name, stage,
// evidence and government's version, furthest stage first.
func (s *ProgressStore) AllCommitments(ctx context.Context) ([]Commitment, error) {
	// commitmentCols are unqualified, so the department name comes from a
	// subquery rather than a join (a join makes id/created_at ambiguous).
	rows, err := s.pool.Query(ctx, `SELECT `+commitmentCols+`,
		COALESCE((SELECT d.name FROM departments d WHERE d.slug = c.department_slug), c.department_slug)
		FROM commitments c ORDER BY c.id`)
	if err != nil {
		return nil, err
	}
	var out []Commitment
	for rows.Next() {
		var c Commitment
		if err := rows.Scan(&c.ID, &c.DepartmentSlug, &c.Title, &c.Description, &c.Kind,
			&c.Status, &c.Target, &c.SourceURL, &c.CreatedAt, &c.UpdatedAt,
			&c.RelatedCategorySlugs, &c.DistrictID, &c.DepartmentName); err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, c)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if out == nil {
		return []Commitment{}, nil
	}
	if err := s.attachDelivery(ctx, out); err != nil {
		return nil, err
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := stageIndex(out[i].Stage), stageIndex(out[j].Stage)
		if a != b {
			return a > b
		}
		return out[i].LatestEvidenceDate > out[j].LatestEvidenceDate
	})
	return out, nil
}

// evidenceSeed is one reviewed official document for a manifesto pledge.
type evidenceSeed struct {
	stage, date, publisher, url, coverage, summary string
}

// pledgeSeed is a manifesto pledge (matched by title) with its reviewed
// government's version and evidence.
type pledgeSeed struct {
	title, govVersion, govVersionURL string
	evidence                         []evidenceSeed
}

// announcementSeed is reviewed official evidence for one budget announcement.
type announcementSeed struct {
	fiscalYear, registryID string
	evidence               []evidenceSeed
}

// SeedAnnouncementEvidence writes the reviewed budget-announcement evidence (idempotent).
func (s *ProgressStore) SeedAnnouncementEvidence(ctx context.Context) (int, error) {
	n := 0
	for _, a := range reviewedAnnouncementEvidence {
		for _, e := range a.evidence {
			tag, err := s.pool.Exec(ctx, `INSERT INTO announcement_evidence (fiscal_year, registry_id, stage, evidence_date, summary, publisher, url, coverage, reviewed_note)
				VALUES ($1,$2,$3,$4::date,$5,$6,$7,$8,'Checked against the official document')
				ON CONFLICT (fiscal_year, registry_id, stage, evidence_date, url) DO UPDATE SET summary=EXCLUDED.summary,
				  publisher=EXCLUDED.publisher, coverage=EXCLUDED.coverage, updated_at=now()
				WHERE announcement_evidence.summary IS DISTINCT FROM EXCLUDED.summary
				   OR announcement_evidence.publisher IS DISTINCT FROM EXCLUDED.publisher
				   OR announcement_evidence.coverage IS DISTINCT FROM EXCLUDED.coverage`,
				a.fiscalYear, a.registryID, e.stage, e.date, e.summary, e.publisher, e.url, e.coverage)
			if err != nil {
				return n, fmt.Errorf("announcement evidence %s %s: %w", a.registryID, e.date, err)
			}
			n += int(tag.RowsAffected())
		}
	}
	return n, nil
}

// SeedCommitmentEvidence writes the reviewed delivery evidence. Idempotent:
// existing rows are updated in place by (commitment, stage, date, url). A
// pledge whose title is not in the register is skipped.
func (s *ProgressStore) SeedCommitmentEvidence(ctx context.Context) (int, error) {
	n := 0
	for _, p := range reviewedPledgeEvidence {
		var id int
		if err := s.pool.QueryRow(ctx, `SELECT id FROM commitments WHERE title = $1 AND kind = 'manifesto' ORDER BY id LIMIT 1`, p.title).Scan(&id); err != nil {
			continue
		}
		if _, err := s.pool.Exec(ctx, `UPDATE commitments SET gov_version=$2, gov_version_url=$3
			WHERE id=$1 AND (gov_version IS DISTINCT FROM $2 OR gov_version_url IS DISTINCT FROM $3)`, id, p.govVersion, p.govVersionURL); err != nil {
			return n, fmt.Errorf("gov version %q: %w", p.title, err)
		}
		for _, e := range p.evidence {
			tag, err := s.pool.Exec(ctx, `INSERT INTO commitment_evidence (commitment_id, stage, evidence_date, summary, publisher, url, coverage, reviewed_note)
				VALUES ($1,$2,$3::date,$4,$5,$6,$7,'Checked against the official document, 27 Nov 2026')
				ON CONFLICT (commitment_id, stage, evidence_date, url) DO UPDATE SET summary=EXCLUDED.summary,
				  publisher=EXCLUDED.publisher, coverage=EXCLUDED.coverage, updated_at=now()
				WHERE commitment_evidence.summary IS DISTINCT FROM EXCLUDED.summary
				   OR commitment_evidence.publisher IS DISTINCT FROM EXCLUDED.publisher
				   OR commitment_evidence.coverage IS DISTINCT FROM EXCLUDED.coverage`,
				id, e.stage, e.date, e.summary, e.publisher, e.url, e.coverage)
			if err != nil {
				return n, fmt.Errorf("evidence %q %s: %w", p.title, e.date, err)
			}
			n += int(tag.RowsAffected())
		}
	}
	return n, nil
}
