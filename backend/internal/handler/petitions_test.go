package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/store"
)

// The old contract stays: GET /proposals is a bare array of published rows.
// The new routes answer with their documented codes.
// petitionPool is testPool with the departments table that petition reads join
// brought up to date, as boot does.
func petitionPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool := testPool(t)
	if err := store.NewDepartmentStore(pool).EnsureSchema(context.Background()); err != nil {
		t.Fatalf("departments schema: %v", err)
	}
	return pool
}

func TestPetitionHTTPContract(t *testing.T) {
	pool := petitionPool(t)
	ctx := context.Background()
	s := store.NewParticipationStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatalf("schema: %v", err)
	}
	h := NewParticipationHandler(s, store.NewOfficialStore(pool))
	var userID string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, display_name)
		VALUES ('pc-' || gen_random_uuid()::text || '@example.com', 'Kavitha R') RETURNING id`).Scan(&userID); err != nil {
		t.Fatalf("user: %v", err)
	}
	ids := map[string]int{}
	for _, name := range []string{"published", "hidden", "merged", "declined"} {
		p, err := s.CreateProposal(ctx, store.CreateProposalInput{Title: "Contract " + name, AuthorID: userID})
		if err != nil {
			t.Fatalf("create: %v", err)
		}
		ids[name] = p.ID
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM proposals WHERE author_user_id=$1`, userID)
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE id=$1`, userID)
	})
	if _, err := pool.Exec(ctx, `UPDATE proposals SET
		visibility = CASE WHEN id IN ($1,$2) THEN CASE WHEN id=$1 THEN 'hidden' ELSE 'merged' END ELSE visibility END,
		status = CASE WHEN id=$3 THEN 'declined' ELSE status END
		WHERE author_user_id=$4`, ids["hidden"], ids["merged"], ids["declined"], userID); err != nil {
		t.Fatalf("update: %v", err)
	}

	call := func(method, pattern, url string, fn http.HandlerFunc, signedIn bool) *httptest.ResponseRecorder {
		r := chi.NewRouter()
		r.MethodFunc(method, pattern, fn)
		req := httptest.NewRequest(method, url, nil)
		if signedIn {
			req = req.WithContext(auth.WithClaims(req.Context(), &auth.Claims{UserID: userID}))
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}

	w := call("GET", "/proposals", "/proposals", h.ListProposals, false)
	var list []map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil {
		t.Fatalf("GET /proposals is not an array: %v", err)
	}
	seen := map[int]bool{}
	for _, p := range list {
		seen[int(p["id"].(float64))] = true
	}
	if !seen[ids["published"]] || seen[ids["hidden"]] || seen[ids["merged"]] {
		t.Errorf("GET /proposals = %v", seen)
	}

	url := func(name string) string { return "/petitions/" + strconv.Itoa(ids[name]) + "/sign" }
	for _, c := range []struct {
		method, name string
		fn           http.HandlerFunc
		code         int
		want         string
	}{
		{"POST", "published", h.SignPetition, 200, `"signatureCount":1`},
		{"DELETE", "published", h.WithdrawSignature, 200, `"signed":false`},
		{"POST", "hidden", h.SignPetition, 404, "petition not found"},
		{"POST", "declined", h.SignPetition, 409, `"petition_closed"`},
	} {
		w := call(c.method, "/petitions/{id}/sign", url(c.name), c.fn, true)
		if w.Code != c.code || !strings.Contains(w.Body.String(), c.want) {
			t.Errorf("%s %s = %d %s", c.method, c.name, w.Code, w.Body.String())
		}
	}
	for url, code := range map[string]int{
		"/petitions?mine=true":           401,
		"/petitions?status=under_review": 400,
		"/petitions?districtId=abc":      400,
		"/petitions?pageSize=24":         200,
		"/petitions?topic=water":         200,
		"/petitions?topic=parks":         400,
		"/petitions?stage=community":     200,
		"/petitions?stage=official_5l":   200,
		"/petitions?stage=viral":         400,
	} {
		if w := call("GET", "/petitions", url, h.ListPetitions, false); w.Code != code {
			t.Errorf("GET %s = %d %s", url, w.Code, w.Body.String())
		}
	}
	w = call("GET", "/petitions/{id}", "/petitions/"+strconv.Itoa(ids["published"]), h.GetPetition, false)
	if body := w.Body.String(); w.Code != 200 || strings.Contains(body, userID) || strings.Contains(body, "Kavitha R") {
		t.Errorf("GET petition = %d %s", w.Code, body)
	}

	// The old reply route still works, and the derived status follows it.
	req := httptest.NewRequest("POST", "/proposals/"+strconv.Itoa(ids["published"])+"/respond",
		strings.NewReader(`{"status":"under_review","response":"Noted."}`))
	req = req.WithContext(auth.WithClaims(req.Context(), &auth.Claims{UserID: userID, Roles: []string{"admin"}}))
	router := chi.NewRouter()
	router.Post("/proposals/{id}/respond", h.RespondProposal)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"response":"Noted."`) {
		t.Fatalf("respond = %d %s", w.Code, w.Body.String())
	}
	p, err := s.GetPetition(ctx, ids["published"], "", false)
	if err != nil || p.DisplayStatus != store.PetitionReplied || p.RespondedAt == nil {
		t.Fatalf("after respond: %+v %v", p, err)
	}
}

