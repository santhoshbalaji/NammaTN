package handler

import (
	"encoding/json"
	"net/http"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

type ProfileHandler struct {
	users    *store.UserStore
	location *store.LocationStore
}

func NewProfileHandler(users *store.UserStore, location *store.LocationStore) *ProfileHandler {
	return &ProfileHandler{users: users, location: location}
}

// Get returns the authenticated user's full profile with jurisdiction names.
func (h *ProfileHandler) Get(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	profile, err := h.users.GetProfile(r.Context(), claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load profile")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, profile)
}

// Update saves profile fields and returns the refreshed profile.
func (h *ProfileHandler) Update(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req store.UpdateProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := h.users.UpdateProfile(r.Context(), claims.UserID, req); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not update profile")
		return
	}
	profile, err := h.users.GetProfile(r.Context(), claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load profile")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, profile)
}

type resolveLocationReq struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

// ResolveLocation takes a GPS coordinate and returns the matching revenue
// jurisdiction (district / taluk / village) using PostGIS point-in-polygon.
func (h *ProfileHandler) ResolveLocation(w http.ResponseWriter, r *http.Request) {
	var req resolveLocationReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Lat == 0 && req.Lon == 0 {
		httputil.WriteError(w, http.StatusBadRequest, "lat and lon are required")
		return
	}
	result, err := h.location.ResolveLocation(r.Context(), req.Lat, req.Lon)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not resolve location")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, result)
}
