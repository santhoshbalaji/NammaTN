package handler

import (
	"context"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/store"
)

// GET /petitions/{id}/context answers like GET /petitions/{id}: a petition
// held for review is 404 to visitors and other accounts, 200 to its author and
// admins; a merged one is 404.
func TestPetitionContextHTTP(t *testing.T) {
	pool := petitionPool(t)
	ctx := context.Background()
	s := store.NewParticipationStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatalf("schema: %v", err)
	}
	h := NewParticipationHandler(s, store.NewOfficialStore(pool))
	var userID string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, display_name)
		VALUES ('pctx-' || gen_random_uuid()::text || '@example.com', 'Kavitha R') RETURNING id`).Scan(&userID); err != nil {
		t.Fatalf("user: %v", err)
	}
	p, err := s.CreateProposal(ctx, store.CreateProposalInput{Title: "More doctors at night in the district hospital", AuthorID: userID})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM proposals WHERE author_user_id=$1`, userID)
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE id=$1`, userID)
	})
	if _, err := pool.Exec(ctx, `UPDATE proposals SET statewide=true, department_slug='health', topic='health' WHERE id=$1`, p.ID); err != nil {
		t.Fatal(err)
	}

	router := chi.NewRouter()
	router.Get("/petitions/{id}/context", h.PetitionContext)
	get := func(id, user string, roles ...string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", "/petitions/"+id+"/context", nil)
		if user != "" {
			req = req.WithContext(auth.WithClaims(req.Context(), &auth.Claims{UserID: user, Roles: roles}))
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}
	id := strconv.Itoa(p.ID)
	w := get(id, "")
	body := w.Body.String()
	if w.Code != 200 || !strings.Contains(body, `"links":[]`) || !strings.Contains(body, `"role":"mlas"`) || strings.Contains(body, `"role":"collector"`) {
		t.Fatalf("published statewide = %d %s", w.Code, body)
	}

	if _, err := pool.Exec(ctx, `UPDATE proposals SET visibility='hidden', hidden_reason='review' WHERE id=$1`, p.ID); err != nil {
		t.Fatal(err)
	}
	if w := get(id, ""); w.Code != 404 {
		t.Errorf("held, to a visitor = %d %s", w.Code, w.Body.String())
	}
	if w := get(id, "00000000-0000-0000-0000-000000000001"); w.Code != 404 {
		t.Errorf("held, to another account = %d", w.Code)
	}
	if w := get(id, userID); w.Code != 200 {
		t.Errorf("held, to its author = %d %s", w.Code, w.Body.String())
	}
	if w := get(id, "00000000-0000-0000-0000-000000000001", "admin"); w.Code != 200 {
		t.Errorf("held, to an admin = %d %s", w.Code, w.Body.String())
	}

	if _, err := pool.Exec(ctx, `UPDATE proposals SET visibility='merged', hidden_reason='' WHERE id=$1`, p.ID); err != nil {
		t.Fatal(err)
	}
	if w := get(id, ""); w.Code != 404 {
		t.Errorf("merged = %d", w.Code)
	}
	for _, bad := range []string{"abc", "0", "99999999999"} {
		if w := get(bad, ""); w.Code != 400 {
			t.Errorf("id %s = %d", bad, w.Code)
		}
	}
}
