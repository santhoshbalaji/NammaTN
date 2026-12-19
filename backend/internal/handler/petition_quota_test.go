package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/store"
)

// Over a quota, both create routes and signing answer 429 petition_quota with
// Retry-After and retryAfterSeconds; a repeat and a withdrawal still work.
func TestPetitionQuotaHTTP(t *testing.T) {
	pool := petitionPool(t)
	ctx := context.Background()
	s := store.NewParticipationStore(pool)
	s.SetQuotas(store.PetitionQuotas{CreatePerDay: 2, CreatePerWeek: 5, SignPer10Min: 10, SignPerDay: 40, SignPerDayNewAccount: 5})
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatalf("schema: %v", err)
	}
	h := NewParticipationHandler(s, store.NewOfficialStore(pool))
	users := []string{}
	newUser := func() string {
		var id string
		// A month old: the review gate holds a brand-new account's first post.
		if err := pool.QueryRow(ctx, `INSERT INTO users (email, display_name, created_at)
			VALUES ('pz-' || gen_random_uuid()::text || '@example.com', 'Kavitha R', now() - interval '30 days') RETURNING id`).Scan(&id); err != nil {
			t.Fatalf("user: %v", err)
		}
		users = append(users, id)
		return id
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM proposals WHERE author_user_id = ANY($1::uuid[])`, users)
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE id = ANY($1::uuid[])`, users)
	})
	author := newUser()
	// Letters only, so the titles do not collide between runs.
	var word string
	if err := pool.QueryRow(ctx, `SELECT translate($1, '0123456789-', 'ghijklmnop')`, author[:13]).Scan(&word); err != nil {
		t.Fatal(err)
	}

	router := chi.NewRouter()
	router.Post("/petitions", h.CreatePetition)
	router.Post("/proposals", h.CreateProposal)
	router.Post("/petitions/{id}/sign", h.SignPetition)
	router.Delete("/petitions/{id}/sign", h.WithdrawSignature)
	router.Post("/proposals/{id}/upvote", h.UpvoteProposal)
	call := func(method, path, user, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req = req.WithContext(auth.WithClaims(req.Context(), &auth.Claims{UserID: user}))
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}
	draft := func(title string) string {
		raw, _ := json.Marshal(map[string]any{"title": title + " " + word, "statewide": true,
			"body": "Students across the state travel very far to read. Please open public libraries with evening hours."})
		return string(raw)
	}
	tooMany := func(name string, w *httptest.ResponseRecorder, minSecs, maxSecs int) {
		t.Helper()
		var out struct {
			Error             string
			Code              string
			RetryAfterSeconds int
		}
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		header, _ := strconv.Atoi(w.Header().Get("Retry-After"))
		if w.Code != http.StatusTooManyRequests || out.Code != "petition_quota" || out.Error == "" ||
			out.RetryAfterSeconds < minSecs || out.RetryAfterSeconds > maxSecs || header != out.RetryAfterSeconds {
			t.Errorf("%s: %d Retry-After %q %s, want 429 petition_quota in [%d, %d] s", name, w.Code,
				w.Header().Get("Retry-After"), w.Body.String(), minSecs, maxSecs)
		}
	}
	day := 24 * 60 * 60

	// Create: two a day, on either route.
	first := call("POST", "/petitions", author, draft("Evening libraries for students"))
	if first.Code != http.StatusCreated {
		t.Fatalf("first: %d %s", first.Code, first.Body.String())
	}
	if w := call("POST", "/proposals", author, draft("Ramps at every taluk office")); w.Code != http.StatusCreated {
		t.Fatalf("second: %d %s", w.Code, w.Body.String())
	}
	tooMany("third", call("POST", "/petitions", author, draft("Night buses to every airport")), day-120, day)
	tooMany("third, legacy", call("POST", "/proposals", author, draft("Night buses to every airport")), day-120, day)
	// Over the quota, a bad draft hears about the quota, not the draft.
	tooMany("bad draft", call("POST", "/petitions", author, `{"title":"Help!"}`), day-120, day)
	// A double tap of a post is answered with it, not refused.
	if w := call("POST", "/petitions", author, draft("Evening libraries for students")); w.Code != http.StatusOK {
		t.Errorf("repeat: %d %s", w.Code, w.Body.String())
	}

	// Sign: 10 in 10 minutes.
	var created struct{ ID int }
	_ = json.Unmarshal(first.Body.Bytes(), &created)
	ids := []int{created.ID}
	for i := range 10 {
		var id int
		if err := pool.QueryRow(ctx, `INSERT INTO proposals (title, body, statewide, author_user_id)
			VALUES ($1, 'Body', true, $2) RETURNING id`, "Quota sign "+strconv.Itoa(i)+" "+word, newUser()).Scan(&id); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	signer := newUser()
	for _, id := range ids[:10] {
		if w := call("POST", "/petitions/"+strconv.Itoa(id)+"/sign", signer, ""); w.Code != http.StatusOK {
			t.Fatalf("sign %d: %d %s", id, w.Code, w.Body.String())
		}
	}
	last := "/petitions/" + strconv.Itoa(ids[10]) + "/sign"
	tooMany("eleventh signature", call("POST", last, signer, ""), 9*60, 10*60)
	tooMany("eleventh, legacy toggle", call("POST", "/proposals/"+strconv.Itoa(ids[10])+"/upvote", signer, ""), 9*60, 10*60)
	if w := call("POST", "/petitions/"+strconv.Itoa(ids[0])+"/sign", signer, ""); w.Code != http.StatusOK {
		t.Errorf("repeat sign at the limit: %d %s", w.Code, w.Body.String())
	}
	if w := call("DELETE", "/petitions/"+strconv.Itoa(ids[0])+"/sign", signer, ""); w.Code != http.StatusOK ||
		!strings.Contains(w.Body.String(), `"signed":false`) {
		t.Errorf("withdraw at the limit: %d %s", w.Code, w.Body.String())
	}
	if w := call("POST", last, signer, ""); w.Code != http.StatusOK {
		t.Errorf("sign after withdrawing: %d %s", w.Code, w.Body.String())
	}
}
