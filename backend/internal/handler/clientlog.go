package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"nammatn/backend/internal/httputil"
)

// ClientLogHandler receives frontend error reports — without it, citizen-facing
// JS errors are invisible to the operator. Reports land in the server log
// (docker logs) rather than a third-party service, matching the privacy posture.
type ClientLogHandler struct{}

func NewClientLogHandler() *ClientLogHandler { return &ClientLogHandler{} }

type clientLogRequest struct {
	Message string `json:"message"`
	URL     string `json:"url"`
	Stack   string `json:"stack"`
}

func clip(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) > n {
		return s[:n]
	}
	return s
}

func (h *ClientLogHandler) Log(w http.ResponseWriter, r *http.Request) {
	var req clientLogRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Message) == "" {
		httputil.WriteError(w, http.StatusBadRequest, "message is required")
		return
	}
	// Single structured line; stack flattened so one error = one log row.
	log.Printf("[client-error] url=%q msg=%q stack=%q",
		clip(req.URL, 300), clip(req.Message, 500), strings.ReplaceAll(clip(req.Stack, 1500), "\n", " | "))
	httputil.WriteJSON(w, http.StatusAccepted, map[string]bool{"ok": true})
}
