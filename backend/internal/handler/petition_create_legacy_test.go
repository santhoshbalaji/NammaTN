package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/store"
)

// POST /proposals is what cached web bundles still call. It takes the same
// checks and the author's signature as POST /petitions, and answers in the old
// Proposal shape.
func TestLegacyCreateProposalUsesThePetitionPath(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := store.NewParticipationStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatalf("schema: %v", err)
	}
	h := NewParticipationHandler(s, store.NewOfficialStore(pool))
	newUser := func() string {
		var id string
		// A month old: the review gate holds a brand-new account's first post.
		if err := pool.QueryRow(ctx, `INSERT INTO users (email, display_name, created_at)
			VALUES ('lc-' || gen_random_uuid()::text || '@example.com', 'Kavitha R', now() - interval '30 days') RETURNING id`).Scan(&id); err != nil {
			t.Fatalf("user: %v", err)
		}
		t.Cleanup(func() {
			_, _ = pool.Exec(ctx, `DELETE FROM proposals WHERE author_user_id=$1`, id)
			_, _ = pool.Exec(ctx, `DELETE FROM users WHERE id=$1`, id)
		})
		return id
	}
	author := newUser()

	post := func(userID string, body map[string]any) *httptest.ResponseRecorder {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, "/proposals", strings.NewReader(string(raw)))
		if userID != "" {
			req = req.WithContext(auth.WithClaims(req.Context(), &auth.Claims{UserID: userID}))
		}
		w := httptest.NewRecorder()
		h.CreateProposal(w, req)
		return w
	}
	refused := func(name string, body map[string]any, want ...string) {
		t.Helper()
		w := post(author, body)
		var out struct {
			Error, Code string
			Problems    []struct{ Code string }
		}
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		got := []string{}
		for _, p := range out.Problems {
			got = append(got, p.Code)
		}
		if w.Code != http.StatusUnprocessableEntity || out.Code != "petition_quality" || out.Error == "" {
			t.Errorf("%s: %d %s", name, w.Code, w.Body.String())
		}
		for _, code := range want {
			if !slices.Contains(got, code) {
				t.Errorf("%s: problems %v lack %s", name, got, code)
			}
		}
	}

	// A title no earlier run has used.
	title := "A reading room for every taluk " + author[:8]
	body := "Students in our taluk travel very far to read. Please open a public library with evening hours."

	if w := post("", map[string]any{"title": title}); w.Code != http.StatusUnauthorized {
		t.Errorf("guest: %d", w.Code)
	}
	// The old form sent a title and optional detail, and no place.
	refused("junk", map[string]any{"title": "Help!"}, "title_short", "body_short", "place_required")
	refused("no place", map[string]any{"title": title, "body": body}, "place_required")
	refused("contact", map[string]any{"title": title, "body": body + " Call 9000000000.", "statewide": true}, "contact_details")
	if w := post(author, map[string]any{"title": title, "body": body, "statewide": true, "departmentSlug": "no-such-department"}); w.Code != http.StatusBadRequest {
		t.Errorf("unknown department: %d %s", w.Code, w.Body.String())
	}

	good := map[string]any{"title": title, "body": body, "statewide": true, "categorySlug": "roads"}
	w := post(author, good)
	var p map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &p); err != nil || w.Code != http.StatusCreated {
		t.Fatalf("create: %d %s %v", w.Code, w.Body.String(), err)
	}
	if p["title"] != title || p["upvotes"] != float64(1) || p["voted"] != true || p["status"] != "under_review" ||
		p["categorySlug"] != "roads" || p["createdAt"] == nil || !strings.HasPrefix(p["authorName"].(string), "Kavitha") {
		t.Errorf("create answered %s", w.Body.String())
	}
	// The old shape, not a Petition.
	for _, key := range []string{"signatureCount", "displayStatus", "statewide"} {
		if _, ok := p[key]; ok {
			t.Errorf("create answered with %q: %s", key, w.Body.String())
		}
	}

	again := post(author, good)
	if again.Code != http.StatusOK || !strings.Contains(again.Body.String(), `"id":`+strconv.Itoa(int(p["id"].(float64)))+",") {
		t.Errorf("repeat: %d %s", again.Code, again.Body.String())
	}
	if w := post(newUser(), good); w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), `"duplicate"`) {
		t.Errorf("duplicate: %d %s", w.Code, w.Body.String())
	}

	var saved, signatures int
	if err := pool.QueryRow(ctx, `SELECT count(*), COALESCE(sum((SELECT count(*) FROM proposal_votes v
		WHERE v.proposal_id = p.id AND v.user_id = p.author_user_id)),0) FROM proposals p WHERE p.author_user_id=$1`, author).
		Scan(&saved, &signatures); err != nil {
		t.Fatal(err)
	}
	if saved != 1 || signatures != 1 {
		t.Errorf("saved %d petitions with %d signatures, want 1 and 1", saved, signatures)
	}
}

