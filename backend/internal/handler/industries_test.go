package handler

import (
	"encoding/json"
	"strings"
	"testing"

	"nammatn/backend/internal/store"
)

func TestParseIndustryCandidateCSVStagesSourceBackedMOU(t *testing.T) {
	csv := strings.Join([]string{
		"external_ref,title,company,sector,event_slug,signed_on,agreement_status,project_stage,committed_investment_crore,committed_jobs,district_lgd_codes,source_key,source_url,evidence_note,status_as_of",
		"vettri-001,Electronics plant,Acme Pvt Ltd|Acme Global,Electronics,vettri-conclave-2026,2026-08-13,signed,site_identification,1250.5,2400,568|574,vettri-release,https://example.gov.in/release,Official release confirms the commitment,2026-08-13",
	}, "\n")

	items, err := parseIndustryCandidateCSV(strings.NewReader(csv))
	if err != nil {
		t.Fatalf("parse candidate CSV: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("items = %d, want 1", len(items))
	}
	item := items[0]
	if item.EntityType != "mou" || item.ExternalRef != "vettri-001" || item.SourceKey != "vettri-release" {
		t.Fatalf("candidate identity not retained: %+v", item)
	}
	if !strings.HasPrefix(item.DedupeKey, "csv:") {
		t.Fatalf("dedupe key = %q", item.DedupeKey)
	}
	var payload store.MOUPayload
	if err := json.Unmarshal(item.Payload, &payload); err != nil {
		t.Fatalf("decode payload: %v", err)
	}
	if payload.Title != "Electronics plant" || len(payload.CompanyNames) != 2 || len(payload.DistrictLGDCodes) != 2 {
		t.Fatalf("candidate payload not normalized: %+v", payload)
	}
	if payload.CommittedInvestmentCrore == nil || *payload.CommittedInvestmentCrore != 1250.5 {
		t.Fatalf("investment not retained: %+v", payload.CommittedInvestmentCrore)
	}
	if payload.CommittedJobs == nil || *payload.CommittedJobs != 2400 {
		t.Fatalf("jobs not retained: %+v", payload.CommittedJobs)
	}

	again, err := parseIndustryCandidateCSV(strings.NewReader(csv))
	if err != nil {
		t.Fatal(err)
	}
	if again[0].DedupeKey != item.DedupeKey {
		t.Fatalf("dedupe key changed across identical imports: %q != %q", again[0].DedupeKey, item.DedupeKey)
	}
}

func TestParseIndustryCandidateCSVDefaultsUnknownProjectFields(t *testing.T) {
	csv := strings.Join([]string{
		"external_ref,title,company,source_key,evidence_note",
		"event-2,Skills partnership,Training Company,official-release,Official source names the parties",
	}, "\n")
	items, err := parseIndustryCandidateCSV(strings.NewReader(csv))
	if err != nil {
		t.Fatalf("parse candidate CSV: %v", err)
	}
	var payload store.MOUPayload
	if err := json.Unmarshal(items[0].Payload, &payload); err != nil {
		t.Fatal(err)
	}
	if payload.AgreementStatus != "signed" || payload.ProjectStage != "status_not_published" {
		t.Fatalf("safe defaults not applied: %+v", payload)
	}
	if payload.CommittedInvestmentCrore != nil || payload.CommittedJobs != nil {
		t.Fatalf("blank numeric commitments must remain unknown: %+v", payload)
	}
}

func TestParseIndustryCandidateCSVRejectsUnsafeRows(t *testing.T) {
	tests := []struct {
		name string
		csv  string
		want string
	}{
		{
			name: "missing required header",
			csv:  "external_ref,title,company\na,b,c\n",
			want: "missing source_key",
		},
		{
			name: "missing evidence",
			csv:  "external_ref,title,company,source_key\na,b,c,source\n",
			want: "evidence_note is required",
		},
		{
			name: "invalid district code",
			csv:  "external_ref,title,company,source_key,evidence_note,district_lgd_codes\na,b,c,source,evidence,568|not-lgd\n",
			want: "invalid LGD code",
		},
		{
			name: "negative jobs",
			csv:  "external_ref,title,company,source_key,evidence_note,committed_jobs\na,b,c,source,evidence,-2\n",
			want: "invalid committed_jobs",
		},
		{
			name: "invalid date",
			csv:  "external_ref,title,company,source_key,evidence_note,signed_on\na,b,c,source,evidence,13-08-2026\n",
			want: "signed_on must be YYYY-MM-DD",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseIndustryCandidateCSV(strings.NewReader(tt.csv))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want substring %q", err, tt.want)
			}
		})
	}
}
