package handler

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAppropriationAccountsStatewide(t *testing.T) {
	rec := httptest.NewRecorder()
	AppropriationAccounts(rec, httptest.NewRequest(http.MethodGet, "/api/v1/budget/appropriation-accounts", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body)
	}
	var acc AuditedAccounts
	if err := json.Unmarshal(rec.Body.Bytes(), &acc); err != nil {
		t.Fatal(err)
	}
	if acc.Year != "2024-25" || len(acc.Grants) != 57 {
		t.Fatalf("year %s, %d grants", acc.Year, len(acc.Grants))
	}
	// Grand Total, 2024-25 (₹ thousand): provision 36,86,10,41,64 +
	// 5,46,40,72,40 + 5,85,70,16,93; actual 33,72,94,44,46 + 4,72,55,45,88 +
	// 5,29,39,26,17.
	wantP := (3686104164.0 + 546407240 + 585701693) / 10000
	wantA := (3372944446.0 + 472554588 + 529392617) / 10000
	if math.Abs(acc.Provision-wantP) > 0.01 || math.Abs(acc.Actual-wantA) > 0.01 {
		t.Errorf("totals %.2f / %.2f, want %.2f / %.2f", acc.Provision, acc.Actual, wantP, wantA)
	}
	for _, g := range acc.Grants {
		if len(g.DepartmentSlugs) == 0 {
			t.Errorf("grant %s has no department", g.Key)
		}
		if g.Key == "21" && !g.NetOfRecoveries {
			t.Error("grant 21 should be flagged net of recoveries")
		}
		want := g.Key == "50" || g.Key == "debt-charges" || g.Key == "public-debt-repayment"
		if g.StatewideCharge != want {
			t.Errorf("grant %s statewideCharge = %v, want %v", g.Key, g.StatewideCharge, want)
		}
	}

	rec = httptest.NewRecorder()
	AppropriationAccounts(rec, httptest.NewRequest(http.MethodGet, "/api/v1/budget/appropriation-accounts?year=1999-00", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("unknown year status = %d, want 404", rec.Code)
	}
}

func TestAuditedAccountsForDepartment(t *testing.T) {
	acc, err := auditedAccounts("", []string{"22", "23"})
	if err != nil || acc == nil {
		t.Fatalf("acc=%v err=%v", acc, err)
	}
	if len(acc.Grants) != 2 || acc.Grants[0].Key != "22" || acc.Grants[0].PageURL == "" {
		t.Fatalf("grants = %+v", acc.Grants)
	}
	if got := acc.Grants[0].Provision + acc.Grants[1].Provision; math.Abs(acc.Provision-got) > 1e-6 {
		t.Errorf("department total %.4f ≠ sum of grants %.4f", acc.Provision, got)
	}
	if acc, err := auditedAccounts("", []string{}); err != nil || acc != nil {
		t.Errorf("no grants: acc=%v err=%v, want nil", acc, err)
	}
}

// The trend has one point per edition, oldest first; the latest point equals
// the year shown. A department's trend leaves its statewide charges out.
func TestAppropriationAccountsTrendAndDepartment(t *testing.T) {
	get := func(q string) (*httptest.ResponseRecorder, AuditedAccounts) {
		rec := httptest.NewRecorder()
		AppropriationAccounts(rec, httptest.NewRequest(http.MethodGet, "/api/v1/budget/appropriation-accounts"+q, nil))
		var acc AuditedAccounts
		_ = json.Unmarshal(rec.Body.Bytes(), &acc)
		return rec, acc
	}
	_, acc := get("")
	if len(acc.Trend) != len(acc.Years) || acc.Trend[0].Year != "2009-10" || acc.Trend[len(acc.Trend)-1].Year != acc.Year {
		t.Fatalf("trend %+v for years %v", acc.Trend, acc.Years)
	}
	if last := acc.Trend[len(acc.Trend)-1]; math.Abs(last.Provision-acc.Provision) > 0.01 || math.Abs(last.Actual-acc.Actual) > 0.01 {
		t.Errorf("latest trend point %+v ≠ totals %.2f / %.2f", last, acc.Provision, acc.Actual)
	}

	rec, old := get("?year=2019-20")
	if rec.Code != http.StatusOK || old.Year != "2019-20" || len(old.Grants) != 56 {
		t.Fatalf("2019-20: %d year %s grants %d", rec.Code, old.Year, len(old.Grants))
	}

	rec, fin := get("?department=finance")
	if rec.Code != http.StatusOK || len(fin.Grants) == 0 {
		t.Fatalf("finance: %d %s", rec.Code, rec.Body)
	}
	var own float64
	for _, g := range fin.Grants {
		if !g.StatewideCharge {
			own += g.Provision
		}
	}
	if last := fin.Trend[len(fin.Trend)-1]; math.Abs(last.Provision-own) > 0.01 {
		t.Errorf("finance trend %.2f, own grants %.2f (statewide charges must stay out)", last.Provision, own)
	}
	if rec, _ := get("?department=no-such-department"); rec.Code != http.StatusNotFound {
		t.Errorf("unknown department status = %d, want 404", rec.Code)
	}
}