// The moderation and reply routes: who may call them and what they answer.
func TestPetitionModerationHTTP(t *testing.T) {
	pool := petitionPool(t)
	ctx := context.Background()
	s := store.NewParticipationStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatalf("schema: %v", err)
	}
	mod := store.NewModerationStore(pool)
	if err := mod.EnsureSchema(ctx); err != nil {
		t.Fatalf("moderation schema: %v", err)
	}
	h := NewParticipationHandler(s, store.NewOfficialStore(pool))
	queue := NewModerationHandler(mod, store.NewIssueStore(pool), s)

	user := func() string {
		var id string
		if err := pool.QueryRow(ctx, `INSERT INTO users (email, display_name)
			VALUES ('pm-' || gen_random_uuid()::text || '@example.com', 'Kavitha R') RETURNING id`).Scan(&id); err != nil {
			t.Fatalf("user: %v", err)
		}
		return id
	}
	author, official, outsider, admin := user(), user(), user(), user()
	users := []string{author, official, outsider, admin}
	var dept, other string
	if err := pool.QueryRow(ctx, `SELECT (SELECT slug FROM departments ORDER BY slug LIMIT 1),
		(SELECT slug FROM departments ORDER BY slug DESC LIMIT 1)`).Scan(&dept, &other); err != nil {
		t.Fatalf("departments: %v", err)
	}
	for u, d := range map[string]string{official: dept, outsider: other} {
		if _, err := pool.Exec(ctx, `INSERT INTO official_assignments (user_id, department_slug) VALUES ($1,$2)`, u, d); err != nil {
			t.Fatalf("assign: %v", err)
		}
	}
	p, err := s.CreateProposal(ctx, store.CreateProposalInput{Title: "Moderation route check", DepartmentSlug: dept, AuthorID: author})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	id := strconv.Itoa(p.ID)
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM content_flags WHERE reporter_user_id = ANY($1::uuid[])`, users)
		_, _ = pool.Exec(ctx, `DELETE FROM official_assignments WHERE user_id = ANY($1::uuid[])`, users)
		_, _ = pool.Exec(ctx, `DELETE FROM proposals WHERE id = $1`, p.ID)
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE id = ANY($1::uuid[])`, users)
	})

	call := func(method, pattern, url, body, userID string, roles []string, fn http.HandlerFunc) *httptest.ResponseRecorder {
		r := chi.NewRouter()
		r.MethodFunc(method, pattern, fn)
		req := httptest.NewRequest(method, url, strings.NewReader(body))
		req = req.WithContext(auth.WithClaims(req.Context(), &auth.Claims{UserID: userID, Roles: roles}))
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
	want := func(name string, w *httptest.ResponseRecorder, code int, contains string) {
		t.Helper()
		if w.Code != code || !strings.Contains(w.Body.String(), contains) {
			t.Errorf("%s: %d %s, want %d containing %q", name, w.Code, w.Body.String(), code, contains)
		}
	}
	reply := func(userID string, roles []string, body string) *httptest.ResponseRecorder {
		return call("POST", "/petitions/{id}/reply", "/petitions/"+id+"/reply", body, userID, roles, h.ReplyPetition)
	}
	officials, admins := []string{"official"}, []string{"admin"}
	text := `{"outcome":"replied","response":"A site is being looked for."}`

	want("admin without a source", reply(admin, admins, text), http.StatusBadRequest, "source link")
	want("another department", reply(outsider, officials, text), http.StatusForbidden, "")
	want("own department", reply(official, officials, text), http.StatusOK, ` official","responseSource":"official"`)
	want("unknown field", reply(official, officials, `{"outcome":"replied","title":"x"}`), http.StatusBadRequest, "")
	old := func(userID string, roles []string) *httptest.ResponseRecorder {
		return call("POST", "/proposals/{id}/respond", "/proposals/"+id+"/respond",
			`{"status":"accepted","response":"Accepted."}`, userID, roles, h.RespondProposal)
	}
	want("old route, another department", old(outsider, officials), http.StatusForbidden, "")
	want("old route, admin", old(admin, admins), http.StatusOK, `"responderName":"Recorded by NammaTN"`)

	visibility := func(body string) *httptest.ResponseRecorder {
		return call("PUT", "/admin/petitions/{id}/visibility", "/admin/petitions/"+id+"/visibility", body, admin, admins, h.AdminSetPetitionVisibility)
	}
	want("bad reason", visibility(`{"visibility":"hidden","reason":"rude"}`), http.StatusBadRequest, "reason")
	want("patch cannot reword", call("PATCH", "/admin/petitions/{id}", "/admin/petitions/"+id, `{"title":"New"}`, admin, admins, h.AdminUpdatePetition),
		http.StatusBadRequest, "")
	want("patch area", call("PATCH", "/admin/petitions/{id}", "/admin/petitions/"+id, `{"area":"Anna Nagar"}`, admin, admins, h.AdminUpdatePetition),
		http.StatusOK, `"area":"Anna Nagar"`)
	patch := func(body string) *httptest.ResponseRecorder {
		return call("PATCH", "/admin/petitions/{id}", "/admin/petitions/"+id, body, admin, admins, h.AdminUpdatePetition)
	}
	var districts []int
	if err := pool.QueryRow(ctx, `SELECT array_agg(id) FROM (SELECT id FROM districts ORDER BY id LIMIT 3) d`).Scan(&districts); err != nil {
		t.Fatalf("districts: %v", err)
	}
	if len(districts) == 3 {
		list := fmt.Sprintf("[%d,%d,%d]", districts[0], districts[1], districts[2])
		want("patch district list", patch(`{"districtIds":`+list+`,"topic":"health"}`), http.StatusOK, `"topic":"health","topicName":"Health"`)
		want("district list is statewide", patch(`{"topic":"health"}`), http.StatusOK, `"statewide":true,"districtId":null`)
		want("district list with statewide false", patch(`{"districtIds":`+list+`,"statewide":false}`), http.StatusBadRequest, "statewide")
		want("one-district list", patch(fmt.Sprintf(`{"districtIds":[%d]}`, districts[0])), http.StatusBadRequest, "2 to 10")
		want("unknown topic", patch(`{"topic":"weather"}`), http.StatusBadRequest, "topic")
		w := patch(`{"districtIds":[],"topic":""}`)
		want("plain statewide", w, http.StatusOK, `"topic":""`)
		if strings.Contains(w.Body.String(), `"districts"`) {
			t.Errorf("plain statewide still lists districts: %s", w.Body.String())
		}
	}
	topics := httptest.NewRecorder()
	h.PetitionTopics(topics, httptest.NewRequest("GET", "/petitions/topics", nil))
	want("topics", topics, http.StatusOK, `{"slug":"roads-transport","name":"Roads and transport","nameLocal":"சாலைகள் மற்றும் போக்குவரத்து"}`)
	want("merge into itself", call("POST", "/admin/petitions/{id}/merge", "/admin/petitions/"+id+"/merge", `{"intoId":`+id+`}`, admin, admins, h.AdminMergePetition),
		http.StatusBadRequest, "itself")

	// The content-report queue can now hide a petition.
	if err := mod.FlagContent(ctx, outsider, "proposal", id, "spam", ""); err != nil {
		t.Fatalf("flag: %v", err)
	}
	items, err := mod.ListOpenFlaggedItems(ctx)
	if err != nil {
		t.Fatalf("queue: %v", err)
	}
	for _, it := range items {
		if it.TargetType == "proposal" && it.TargetID == id && (it.IsPublic == nil || !*it.IsPublic) {
			t.Errorf("isPublic = %v", it.IsPublic)
		}
	}
	want("queue hide", call("POST", "/admin/flags/action", "/admin/flags/action",
		`{"targetType":"proposal","targetId":"`+id+`","action":"hide"}`, admin, admins, queue.AdminActOnFlag), http.StatusOK, "ok")
	got, err := s.GetPetition(ctx, p.ID, admin, true)
	if err != nil || got.DisplayStatus != "hidden" || got.HiddenReason != "moderation" {
		t.Errorf("after queue hide: %+v %v", got, err)
	}
	// Reported again while hidden: the queue still clears it.
	if err := mod.FlagContent(ctx, official, "proposal", id, "spam", ""); err != nil {
		t.Fatalf("flag: %v", err)
	}
	want("queue hide again", call("POST", "/admin/flags/action", "/admin/flags/action",
		`{"targetType":"proposal","targetId":"`+id+`","action":"hide"}`, admin, admins, queue.AdminActOnFlag), http.StatusOK, "ok")
	var open int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM content_flags WHERE target_type='proposal' AND target_id=$1 AND status='open'`, id).Scan(&open); err != nil || open != 0 {
		t.Errorf("open flags = %d (%v)", open, err)
	}
	want("old route, hidden", old(admin, admins), http.StatusNotFound, "")
	want("publish again", visibility(`{"visibility":"published"}`), http.StatusOK, `"displayStatus":"accepted"`)
}

// Check saves nothing; create answers 201, then 200 for a repeat, 422 with the
// problems, or 400 for a place or department that does not exist.
func TestPetitionCheckAndCreateHTTP(t *testing.T) {
	pool := petitionPool(t)
	ctx := context.Background()
	s := store.NewParticipationStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatalf("schema: %v", err)
	}
	h := NewParticipationHandler(s, store.NewOfficialStore(pool))
	var userID, otherID, word string
	for _, p := range []*string{&userID, &otherID} {
		// A month old: the review gate holds a brand-new account's first post.
		if err := pool.QueryRow(ctx, `INSERT INTO users (email, display_name, created_at)
			VALUES ('pq-' || gen_random_uuid()::text || '@example.com', 'Kavitha R', now() - interval '30 days') RETURNING id`).Scan(p); err != nil {
			t.Fatalf("user: %v", err)
		}
	}
	// Letters only, so the titles below do not collide between runs.
	if err := pool.QueryRow(ctx, `SELECT translate($1, '0123456789-', 'ghijklmnop')`, userID[:13]).Scan(&word); err != nil {
		t.Fatal(err)
	}
	mine := func() (n int) {
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM proposals WHERE author_user_id IN ($1,$2)`, userID, otherID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM proposals WHERE author_user_id IN ($1,$2)`, userID, otherID)
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE id IN ($1,$2)`, userID, otherID)
	})

	router := chi.NewRouter()
	router.Post("/petitions", h.CreatePetition)
	router.Post("/petitions/check", h.CheckPetition)
	post := func(path, user string, body map[string]any) (int, map[string]any, string) {
		raw, _ := json.Marshal(body)
		req := httptest.NewRequest("POST", path, strings.NewReader(string(raw)))
		req = req.WithContext(auth.WithClaims(req.Context(), &auth.Claims{UserID: user}))
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		var out map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return w.Code, out, w.Body.String()
	}
	draft := map[string]any{
		"title":     "  A public\nlibrary near " + word + " ",
		"body":      "Students travel very far to read. Please open a public library with evening hours.\x00",
		"statewide": true,
	}
	with := func(k string, v any) map[string]any {
		out := map[string]any{}
		for key, val := range draft {
			out[key] = val
		}
		out[k] = v
		return out
	}

	// The junk that was on the board is never saved.
	for _, junk := range []map[string]any{
		with("title", "Road"), with("title", "Help me"), with("body", ""), with("body", "do needful"),
		with("statewide", false), with("area", "call 9000000000"),
	} {
		code, out, raw := post("/petitions", userID, junk)
		if code != 422 || out["code"] != "petition_quality" || out["error"] == "" || len(out["problems"].([]any)) == 0 {
			t.Errorf("junk %v = %d %s", junk["title"], code, raw)
		}
	}
	for name, bad := range map[string]map[string]any{
		"district":      with("districtId", 2_000_000_000),
		"zero district": with("districtId", 0),
		"department":    with("departmentSlug", "no-such-department"),
		"long area":     with("area", strings.Repeat("a b ", 30)),
	} {
		if code, _, raw := post("/petitions", userID, bad); code != 400 {
			t.Errorf("%s = %d %s", name, code, raw)
		}
	}
	code, out, raw := post("/petitions/check", userID, draft)
	if code != 200 || len(out["problems"].([]any)) != 0 || len(out["warnings"].([]any)) != 0 || len(out["similar"].([]any)) != 0 {
		t.Fatalf("check = %d %s", code, raw)
	}
	if n := mine(); n != 0 {
		t.Fatalf("saved %d rows before publishing", n)
	}

	code, out, raw = post("/petitions", userID, draft)
	if code != 201 || out["signatureCount"] != 1.0 || out["signed"] != true || out["mine"] != true ||
		out["title"] != "A public library near "+word || strings.Contains(raw, userID) {
		t.Fatalf("create = %d %s", code, raw)
	}
	id := out["id"]
	// A second tap, even with the body changed, returns the first.
	code, out, raw = post("/petitions", userID, with("body", "x"))
	if code != 200 || out["id"] != id || mine() != 1 {
		t.Fatalf("repeat = %d %s", code, raw)
	}
	code, out, raw = post("/petitions", otherID, draft)
	if code != 422 || mine() != 1 {
		t.Fatalf("duplicate = %d %s", code, raw)
	}
	problem := out["problems"].([]any)[0].(map[string]any)
	if problem["code"] != "duplicate" || problem["petitionId"] != id {
		t.Errorf("duplicate problem = %v", problem)
	}
	code, out, raw = post("/petitions/check", otherID, draft)
	if code != 200 || out["warnings"].([]any)[0] != "similar" || out["similar"].([]any)[0].(map[string]any)["id"] != id {
		t.Errorf("check after publish = %d %s", code, raw)
	}
}

