package handler

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// DataRightsHandler serves the DPDP data-principal rights: a machine-readable
// export of everything the platform holds about the signed-in user, and
// self-service account erasure. Both act only on the caller's own account.
type DataRightsHandler struct {
	pool  *pgxpool.Pool
	users *store.UserStore
}

func NewDataRightsHandler(pool *pgxpool.Pool, users *store.UserStore) *DataRightsHandler {
	return &DataRightsHandler{pool: pool, users: users}
}

// Export returns a JSON download of the user's profile, reports, votes, follows,
// notifications and registered devices — the DPDP "right to access".
func (h *DataRightsHandler) Export(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteErrorCode(w, http.StatusUnauthorized, httputil.CodeUnauthorized, "sign in required")
		return
	}
	uid := claims.UserID
	ctx := r.Context()

	out := map[string]any{
		"exportedFor":   claims.Email,
		"account":       h.rows(ctx, `SELECT email, display_name, auth_provider, phone, address, district_id, taluk_id, village_id, assembly_constituency_id, created_at FROM users WHERE id=$1`, uid),
		"roles":         h.rows(ctx, `SELECT r.name FROM user_roles ur JOIN roles r ON r.id = ur.role_id WHERE ur.user_id=$1`, uid),
		"reports":       h.rows(ctx, `SELECT id, title, description, category_id, report_status, fix_status, is_public, created_at FROM issues WHERE reporter_user_id=$1 ORDER BY created_at`, uid),
		"votes":         h.rows(ctx, `SELECT issue_id, gate, value, updated_at FROM issue_votes WHERE user_id=$1`, uid),
		"follows":       h.rows(ctx, `SELECT issue_id FROM issue_follows WHERE user_id=$1`, uid),
		"notifications": h.rows(ctx, `SELECT type, title, body, issue_id, created_at FROM notifications WHERE user_id=$1 ORDER BY created_at`, uid),
		"devices":       h.rows(ctx, `SELECT platform, app_version, created_at, last_seen_at FROM device_tokens WHERE user_id=$1`, uid),
		"productFeedback": h.rows(ctx, `SELECT reference_code, category, rating, message, page_path, locale, allow_contact, status, priority, admin_response, created_at, updated_at
			FROM product_feedback WHERE user_id=$1 ORDER BY created_at`, uid),
	}

	w.Header().Set("Content-Disposition", "attachment; filename=\"nammatn-my-data.json\"")
	httputil.WriteJSON(w, http.StatusOK, out)
}

// rows runs a query and returns the result as a slice of column→value maps,
// degrading to an empty slice on error so a single missing table never aborts
// the whole export.
func (h *DataRightsHandler) rows(ctx context.Context, sql string, args ...any) []map[string]any {
	out := []map[string]any{}
	rs, err := h.pool.Query(ctx, sql, args...)
	if err != nil {
		return out
	}
	defer rs.Close()
	fields := rs.FieldDescriptions()
	for rs.Next() {
		vals, err := rs.Values()
		if err != nil {
			break
		}
		row := make(map[string]any, len(fields))
		for i, fd := range fields {
			row[string(fd.Name)] = vals[i]
		}
		out = append(out, row)
	}
	return out
}

// DeleteMe erases the caller's own account (DPDP "right to erasure"). Authored
// public reports are retained but fully anonymized (see UserStore.DeleteUser).
func (h *DataRightsHandler) DeleteMe(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteErrorCode(w, http.StatusUnauthorized, httputil.CodeUnauthorized, "sign in required")
		return
	}
	if err := h.users.DeleteUser(r.Context(), claims.UserID); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not delete account")
		return
	}
	// The user's refresh tokens cascade away with the row, so the session cannot
	// be renewed; the client clears its local session on success.
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
}
