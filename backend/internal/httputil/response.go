package httputil

import (
	"encoding/json"
	"net/http"
)

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// ErrorResponse is the JSON shape of every API error: a human-readable message
// plus a stable, machine-readable code that clients branch on (and localize)
// instead of string-matching the message. See the Code* taxonomy below.
type ErrorResponse struct {
	Error string `json:"error"`
	Code  string `json:"code,omitempty"`
}

// Error code taxonomy. These are a contract: never change a value once shipped —
// clients (and future localized messages) branch on them. Add new codes freely.
const (
	CodeValidation           = "validation_error"
	CodeUnauthorized         = "unauthorized"
	CodeInvalidCredentials   = "invalid_credentials"
	CodeForbidden            = "forbidden"
	CodeNotFound             = "not_found"
	CodeEmailTaken           = "email_taken"
	CodeRegistrationDisabled = "registration_disabled"
	CodeOAuthInvalid         = "oauth_invalid"
	CodeAdminAccountOAuth    = "admin_account_oauth"
	CodeVotingDisabled       = "voting_disabled"
	CodeRateLimited          = "rate_limited"
	CodeInternal             = "internal_error"
	CodePetitionClosed       = "petition_closed"
	CodePetitionQuality      = "petition_quality"
	// CodePetitionQuota: the account has started or signed as many petitions
	// as it may for now (429 with Retry-After).
	CodePetitionQuota = "petition_quota"
	// CodeIssueDuplicate: the report repeats another one, named by duplicateOfId.
	CodeIssueDuplicate = "issue_duplicate"
)

// WriteErrorCode writes a JSON error with a machine-readable code. Prefer this
// for anything a client might branch on.
func WriteErrorCode(w http.ResponseWriter, status int, code, message string) {
	WriteJSON(w, status, ErrorResponse{Error: message, Code: code})
}

// WriteError writes a JSON error without a specific code (kept for call sites
// where no client branches on the failure).
func WriteError(w http.ResponseWriter, status int, message string) {
	WriteErrorCode(w, status, "", message)
}