// The X route answers for any visitor, but says nothing about a petition they
// may not see.
func TestPetitionXHTTP(t *testing.T) {
	pool := petitionPool(t)
	ctx := context.Background()
	s := store.NewParticipationStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatalf("schema: %v", err)
	}
	if err := store.NewModerationStore(pool).EnsureSchema(ctx); err != nil {
		t.Fatalf("moderation schema: %v", err)
	}
	social := store.NewSocialStore(pool, "https://nammatn.in", nil, nil)
	if err := social.EnsureSchema(ctx); err != nil {
		t.Fatalf("social schema: %v", err)
	}
	h := NewSocialHandler(social, s)
	var userID string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, display_name)
		VALUES ('px-' || gen_random_uuid()::text || '@example.com', 'Kavitha R') RETURNING id`).Scan(&userID); err != nil {
		t.Fatalf("user: %v", err)
	}
	p, err := s.CreateProposal(ctx, store.CreateProposalInput{Title: "Open the library on Sundays", AuthorID: userID})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM proposals WHERE author_user_id=$1`, userID)
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE id=$1`, userID)
	})

	router := chi.NewRouter()
	router.Get("/petitions/{id}/x", h.PetitionPost)
	get := func(id, user string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", "/petitions/"+id+"/x?lang=ta", nil)
		if user != "" {
			req = req.WithContext(auth.WithClaims(req.Context(), &auth.Claims{UserID: user}))
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}
	id := strconv.Itoa(p.ID)
	if w := get(id, ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"eligible":false,"draft":null,"recipients":[],"missing":[]`) {
		t.Fatalf("below the milestone = %d %s", w.Code, w.Body.String())
	}
	if _, err := pool.Exec(ctx, `UPDATE proposals SET milestone_level=1, milestone_at=now() WHERE id=$1`, p.ID); err != nil {
		t.Fatal(err)
	}
	w := get(id, "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"eligible":true`) || !strings.Contains(w.Body.String(), "பதிலளிக்கவும்") ||
		!strings.Contains(w.Body.String(), "https://nammatn.in/makkal-arangam/"+id) {
		t.Fatalf("at the milestone = %d %s", w.Code, w.Body.String())
	}
	if _, err := pool.Exec(ctx, `UPDATE proposals SET visibility='hidden' WHERE id=$1`, p.ID); err != nil {
		t.Fatal(err)
	}
	if w := get(id, ""); w.Code != 404 {
		t.Fatalf("hidden to a visitor = %d %s", w.Code, w.Body.String())
	}
	if w := get(id, userID); w.Code != 200 || !strings.Contains(w.Body.String(), `"eligible":false`) {
		t.Fatalf("hidden to its author = %d %s", w.Code, w.Body.String())
	}
	for _, bad := range []string{"abc", "0", "99999999999"} {
		if w := get(bad, ""); w.Code != 400 {
			t.Errorf("id %s = %d", bad, w.Code)
		}
	}
}