// The review gate holds a risky post on both create routes: a brand-new
// account's first post through the old POST /proposals is saved hidden for
// review, invisible to visitors, and only an admin can publish it.
func TestLegacyCreateProposalIsHeldForReview(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := store.NewParticipationStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatalf("schema: %v", err)
	}
	h := NewParticipationHandler(s, store.NewOfficialStore(pool))
	users := []string{}
	newUser := func(age string) string {
		var id string
		if err := pool.QueryRow(ctx, `INSERT INTO users (email, display_name, created_at)
			VALUES ('lr-' || gen_random_uuid()::text || '@example.com', 'Kavitha R', now() - $1::interval) RETURNING id`, age).Scan(&id); err != nil {
			t.Fatalf("user: %v", err)
		}
		users = append(users, id)
		return id
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM proposals WHERE author_user_id = ANY($1::uuid[])`, users)
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE id = ANY($1::uuid[])`, users)
	})
	author, admin := newUser("0 seconds"), newUser("30 days")

	router := chi.NewRouter()
	router.Post("/proposals", h.CreateProposal)
	router.Get("/petitions/{id}", h.GetPetition)
	router.Put("/admin/petitions/{id}/visibility", h.AdminSetPetitionVisibility)
	call := func(method, url, user string, roles []string, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, url, strings.NewReader(body))
		if user != "" {
			req = req.WithContext(auth.WithClaims(req.Context(), &auth.Claims{UserID: user, Roles: roles}))
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}

	title := "A reading room in every panchayat " + author[:8]
	w := call("POST", "/proposals", author, nil, `{"title":"`+title+`","body":"Students in our villages travel very far to read. Please open a reading room with evening hours.","statewide":true}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", w.Code, w.Body.String())
	}
	var created struct{ ID int }
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil || created.ID == 0 {
		t.Fatalf("create answered %s", w.Body.String())
	}
	id := strconv.Itoa(created.ID)
	var visibility, reason string
	if err := pool.QueryRow(ctx, `SELECT visibility, hidden_reason FROM proposals WHERE id=$1`, created.ID).Scan(&visibility, &reason); err != nil ||
		visibility != "hidden" || reason != "review" {
		t.Fatalf("saved as %s/%s %v, want hidden/review", visibility, reason, err)
	}

	if w := call("GET", "/petitions/"+id, "", nil, ""); w.Code != http.StatusNotFound {
		t.Errorf("anonymous get: %d %s", w.Code, w.Body.String())
	}
	if w := call("GET", "/petitions/"+id, author, nil, ""); w.Code != http.StatusOK ||
		!strings.Contains(w.Body.String(), `"hiddenReason":"review"`) || !strings.Contains(w.Body.String(), `"reviewReasons":["new_account"]`) {
		t.Errorf("author get: %d %s", w.Code, w.Body.String())
	}
	if w := call("PUT", "/admin/petitions/"+id+"/visibility", admin, []string{"admin"}, `{"visibility":"hidden","reason":"review"}`); w.Code != http.StatusBadRequest {
		t.Errorf("hide with the review reason: %d %s", w.Code, w.Body.String())
	}
	if w := call("PUT", "/admin/petitions/"+id+"/visibility", admin, []string{"admin"}, `{"visibility":"published"}`); w.Code != http.StatusOK ||
		!strings.Contains(w.Body.String(), `"displayStatus":"gathering"`) || strings.Contains(w.Body.String(), "reviewReasons") {
		t.Fatalf("publish: %d %s", w.Code, w.Body.String())
	}
	if w := call("GET", "/petitions/"+id, "", nil, ""); w.Code != http.StatusOK {
		t.Errorf("anonymous get after publishing: %d %s", w.Code, w.Body.String())
	}

	// An exact duplicate of a public petition is still refused at once.
	twin := newUser("0 seconds")
	w = call("POST", "/proposals", twin, nil, `{"title":"`+title+`","body":"Students in our villages travel very far to read. Please open a reading room.","statewide":true}`)
	if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), `"duplicate"`) {
		t.Errorf("exact duplicate: %d %s", w.Code, w.Body.String())
	}

	// Held, then someone else's copy is published first: publishing the held one
	// is a 409 naming that petition, so the admin merges instead.
	other := title + " now"
	w = call("POST", "/proposals", twin, nil, `{"title":"`+other+`","body":"Students in our villages travel very far to read. Please open a reading room.","statewide":true}`)
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil || w.Code != http.StatusCreated {
		t.Fatalf("second create: %d %s", w.Code, w.Body.String())
	}
	var first int
	if err := pool.QueryRow(ctx, `INSERT INTO proposals (title, body, statewide, author_user_id, upvotes) VALUES ($1, 'x', true, $2, 1) RETURNING id`,
		other, admin).Scan(&first); err != nil {
		t.Fatal(err)
	}
	w = call("PUT", "/admin/petitions/"+strconv.Itoa(created.ID)+"/visibility", admin, []string{"admin"}, `{"visibility":"published"}`)
	if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), `"petitionId":`+strconv.Itoa(first)) {
		t.Errorf("publish over a duplicate: %d %s", w.Code, w.Body.String())
	}
}
