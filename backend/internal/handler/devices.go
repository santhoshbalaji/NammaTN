package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// DeviceHandler manages the push device-token registry: the apps register their
// APNs/FCM token here after the user grants notification permission, and
// unregister it on logout.
type DeviceHandler struct {
	devices *store.DeviceStore
}

func NewDeviceHandler(devices *store.DeviceStore) *DeviceHandler {
	return &DeviceHandler{devices: devices}
}

var validDevicePlatforms = map[string]bool{"ios": true, "android": true, "web": true}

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
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "platform must be ios, android, or web")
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
