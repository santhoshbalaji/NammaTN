package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/push"
	"nammatn/backend/internal/store"
	"nammatn/backend/internal/webpush"
)

// DeviceHandler manages the push device-token registry: the apps register their
// APNs/FCM token here after the user grants notification permission, and
// unregister it on logout.
type DeviceHandler struct {
	devices *store.DeviceStore
}

type webPushRequest struct {
	Subscription webpush.Subscription `json:"subscription"`
	Locale       string               `json:"locale,omitempty"`
}

func readWebPush(w http.ResponseWriter, r *http.Request) (*webPushRequest, bool) {
	var req webPushRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&req); err != nil || !req.Subscription.Valid() {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "this browser's alerts are not supported")
		return nil, false
	}
	return &req, true
}

// RegisterWeb sends the caller's notifications to this browser too. A browser
// belongs to one account: the last one to ask.
func (h *DeviceHandler) RegisterWeb(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteErrorCode(w, http.StatusUnauthorized, httputil.CodeUnauthorized, "sign in required")
		return
	}
	req, ok := readWebPush(w, r)
	if !ok {
		return
	}
	if err := h.devices.Register(r.Context(), claims.UserID, string(push.PlatformWeb), push.WebToken(req.Subscription), "", deviceLocale(req.Locale, r.Header.Get("Accept-Language"))); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not turn the alerts on")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// UnregisterWeb stops account notifications on this browser. No sign-in is
// needed: the session is often gone by then, and only this browser knows its
// subscription's secret.
func (h *DeviceHandler) UnregisterWeb(w http.ResponseWriter, r *http.Request) {
	req, ok := readWebPush(w, r)
	if !ok {
		return
	}
	if err := h.devices.Prune(r.Context(), push.WebToken(req.Subscription)); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not turn the alerts off")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func NewDeviceHandler(devices *store.DeviceStore) *DeviceHandler {
	return &DeviceHandler{devices: devices}
}

var validDevicePlatforms = map[string]bool{"ios": true, "android": true}

type deviceRequest struct {
	Platform string `json:"platform"`
	Token    string `json:"token"`
	// Locale is the app's UI language ("ta" | "en"). Optional: when absent the
	// Accept-Language header decides. It selects Tamil push copy.
	Locale string `json:"locale,omitempty"`
}

// deviceLocale normalises the registered UI language to "ta" or "en".
func deviceLocale(explicit, acceptLanguage string) string {
	v := strings.ToLower(strings.TrimSpace(explicit))
	if v == "" {
		v = strings.ToLower(strings.TrimSpace(acceptLanguage))
	}
	if strings.HasPrefix(v, "ta") {
		return "ta"
	}
	return "en"
}

// Register upserts the caller's push token. The app version is read from the
// X-Client-Version header (set by every native client) so the registry doubles
// as a per-device version inventory.
func (h *DeviceHandler) Register(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteErrorCode(w, http.StatusUnauthorized, httputil.CodeUnauthorized, "sign in required")
		return
	}
	var req deviceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "invalid request body")
		return
	}
	req.Platform = strings.ToLower(strings.TrimSpace(req.Platform))
	req.Token = strings.TrimSpace(req.Token)
	if !validDevicePlatforms[req.Platform] {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "platform must be ios or android")
		return
	}
	if req.Token == "" {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "token is required")
		return
	}
	if err := h.devices.Register(r.Context(), claims.UserID, req.Platform, req.Token, clientVersion(r), deviceLocale(req.Locale, r.Header.Get("Accept-Language"))); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not register device")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// Unregister removes the caller's push token (logout / permission revoked).
func (h *DeviceHandler) Unregister(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteErrorCode(w, http.StatusUnauthorized, httputil.CodeUnauthorized, "sign in required")
		return
	}
	var req deviceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "invalid request body")
		return
	}
	req.Token = strings.TrimSpace(req.Token)
	if req.Token == "" {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "token is required")
		return
	}
	if err := h.devices.Delete(r.Context(), claims.UserID, req.Token); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not unregister device")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
}
