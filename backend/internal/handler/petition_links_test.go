package handler

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/store"
)

// The link routes are admin-only (the same role guard as main.go's admin
// group), and approved links reach the public context of a published
// petition only.
func TestPetitionLinksHTTP(t *testing.T) {
	pool := petitionPool(t)
	ctx := context.Background()
	s := store.NewParticipationStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatalf("schema: %v", err)
	}
	h := NewParticipationHandler(s, store.NewOfficialStore(pool))
	var userID, admin string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, display_name)
		VALUES ('plink-' || gen_random_uuid()::text || '@example.com', 'Kavitha R') RETURNING id`).Scan(&userID); err != nil {
		t.Fatalf("user: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, display_name)
		VALUES ('plink-admin-' || gen_random_uuid()::text || '@example.com', 'Admin') RETURNING id`).Scan(&admin); err != nil {
		t.Fatalf("admin: %v", err)
	}
	p, err := s.CreateProposal(ctx, store.CreateProposalInput{Title: "More doctors at night in the district hospital", AuthorID: userID})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM proposals WHERE author_user_id=$1`, userID)
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE id = ANY($1::uuid[])`, []string{userID, admin})
	})

	router := chi.NewRouter()
	router.Get("/petitions/{id}/context", h.PetitionContext)
	router.Group(func(r chi.Router) {
		r.Use(auth.RequireRoles("admin"))
		r.Get("/admin/petitions/{id}/links", h.AdminPetitionLinks)
		r.Post("/admin/petitions/{id}/links", h.AdminAddPetitionLink)
		r.Put("/admin/petition-links/{id}", h.AdminReviewPetitionLink)
	})
	do := func(method, path, body, user string, roles ...string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if user != "" {
			req = req.WithContext(auth.WithClaims(req.Context(), &auth.Claims{UserID: user, Roles: roles}))
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}
	id := strconv.Itoa(p.ID)
	link := `{"targetType":"source","relation":"official_statement","sourceUrl":"https://tnhealth.tn.gov.in/","sourceTitle":"Directorate of Public Health","origin":"review"}`

	// Admin only.
	for _, c := range []struct {
		method, path, body string
	}{
		{"GET", "/admin/petitions/" + id + "/links", ""},
		{"POST", "/admin/petitions/" + id + "/links", link},
		{"PUT", "/admin/petition-links/1", `{"status":"approved"}`},
	} {
		if w := do(c.method, c.path, c.body, ""); w.Code != 401 {
			t.Errorf("%s %s signed out = %d", c.method, c.path, w.Code)
		}
		if w := do(c.method, c.path, c.body, userID, "citizen"); w.Code != 403 {
			t.Errorf("%s %s as a citizen = %d", c.method, c.path, w.Code)
		}
	}

	// Refused: unofficial host, money, unknown field.
	for _, bad := range []string{
		strings.Replace(link, "tnhealth.tn.gov.in", "gov.in.evil.com", 1),
		strings.Replace(link, "Directorate of Public Health", "₹500 crore for hospitals", 1),
		`{"targetType":"source","relation":"official_statement","sourceUrl":"https://tnhealth.tn.gov.in/","sourceTitle":"DPH","amount":5}`,
	} {
		if w := do("POST", "/admin/petitions/"+id+"/links", bad, admin, "admin"); w.Code != 400 {
			t.Errorf("bad link %s = %d %s", bad, w.Code, w.Body.String())
		}
	}

	w := do("POST", "/admin/petitions/"+id+"/links", link, admin, "admin")
	if w.Code != 201 {
		t.Fatalf("add = %d %s", w.Code, w.Body.String())
	}
	var added store.PetitionLink
	if err := json.Unmarshal(w.Body.Bytes(), &added); err != nil || added.Status != "proposed" {
		t.Fatalf("added = %+v (%v)", added, err)
	}
	if w := do("POST", "/admin/petitions/"+id+"/links", link, admin, "admin"); w.Code != 409 {
		t.Errorf("duplicate = %d", w.Code)
	}
	if w := do("GET", "/petitions/"+id+"/context", "", ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"links":[]`) {
		t.Errorf("proposed is public: %d %s", w.Code, w.Body.String())
	}
	linkPath := "/admin/petition-links/" + strconv.FormatInt(added.ID, 10)
	if w := do("PUT", linkPath, `{"status":"approved"}`, admin, "admin"); w.Code != 200 {
		t.Fatalf("approve = %d %s", w.Code, w.Body.String())
	}
	if w := do("GET", "/petitions/"+id+"/context", "", ""); !strings.Contains(w.Body.String(), `"sourceUrl":"https://tnhealth.tn.gov.in/"`) {
		t.Errorf("approved is not public: %s", w.Body.String())
	}
	if w := do("GET", "/admin/petitions/"+id+"/links", "", admin, "admin"); w.Code != 200 || !strings.Contains(w.Body.String(), `"status":"approved"`) {
		t.Errorf("admin list = %d %s", w.Code, w.Body.String())
	}

	// Held for review: the link leaves public view (404), and its author sees
	// the page without it.
	if _, err := pool.Exec(ctx, `UPDATE proposals SET visibility='hidden', hidden_reason='review' WHERE id=$1`, p.ID); err != nil {
		t.Fatal(err)
	}
	if w := do("GET", "/petitions/"+id+"/context", "", ""); w.Code != 404 {
		t.Errorf("held, visitor = %d", w.Code)
	}
	if w := do("GET", "/petitions/"+id+"/context", "", userID); w.Code != 200 || !strings.Contains(w.Body.String(), `"links":[]`) {
		t.Errorf("held, author = %d %s", w.Code, w.Body.String())
	}

	for path, code := range map[string]int{"/admin/petition-links/abc": 400, "/admin/petition-links/2147483000": 404} {
		if w := do("PUT", path, `{"status":"rejected"}`, admin, "admin"); w.Code != code {
			t.Errorf("PUT %s = %d, want %d", path, w.Code, code)
		}
	}
	if w := do("PUT", linkPath, `{"status":"maybe"}`, admin, "admin"); w.Code != 400 {
		t.Errorf("bad status = %d", w.Code)
	}
	if w := do("GET", "/admin/petitions/2147483000/links", "", admin, "admin"); w.Code != 404 {
		t.Errorf("missing petition = %d", w.Code)
	}
}
