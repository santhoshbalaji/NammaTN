package handler

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/livecontacts"
	"nammatn/backend/internal/store"
)

// Department-wise Secretaries to the Government of Tamil Nadu.
const secretariesURL = livecontacts.SecretariesURL

// Shared parsing helpers (the parsers live in internal/livecontacts so the
// live-contacts endpoints and these admin syncs cannot drift apart).
var (
	cleanText   = livecontacts.CleanText
	firstGroup  = livecontacts.FirstGroup
	decodeEmail = livecontacts.DecodeEmail
)

// SyncSecretaries fetches the official Secretaries page server-side, parses it,
// and updates the matching departments' Secretary posts in the database.
func (h *DepartmentHandler) SyncSecretaries(w http.ResponseWriter, r *http.Request) {
	secs, err := fetchSecretaries(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusBadGateway, "could not fetch the Secretaries page from tn.gov.in")
		return
	}
	if len(secs) == 0 {
		httputil.WriteError(w, http.StatusBadGateway, "no secretaries could be parsed from the source page")
		return
	}
	matched, unmatched, err := h.departments.SyncSecretaries(r.Context(), secs)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not update secretaries")
		return
	}
	if unmatched == nil {
		unmatched = []string{}
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"synced":    matched,
		"parsed":    len(secs),
		"unmatched": unmatched,
	})
}

func fetchSecretaries(ctx context.Context) ([]store.SecretaryInput, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, secretariesURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", livecontacts.UserAgent)

	client := &http.Client{Timeout: 25 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("source returned status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	return parseSecretaries(string(body)), nil
}

// parseSecretaries maps the source blocks to Secretary posts. Phone and email
// are deliberately dropped: they are fetched live, never stored.
func parseSecretaries(page string) []store.SecretaryInput {
	var out []store.SecretaryInput
	for _, sec := range livecontacts.ParseSecretaries(page) {
		out = append(out, store.SecretaryInput{
			Department:  sec.Department,
			Name:        sec.Name,
			Designation: sec.Designation,
		})
	}
	return out
}
