package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
	"nammatn/backend/internal/xsocial"
)

// SocialHandler serves citizen-posted X accountability: the per-issue tracker
// (drafts, recipients, escalation stage, public timeline), recording post
// links, the government X directory admin, and the short /i/{id} share link.
type SocialHandler struct {
	social    *store.SocialStore
	petitions *store.ParticipationStore
}

func NewSocialHandler(s *store.SocialStore, petitions *store.ParticipationStore) *SocialHandler {
	return &SocialHandler{social: s, petitions: petitions}
}

func socialID(w http.ResponseWriter, r *http.Request, param string) (int, bool) {
	id, err := strconv.Atoi(chi.URLParam(r, param))
	if err != nil || id <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "invalid id")
		return 0, false
	}
	return id, true
}

// socialErrors maps store/xsocial errors to a status and a stable code the
// clients translate (the English message is a fallback).
var socialErrors = []struct {
	err    error
	status int
	code   string
}{
	{xsocial.ErrPostNotFound, http.StatusNotFound, "x_post_not_found"},
	{xsocial.ErrBadPostURL, http.StatusUnprocessableEntity, "x_bad_link"},
	{xsocial.ErrUnavailable, http.StatusBadGateway, "x_unavailable"},
	{store.ErrXDuplicate, http.StatusConflict, "x_duplicate"},
	{store.ErrSocialConflict, http.StatusConflict, "x_conflict"},
	{store.ErrXIneligible, http.StatusForbidden, "x_ineligible"},
	{store.ErrXForbidden, http.StatusForbidden, "x_forbidden"},
	{store.ErrXCardForbidden, http.StatusForbidden, "x_card_forbidden"},
	{store.ErrXUnrelated, http.StatusUnprocessableEntity, "x_unrelated"},
	{store.ErrXNotOfficial, http.StatusUnprocessableEntity, "x_not_official"},
	{store.ErrXNoThread, http.StatusUnprocessableEntity, "x_no_thread"},
	{store.ErrXWrongAuthor, http.StatusUnprocessableEntity, "x_wrong_author"},
	{store.ErrXStageUnavailable, http.StatusUnprocessableEntity, "x_stage_unavailable"},
	{store.ErrXCardInvalid, http.StatusUnprocessableEntity, "x_card_invalid"},
	{store.ErrXBadHandle, http.StatusUnprocessableEntity, "x_bad_handle"},
	{store.ErrXBadSuggestion, http.StatusUnprocessableEntity, "x_bad_suggestion"},
	{store.ErrXUnknownTag, http.StatusUnprocessableEntity, "x_unknown_tag"},
	{store.ErrXDuplicateReport, http.StatusConflict, "x_duplicate_report"},
	{store.ErrXTooManyReports, http.StatusTooManyRequests, "x_too_many_reports"},
}

func socialError(w http.ResponseWriter, err error) {
	for _, e := range socialErrors {
		if errors.Is(err, e.err) {
			httputil.WriteErrorCode(w, e.status, e.code, e.err.Error())
			return
		}
	}
	var pgErr *pgconn.PgError
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		httputil.WriteErrorCode(w, http.StatusNotFound, "not_found", "record not found")
	case errors.As(err, &pgErr):
		httputil.WriteErrorCode(w, http.StatusBadRequest, "x_invalid", "invalid or conflicting record")
	default:
		httputil.WriteErrorCode(w, http.StatusBadRequest, "x_invalid", err.Error())
	}
}

func socialBody(w http.ResponseWriter, r *http.Request, limit int64, out any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
	d.DisallowUnknownFields()
	if err := d.Decode(out); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return false
	}
	return true
}

func socialViewer(r *http.Request) (string, bool) {
	c, ok := auth.ClaimsFromContext(r.Context())
	if !ok || c == nil {
		return "", false
	}
	return c.UserID, claimsHaveRole(r, "admin")
}

func socialAdmin(w http.ResponseWriter, r *http.Request) (string, bool) {
	user, admin := socialViewer(r)
	if !admin {
		httputil.WriteError(w, http.StatusForbidden, "admin role required")
		return "", false
	}
	return user, true
}

