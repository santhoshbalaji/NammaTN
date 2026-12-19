package budgetwatch

import (
	"sort"
	"strconv"
	"time"

	"nammatn/backend/internal/store"
)

// Dataset states.
const (
	StateNone     = "none"
	StateDetected = "detected"
	StateArriving = "arriving" // demand books below 50 of 57
	StateChanged  = "changed"
)

// Next-action sentences. The admin page translates them, so each one is a key
// in the web app's Tamil dictionary: change both together.
const (
	actionWait     = "Nothing to do yet. The watcher keeps checking."
	actionSecond   = "Seen once. It counts when the next check finds it again."
	actionFailed   = "A link was found but the file failed the checks. Open it and wait for the next check."
	actionArriving = "Wait for at least 50 of the 57 demand books before ingesting."
	actionChanged  = "A confirmed file was replaced. Run the ingestion again and compare the figures."
)

var detectedActions = map[string]string{
	DatasetDemandBooks:      "Parse the demand books, open a pull request, then publish the year.",
	DatasetSpeech:           "Draft the headline figures and announcements from the speech for review.",
	DatasetCitizenBudget:    "Check the headline figures against the citizen budget.",
	DatasetMTFP:             "Update the Medium Term Fiscal Plan projections.",
	DatasetWorksBooks:       "Parse the works books and reconcile the head totals.",
	DatasetPub60:            "Rebuild the central transfers data from Publication 60.",
	DatasetPolicyNotes:      "Extract the Policy Note tables and send them for review.",
	DatasetCAGAppropriation: "Run the Appropriation Accounts parser and open a pull request.",
	DatasetCAGFinance:       "Update the central funds data from the Finance Accounts.",
	DatasetRBI:              "Run the RBI State Finances script for the new edition.",
}

// Dataset is one row of the rollover page.
type Dataset struct {
	Key        string `json:"key"`
	FiscalYear string `json:"fiscalYear"`
	State      string `json:"state"`
	// Found counts confirmed documents (distinct demands, publications or
	// Policy Note codes); Expected is the full set, 0 when there is none.
	Found       int                         `json:"found"`
	Expected    int                         `json:"expected"`
	FirstSeenAt *time.Time                  `json:"firstSeenAt,omitempty"`
	LastSeenAt  *time.Time                  `json:"lastSeenAt,omitempty"`
	ChangedAt   *time.Time                  `json:"changedAt,omitempty"`
	NextAction  string                      `json:"nextAction"`
	Documents   []store.BudgetWatchDocument `json:"documents"`
}

// Summaries groups the recorded documents into one row per watched dataset.
func Summaries(t Targets, docs []store.BudgetWatchDocument) []Dataset {
	rows := []Dataset{
		{Key: DatasetDemandBooks, FiscalYear: t.Budget, Expected: demandCount},
		{Key: DatasetSpeech, FiscalYear: t.Budget},
		{Key: DatasetCitizenBudget, FiscalYear: t.Budget},
		{Key: DatasetMTFP, FiscalYear: t.Budget},
		{Key: DatasetWorksBooks, FiscalYear: t.Budget, Expected: worksBookCount},
		{Key: DatasetPub60, FiscalYear: t.Budget},
		{Key: DatasetPolicyNotes, FiscalYear: t.Budget, Expected: len(t.PolicyCodes)},
		{Key: DatasetCAGAppropriation, FiscalYear: t.CAG},
		{Key: DatasetCAGFinance, FiscalYear: t.CAG},
		{Key: DatasetRBI, FiscalYear: t.RBI},
	}
	for i := range rows {
		d := &rows[i]
		d.Documents = []store.BudgetWatchDocument{}
		distinct := map[string]bool{}
		confirmed, failed, pending := 0, 0, 0
		for _, doc := range docs {
			if doc.Dataset != d.Key || doc.FiscalYear != d.FiscalYear {
				continue
			}
			d.Documents = append(d.Documents, doc)
			first := doc.FirstSeenAt
			if d.FirstSeenAt == nil || first.Before(*d.FirstSeenAt) {
				d.FirstSeenAt = &first
			}
			if doc.LastSeenAt != nil && (d.LastSeenAt == nil || doc.LastSeenAt.After(*d.LastSeenAt)) {
				d.LastSeenAt = doc.LastSeenAt
			}
			switch {
			case doc.ConfirmedAt != nil:
				confirmed++
				key := doc.Item
				if key == "" {
					key = doc.URL
				}
				distinct[key] = true
				if doc.ChangedAt != nil && (d.ChangedAt == nil || doc.ChangedAt.After(*d.ChangedAt)) {
					d.ChangedAt = doc.ChangedAt
				}
			case doc.CheckError != "":
				failed++
			default:
				pending++
			}
		}
		sortDocuments(d.Documents)
		d.Found = len(distinct)
		switch {
		case confirmed == 0:
			d.State, d.NextAction = StateNone, actionWait
			if pending > 0 {
				d.NextAction = actionSecond
			} else if failed > 0 {
				d.NextAction = actionFailed
			}
		case d.Key == DatasetDemandBooks && d.Found < demandThreshold:
			d.State, d.NextAction = StateArriving, actionArriving
		case d.ChangedAt != nil:
			d.State, d.NextAction = StateChanged, actionChanged
		default:
			d.State, d.NextAction = StateDetected, detectedActions[d.Key]
		}
	}
	return rows
}

// sortDocuments orders by demand or publication number, then Policy Note code,
// then address.
func sortDocuments(docs []store.BudgetWatchDocument) {
	sort.SliceStable(docs, func(i, j int) bool {
		a, errA := strconv.Atoi(docs[i].Item)
		b, errB := strconv.Atoi(docs[j].Item)
		if errA == nil && errB == nil && a != b {
			return a < b
		}
		if (errA != nil || errB != nil) && docs[i].Item != docs[j].Item {
			return docs[i].Item < docs[j].Item
		}
		return docs[i].URL < docs[j].URL
	})
}