// Tracker — GET /issues/{id}/x (public; optional auth personalises the draft).
func (h *SocialHandler) Tracker(w http.ResponseWriter, r *http.Request) {
	id, ok := socialID(w, r, "id")
	if !ok {
		return
	}
	user, admin := socialViewer(r)
	lang := "en"
	if r.URL.Query().Get("lang") == "ta" {
		lang = "ta"
	}
	t, err := h.social.Tracker(r.Context(), id, user, admin, lang)
	if err != nil {
		socialError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	httputil.WriteJSON(w, http.StatusOK, t)
}

// PetitionPost — GET /petitions/{id}/x?lang=en|ta: the pre-filled post for a
// petition that reached a milestone. A petition the viewer may not see is 404.
func (h *SocialHandler) PetitionPost(w http.ResponseWriter, r *http.Request) {
	id, ok := positiveInt32(chi.URLParam(r, "id"))
	if !ok {
		httputil.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	user, admin := socialViewer(r)
	lang := "en"
	if r.URL.Query().Get("lang") == "ta" {
		lang = "ta"
	}
	p, err := h.petitions.GetPetition(r.Context(), id, user, admin)
	if errors.Is(err, store.ErrNotFound) {
		httputil.WriteError(w, http.StatusNotFound, "petition not found")
		return
	}
	var out store.PetitionX
	if err == nil {
		out, err = h.social.PetitionDraft(r.Context(), p, lang)
	}
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not prepare the post")
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	httputil.WriteJSON(w, http.StatusOK, out)
}

type xLinkBody struct {
	URL   string `json:"url"`
	Stage string `json:"stage"`
}

// RecordPost — POST /issues/{id}/x/posts {url, stage}.
func (h *SocialHandler) RecordPost(w http.ResponseWriter, r *http.Request) {
	id, ok := socialID(w, r, "id")
	if !ok {
		return
	}
	var in xLinkBody
	if !socialBody(w, r, 4<<10, &in) {
		return
	}
	user, _ := socialViewer(r)
	p, err := h.social.RecordPost(r.Context(), id, user, in.URL, in.Stage)
	if err != nil {
		socialError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, p)
}

// RecordResponse — POST /issues/{id}/x/responses {url}.
func (h *SocialHandler) RecordResponse(w http.ResponseWriter, r *http.Request) {
	id, ok := socialID(w, r, "id")
	if !ok {
		return
	}
	var in xLinkBody
	if !socialBody(w, r, 4<<10, &in) {
		return
	}
	user, _ := socialViewer(r)
	p, err := h.social.RecordResponse(r.Context(), id, user, in.URL)
	if err != nil {
		socialError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, p)
}

// SetCard — POST /issues/{id}/x/card {url, stage} (reporter or admin).
func (h *SocialHandler) SetCard(w http.ResponseWriter, r *http.Request) {
	id, ok := socialID(w, r, "id")
	if !ok {
		return
	}
	var in xLinkBody
	if !socialBody(w, r, 4<<10, &in) {
		return
	}
	user, admin := socialViewer(r)
	if err := h.social.SetCard(r.Context(), id, user, admin, strings.TrimSpace(in.URL), in.Stage); err != nil {
		socialError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// RecordTagEdit — POST /issues/{id}/x/tag-edits {stage, used[]}: the tags
// the citizen kept/added when pressing Post (suggested side is server-computed).
func (h *SocialHandler) RecordTagEdit(w http.ResponseWriter, r *http.Request) {
	id, ok := socialID(w, r, "id")
	if !ok {
		return
	}
	var in struct {
		Stage string   `json:"stage"`
		Used  []string `json:"used"`
	}
	if !socialBody(w, r, 4<<10, &in) {
		return
	}
	user, _ := socialViewer(r)
	if err := h.social.RecordTagEdit(r.Context(), id, user, in.Stage, in.Used); err != nil {
		socialError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// SuggestHandle — POST /issues/{id}/x/handle-suggestions.
func (h *SocialHandler) SuggestHandle(w http.ResponseWriter, r *http.Request) {
	id, ok := socialID(w, r, "id")
	if !ok {
		return
	}
	var in store.XHandleSuggestionInput
	if !socialBody(w, r, 8<<10, &in) {
		return
	}
	user, _ := socialViewer(r)
	if err := h.social.SuggestHandle(r.Context(), id, user, in); err != nil {
		socialError(w, err)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

// Feedback — GET /admin/social/feedback?status=new|accepted|rejected.
func (h *SocialHandler) Feedback(w http.ResponseWriter, r *http.Request) {
	if _, ok := socialAdmin(w, r); !ok {
		return
	}
	fb, err := h.social.Feedback(r.Context(), r.URL.Query().Get("status"))
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load citizen feedback")
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	httputil.WriteJSON(w, http.StatusOK, fb)
}

// ReviewFeedback — POST /admin/social/feedback/review.
func (h *SocialHandler) ReviewFeedback(w http.ResponseWriter, r *http.Request) {
	admin, ok := socialAdmin(w, r)
	if !ok {
		return
	}
	var in store.XFeedbackReview
	if !socialBody(w, r, 16<<10, &in) {
		return
	}
	applied, err := h.social.ReviewFeedback(r.Context(), in, admin)
	if err != nil {
		socialError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"appliedAsCandidate": applied})
}

// Remove — DELETE /issues/{id}/x/{kind}/{itemId} (contributor or admin).
func (h *SocialHandler) Remove(w http.ResponseWriter, r *http.Request) {
	id, ok := socialID(w, r, "id")
	if !ok {
		return
	}
	item, ok := socialID(w, r, "itemId")
	if !ok {
		return
	}
	kind := chi.URLParam(r, "kind")
	if kind != "posts" && kind != "responses" {
		httputil.WriteError(w, http.StatusNotFound, "not found")
		return
	}
	user, admin := socialViewer(r)
	if err := h.social.Remove(r.Context(), id, kind, item, user, admin, r.URL.Query().Get("reason")); err != nil {
		socialError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ── Admin: government X directory + official handles ─────────────────────

func (h *SocialHandler) Directory(w http.ResponseWriter, r *http.Request) {
	if _, ok := socialAdmin(w, r); !ok {
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	items, err := h.social.Directory(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load government X directory")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

func (h *SocialHandler) SaveAgency(w http.ResponseWriter, r *http.Request) {
	admin, ok := socialAdmin(w, r)
	if !ok {
		return
	}
	var in store.SocialAgencySave
	if !socialBody(w, r, 256<<10, &in) { // up to 24 contacts with bounded evidence
		return
	}
	a, err := h.social.SaveAgency(r.Context(), in, admin)
	if err != nil {
		socialError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, a)
}

func (h *SocialHandler) AgencyHistory(w http.ResponseWriter, r *http.Request) {
	if _, ok := socialAdmin(w, r); !ok {
		return
	}
	id, ok := socialID(w, r, "id")
	if !ok {
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	items, err := h.social.AgencyHistory(r.Context(), id)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load directory history")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

func (h *SocialHandler) OfficialHandles(w http.ResponseWriter, r *http.Request) {
	if _, ok := socialAdmin(w, r); !ok {
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	items, err := h.social.OfficialHandles(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load official handles")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

func (h *SocialHandler) SaveOfficialHandle(w http.ResponseWriter, r *http.Request) {
	admin, ok := socialAdmin(w, r)
	if !ok {
		return
	}
	var in store.XOfficialHandle
	if !socialBody(w, r, 16<<10, &in) {
		return
	}
	out, err := h.social.SaveOfficialHandle(r.Context(), in, admin)
	if err != nil {
		socialError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, out)
}

// ── Short share link ──────────────────────────────────────────────────────

var shareTemplate = template.Must(template.New("share").Parse(`<!doctype html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>{{.Title}} · NammaTN</title>
<meta name="description" content="{{.Description}}">
<link rel="canonical" href="{{.Canonical}}">
<meta property="og:site_name" content="NammaTN">
<meta property="og:type" content="article">
<meta property="og:title" content="{{.Title}}">
<meta property="og:description" content="{{.Description}}">
<meta property="og:url" content="{{.Canonical}}">
<meta property="og:image" content="{{.Image}}">
<meta name="twitter:card" content="{{.Card}}">
<meta name="twitter:title" content="{{.Title}}">
<meta name="twitter:description" content="{{.Description}}">
<meta name="twitter:image" content="{{.Image}}">
<meta http-equiv="refresh" content="0;url={{.Canonical}}">
</head><body><p><a href="{{.Canonical}}">Open this report on NammaTN</a></p></body></html>`))

// ShareLink — GET /i/{id}. The SPA is client-rendered, so link unfurlers (X,
// WhatsApp, Facebook) see no per-issue tags on /issues/{id}. This tiny page
// carries the Open Graph card (report photo + title) and redirects people to
// the issue page. Private/sensitive reports get a generic card.
func (h *SocialHandler) ShareLink(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		http.NotFound(w, r)
		return
	}
	base := h.social.PublicBase()
	c, err := h.social.ShareCard(r.Context(), id)
	if err != nil {
		http.Error(w, "temporarily unavailable", http.StatusServiceUnavailable)
		return
	}
	data := struct{ Title, Description, Canonical, Image, Card string }{
		Title:       "A citizen report on NammaTN",
		Description: "Report civic issues and track government progress across Tamil Nadu.",
		Canonical:   fmt.Sprintf("%s/issues/%d", base, id),
		Image:       base + "/assets/logo/icon-512.png",
		Card:        "summary",
	}
	if c.Found {
		data.Title = c.Title
		desc := strings.TrimSpace(c.Description)
		if r := []rune(desc); len(r) > 180 {
			desc = string(r[:179]) + "…"
		}
		if c.Place != "" {
			desc = strings.TrimSpace(c.Place + " — " + desc)
		}
		if desc != "" {
			data.Description = desc
		}
		if c.Image != "" {
			data.Image, data.Card = c.Image, "summary_large_image"
		}

	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	// A branded card changes per escalation stage, so keep it fresh.
	cache := "public, max-age=300"
	if c.Branded {
		cache = "public, max-age=60"
	}
	w.Header().Set("Cache-Control", cache)
	w.Header().Set("Content-Security-Policy", "default-src 'none'; img-src https:; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
	_ = shareTemplate.Execute(w, data)
}
