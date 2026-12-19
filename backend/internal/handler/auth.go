package handler

import (
	"context"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/config"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

type AuthHandler struct {
	cfg    config.Config
	users  *store.UserStore
	tokens *auth.TokenService
}

func NewAuthHandler(cfg config.Config, users *store.UserStore, tokens *auth.TokenService) *AuthHandler {
	return &AuthHandler{cfg: cfg, users: users, tokens: tokens}
}

type registerRequest struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	DisplayName string `json:"displayName"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type refreshRequest struct {
	RefreshToken string `json:"refreshToken"`
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	if !h.cfg.AllowRegistration {
		httputil.WriteErrorCode(w, http.StatusForbidden, httputil.CodeRegistrationDisabled, "registration is disabled")
		return
	}
	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "invalid request body")
		return
	}
	req.Email = strings.TrimSpace(req.Email)
	req.DisplayName = strings.TrimSpace(req.DisplayName)
	if req.Email == "" || req.Password == "" {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "email and password are required")
		return
	}
	if err := store.ValidatePassword(req.Password); err != nil {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, err.Error())
		return
	}
	if req.DisplayName == "" {
		req.DisplayName = strings.Split(req.Email, "@")[0]
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		httputil.WriteErrorCode(w, http.StatusInternalServerError, httputil.CodeInternal, "could not process password")
		return
	}

	user, err := h.users.CreateUser(r.Context(), req.Email, hash, req.DisplayName, []string{"user"})
	if err != nil {
		if errors.Is(err, store.ErrEmailTaken) {
			httputil.WriteErrorCode(w, http.StatusConflict, httputil.CodeEmailTaken, "email already registered")
			return
		}
		httputil.WriteErrorCode(w, http.StatusInternalServerError, httputil.CodeInternal, "could not create user")
		return
	}

	h.respondWithTokens(w, r, user, true)
}

// staffLoginRoles are admin-provisioned roles whose accounts carry a local
// password and may sign in with email/password on the web (citizens use Google).
var staffLoginRoles = map[string]bool{
	"admin": true, "official": true, "representative": true,
	"hospital_manager": true, "health_dept": true, "health_district": true,
	"crime_insights": true, "finance": true, "police": true,
}

func hasStaffLoginRole(roles []string) bool {
	for _, r := range roles {
		if staffLoginRoles[r] {
			return true
		}
	}
	return false
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "invalid request body")
		return
	}
	req.Email = strings.TrimSpace(req.Email)
	if req.Email == "" || req.Password == "" {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "email and password are required")
		return
	}

	user, hash, err := h.users.GetByEmail(r.Context(), req.Email)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			httputil.WriteErrorCode(w, http.StatusUnauthorized, httputil.CodeInvalidCredentials, "invalid email or password")
			return
		}
		httputil.WriteErrorCode(w, http.StatusInternalServerError, httputil.CodeInternal, "login failed")
		return
	}
	if hash == "" {
		// Google-only user has no local password.
		httputil.WriteErrorCode(w, http.StatusUnauthorized, httputil.CodeInvalidCredentials, "invalid email or password")
		return
	}
	if !auth.CheckPassword(hash, req.Password) {
		httputil.WriteErrorCode(w, http.StatusUnauthorized, httputil.CodeInvalidCredentials, "invalid email or password")
		return
	}

	// Mobile clients (no cookie jar) may use local email/password. On the web,
	// ordinary citizens must go through Google (no stored passwords), but
	// admin-provisioned STAFF accounts (officials, reps, finance/hospital/health
	// portal users) are issued passwords and log in with them — so allow any
	// staff role.
	isMobile := isMobileClient(r)
	if !isMobile && !hasStaffLoginRole(user.Roles) {
		httputil.WriteErrorCode(w, http.StatusForbidden, httputil.CodeForbidden, "please use Google to sign in")
		return
	}

	h.respondWithTokens(w, r, user, isMobile)
}

func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	// Browsers present the refresh token via the httpOnly cookie; native mobile
	// clients (no cookie jar) send it in the request body instead.
	refreshToken := ""
	if r.Body != nil {
		var req refreshRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err == nil {
			refreshToken = strings.TrimSpace(req.RefreshToken)
		}
	}
	tokenFromBody := refreshToken != ""
	if refreshToken == "" {
		if cookie, err := r.Cookie(auth.RefreshCookieName); err == nil {
			refreshToken = cookie.Value
		}
	}
	if refreshToken == "" {
		httputil.WriteErrorCode(w, http.StatusUnauthorized, httputil.CodeUnauthorized, "missing refresh token")
		return
	}

	userID, err := h.users.ValidateRefreshToken(r.Context(), refreshToken)
	if err != nil {
		httputil.WriteErrorCode(w, http.StatusUnauthorized, httputil.CodeUnauthorized, "invalid or expired refresh token")
		return
	}

	// Rotate: the presented refresh token is single-use.
	_ = h.users.RevokeRefreshToken(r.Context(), refreshToken)

	user, err := h.users.GetByID(r.Context(), userID)
	if err != nil {
		httputil.WriteErrorCode(w, http.StatusUnauthorized, httputil.CodeUnauthorized, "user not found")
		return
	}

	h.respondWithTokens(w, r, user, tokenFromBody)
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(auth.RefreshCookieName); err == nil && cookie.Value != "" {
		_ = h.users.RevokeRefreshToken(r.Context(), cookie.Value)
	}
	if userID, ok := auth.UserIDFromContext(r.Context()); ok {
		_ = h.users.RevokeAllRefreshTokens(r.Context(), userID)
	}
	auth.ClearAuthCookies(w, h.cookieConfig())
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteErrorCode(w, http.StatusUnauthorized, httputil.CodeUnauthorized, "unauthorized")
		return
	}
	user, err := h.users.GetByID(r.Context(), claims.UserID)
	if err != nil {
		httputil.WriteErrorCode(w, http.StatusNotFound, httputil.CodeNotFound, "user not found")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, user)
}

func (h *AuthHandler) cookieConfig() auth.CookieConfig {
	return auth.CookieConfig{
		Secure:   h.cfg.CookieSecure,
		SameSite: h.cfg.CookieSameSite,
		Domain:   h.cfg.CookieDomain,
	}
}

// isMobileClient reports whether the request comes from a native app. Native
// clients send X-Client-Type as their platform ("ios" / "android"); the legacy
// value "mobile" is still accepted. Such clients have no cookie jar, so they
// receive the bearer tokens in the response body. (The GET /app-config gate
// reads the same header to pick the per-platform minimum-supported version.)
func isMobileClient(r *http.Request) bool {
	switch clientType(r) {
	case "mobile", "ios", "android":
		return true
	default:
		return false
	}
}

func (h *AuthHandler) respondWithTokens(w http.ResponseWriter, r *http.Request, user *store.User, allowBodyTokens bool) {
	access, _, err := h.tokens.CreateAccessToken(user.ID, user.Email, user.Roles)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not create access token")
		return
	}
	refresh, err := h.users.CreateRefreshToken(r.Context(), user.ID, h.cfg.RefreshTokenTTL)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not create refresh token")
		return
	}
	// Cookies are still set so the browser SPA is unaffected. Native clients
	// additionally get the tokens in the body to store in the device keystore —
	// but only when this request proved itself outside the cookie jar
	// (credentials or a body refresh token): a cookie-sourced refresh must never
	// echo the httpOnly tokens into a readable body, or any XSS could exfiltrate
	// them by spoofing the X-Client-Type header.
	auth.SetAuthCookies(w, h.cookieConfig(), access, refresh, h.cfg.AccessTokenTTL, h.cfg.RefreshTokenTTL)
	if allowBodyTokens && isMobileClient(r) {
		httputil.WriteJSON(w, http.StatusOK, map[string]any{
			"accessToken":  access,
			"refreshToken": refresh,
			"user":         user,
		})
		return
	}
	httputil.WriteJSON(w, http.StatusOK, user)
}

type googleSignInRequest struct {
	IDToken string `json:"idToken"`
	// AcID is the constituency (assembly_constituencies row id) the user signed in
	// from on a portal subdomain — adopted as their home seat if they have none.
	AcID *int `json:"acId,omitempty"`
}

type googleTokenInfo struct {
	Sub           string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified string `json:"email_verified"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
	Aud           string `json:"aud"`
}

// GoogleSignIn verifies a Google ID token issued by the frontend GSI library,
// then finds or creates the corresponding user and issues our session cookies.
func (h *AuthHandler) GoogleSignIn(w http.ResponseWriter, r *http.Request) {
	var req googleSignInRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.IDToken == "" {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "idToken is required")
		return
	}

	info, err := verifyGoogleIDToken(r.Context(), req.IDToken, h.cfg.GoogleClientID, h.cfg.GoogleIOSClientID, h.cfg.GoogleAndroidClientID)
	if err != nil {
		httputil.WriteErrorCode(w, http.StatusUnauthorized, httputil.CodeOAuthInvalid, "invalid Google token")
		return
	}

	user, err := h.users.UpsertGoogleUser(r.Context(), info.Sub, info.Email, info.Name, info.Picture)
	if err != nil {
		if errors.Is(err, store.ErrAdminAccountGoogle) {
			httputil.WriteErrorCode(w, http.StatusForbidden, httputil.CodeAdminAccountOAuth, "this email is registered as an admin account; use the admin login page")
			return
		}
		httputil.WriteErrorCode(w, http.StatusInternalServerError, httputil.CodeInternal, "sign-in failed")
		return
	}
	user = h.seedPortalConstituency(r, user, req.AcID)

	h.respondWithTokens(w, r, user, true)
}

// seedPortalConstituency adopts the constituency a user signed in from (a portal
// subdomain) as their home seat — only when they have none yet — and returns the
// refreshed user so the session reflects it immediately. No-op when acID is nil
// (apex sign-in) or the seed didn't apply.
func (h *AuthHandler) seedPortalConstituency(r *http.Request, user *store.User, acID *int) *store.User {
	if acID == nil || *acID <= 0 {
		return user
	}
	if err := h.users.SeedHomeConstituency(r.Context(), user.ID, *acID); err != nil {
		return user
	}
	if refreshed, err := h.users.GetByID(r.Context(), user.ID); err == nil {
		return refreshed
	}
	return user
}

// verifyGoogleIDToken calls Google's tokeninfo endpoint to validate the token
// and returns the verified claims. The audience must match webClientID, iosClientID
// or androidClientID (any may be empty to skip that check).
func verifyGoogleIDToken(ctx context.Context, idToken, webClientID, iosClientID, androidClientID string) (*googleTokenInfo, error) {
	endpoint := "https://oauth2.googleapis.com/tokeninfo?id_token=" + url.QueryEscape(idToken)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("google tokeninfo: status %d", resp.StatusCode)
	}
	var info googleTokenInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, err
	}
	// Accept tokens from the web client (GSI on web), the iOS native client, or
	// the Android native client.
	audienceOK := (webClientID != "" && info.Aud == webClientID) ||
		(iosClientID != "" && info.Aud == iosClientID) ||
		(androidClientID != "" && info.Aud == androidClientID)
	if webClientID != "" && !audienceOK {
		return nil, fmt.Errorf("google tokeninfo: audience mismatch")
	}
	if info.EmailVerified != "true" {
		return nil, fmt.Errorf("google tokeninfo: email not verified")
	}
	if info.Sub == "" || info.Email == "" {
		return nil, fmt.Errorf("google tokeninfo: missing sub or email")
	}
	return &info, nil
}

type appleSignInRequest struct {
	IdentityToken string `json:"identityToken"`
	// RawNonce is the unhashed nonce the client generated; Apple echoes its SHA-256
	// in the token's "nonce" claim, which we re-derive and compare (replay guard).
	RawNonce string `json:"rawNonce"`
	// FullName is sent by the client only on the *first* authorization (Apple omits
	// it from the identity token and from later sign-ins).
	FullName string `json:"fullName"`
	// AcID is the constituency the user signed in from on a portal subdomain —
	// adopted as their home seat if they have none.
	AcID *int `json:"acId,omitempty"`
}

// appleClaims are the subset of Apple identity-token claims we consume. Email and
// nonce sit alongside the standard registered claims (iss/aud/sub/exp).
type appleClaims struct {
	jwt.RegisteredClaims
	Email string `json:"email"`
	Nonce string `json:"nonce"`
}

// AppleSignIn verifies a "Sign in with Apple" identity token, then finds or creates
// the corresponding user and issues our session tokens. Mirrors GoogleSignIn.
func (h *AuthHandler) AppleSignIn(w http.ResponseWriter, r *http.Request) {
	var req appleSignInRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.IdentityToken == "" {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "identityToken is required")
		return
	}

	claims, err := verifyAppleIDToken(r.Context(), req.IdentityToken, req.RawNonce, []string{h.cfg.AppleClientID, h.cfg.AppleWebClientID})
	if err != nil {
		httputil.WriteErrorCode(w, http.StatusUnauthorized, httputil.CodeOAuthInvalid, "invalid Apple token")
		return
	}

	email := strings.ToLower(strings.TrimSpace(claims.Email))
	if email == "" {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "Apple did not share an email address")
		return
	}

	user, err := h.users.UpsertAppleUser(r.Context(), claims.Subject, email, strings.TrimSpace(req.FullName))
	if err != nil {
		if errors.Is(err, store.ErrAdminAccountApple) {
			httputil.WriteErrorCode(w, http.StatusForbidden, httputil.CodeAdminAccountOAuth, "this email is registered as an admin account; use the admin login page")
			return
		}
		httputil.WriteErrorCode(w, http.StatusInternalServerError, httputil.CodeInternal, "sign-in failed")
		return
	}
	user = h.seedPortalConstituency(r, user, req.AcID)

	h.respondWithTokens(w, r, user, true)
}

// verifyAppleIDToken validates an Apple identity token's RS256 signature against
// Apple's published JWKS and checks the issuer, audience, expiry and nonce. The
// audience must match one of allowedAuds (the native bundle id and/or the web
// Services ID); empty entries are ignored.
func verifyAppleIDToken(ctx context.Context, idToken, rawNonce string, allowedAuds []string) (*appleClaims, error) {
	keyFunc := func(t *jwt.Token) (any, error) {
		kid, _ := t.Header["kid"].(string)
		if kid == "" {
			return nil, fmt.Errorf("apple token: missing kid")
		}
		return applePublicKey(ctx, kid)
	}

	var claims appleClaims
	if _, err := jwt.ParseWithClaims(idToken, &claims, keyFunc,
		jwt.WithValidMethods([]string{"RS256"}),
		jwt.WithIssuer("https://appleid.apple.com"),
		jwt.WithExpirationRequired(),
	); err != nil {
		return nil, err
	}

	audOK := false
	for _, want := range allowedAuds {
		if want == "" {
			continue
		}
		for _, got := range claims.Audience {
			if got == want {
				audOK = true
				break
			}
		}
	}
	if !audOK {
		return nil, fmt.Errorf("apple token: audience mismatch")
	}

	// Replay guard: the token's nonce claim must equal SHA-256(rawNonce), hex-encoded
	// (the encoding the client uses when it sets request.nonce).
	if rawNonce != "" || claims.Nonce != "" {
		sum := sha256.Sum256([]byte(rawNonce))
		if claims.Nonce != hex.EncodeToString(sum[:]) {
			return nil, fmt.Errorf("apple token: nonce mismatch")
		}
	}

	if claims.Subject == "" {
		return nil, fmt.Errorf("apple token: missing sub")
	}
	return &claims, nil
}

const appleKeysURL = "https://appleid.apple.com/auth/keys"

var (
	appleKeysMu      sync.RWMutex
	appleKeysCache   map[string]*rsa.PublicKey
	appleKeysFetched time.Time
	appleKeysTTL     = time.Hour
)

// applePublicKey returns Apple's RSA public key for the given key id, fetching and
// caching the JWKS. On a refresh failure it falls back to any cached key.
func applePublicKey(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	appleKeysMu.RLock()
	key, ok := appleKeysCache[kid]
	fresh := time.Since(appleKeysFetched) < appleKeysTTL
	appleKeysMu.RUnlock()
	if ok && fresh {
		return key, nil
	}

	if err := refreshAppleKeys(ctx); err != nil {
		appleKeysMu.RLock()
		key, ok = appleKeysCache[kid]
		appleKeysMu.RUnlock()
		if ok {
			return key, nil
		}
		return nil, err
	}

	appleKeysMu.RLock()
	key, ok = appleKeysCache[kid]
	appleKeysMu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("apple token: unknown key id %q", kid)
	}
	return key, nil
}

func refreshAppleKeys(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, appleKeysURL, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("apple jwks: status %d", resp.StatusCode)
	}
	var doc struct {
		Keys []struct {
			Kid string `json:"kid"`
			Kty string `json:"kty"`
			N   string `json:"n"`
			E   string `json:"e"`
		} `json:"keys"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
		return err
	}
	keys := make(map[string]*rsa.PublicKey, len(doc.Keys))
	for _, k := range doc.Keys {
		if k.Kty != "RSA" || k.Kid == "" {
			continue
		}
		pub, err := rsaPublicKeyFromJWK(k.N, k.E)
		if err != nil {
			continue
		}
		keys[k.Kid] = pub
	}
	if len(keys) == 0 {
		return fmt.Errorf("apple jwks: no usable keys")
	}
	appleKeysMu.Lock()
	appleKeysCache = keys
	appleKeysFetched = time.Now()
	appleKeysMu.Unlock()
	return nil
}

// rsaPublicKeyFromJWK builds an RSA public key from the base64url modulus and
// exponent of a JWK.
func rsaPublicKeyFromJWK(nStr, eStr string) (*rsa.PublicKey, error) {
	nBytes, err := base64.RawURLEncoding.DecodeString(nStr)
	if err != nil {
		return nil, err
	}
	eBytes, err := base64.RawURLEncoding.DecodeString(eStr)
	if err != nil {
		return nil, err
	}
	e := new(big.Int).SetBytes(eBytes)
	if !e.IsInt64() || e.Int64() <= 0 {
		return nil, fmt.Errorf("apple jwks: bad exponent")
	}
	return &rsa.PublicKey{N: new(big.Int).SetBytes(nBytes), E: int(e.Int64())}, nil
}

type UsersHandler struct {
	users *store.UserStore
}

func NewUsersHandler(users *store.UserStore) *UsersHandler {
	return &UsersHandler{users: users}
}

func (h *UsersHandler) List(w http.ResponseWriter, r *http.Request) {
	users, err := h.users.ListUsers(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not list users")
		return
	}
	if users == nil {
		users = []store.User{}
	}
	httputil.WriteJSON(w, http.StatusOK, users)
}

type adminCreateUserRequest struct {
	Email       string `json:"email"`
	DisplayName string `json:"displayName"`
	Password    string `json:"password"`
}

// AdminCreate provisions a new account with an admin-supplied password. The
// user is created with only the base 'user' role; specialised roles
// (official/representative/admin) and their scoped assignments are layered on
// by the caller via the existing promote / representative-assign / grant-admin
// endpoints. Unlike self-service Register, this does NOT sign the new user in —
// it must never disturb the admin's own session. (POST /admin/users)
func (h *UsersHandler) AdminCreate(w http.ResponseWriter, r *http.Request) {
	var req adminCreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "invalid request body")
		return
	}
	req.Email = strings.TrimSpace(req.Email)
	req.DisplayName = strings.TrimSpace(req.DisplayName)
	if req.Email == "" {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "email is required")
		return
	}
	if err := store.ValidatePassword(req.Password); err != nil {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, err.Error())
		return
	}
	if req.DisplayName == "" {
		req.DisplayName = strings.Split(req.Email, "@")[0]
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		httputil.WriteErrorCode(w, http.StatusInternalServerError, httputil.CodeInternal, "could not process password")
		return
	}

	user, err := h.users.CreateUser(r.Context(), req.Email, hash, req.DisplayName, []string{"user"})
	if err != nil {
		if errors.Is(err, store.ErrEmailTaken) {
			httputil.WriteErrorCode(w, http.StatusConflict, httputil.CodeEmailTaken, "email already registered")
			return
		}
		httputil.WriteErrorCode(w, http.StatusInternalServerError, httputil.CodeInternal, "could not create user")
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, user)
}

type adminUpdateUserRequest struct {
	DisplayName string `json:"displayName"`
}

// AdminUpdate edits an existing user's display name. (PATCH /users/{id})
func (h *UsersHandler) AdminUpdate(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "id")
	var req adminUpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "invalid request body")
		return
	}
	req.DisplayName = strings.TrimSpace(req.DisplayName)
	if req.DisplayName == "" {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "display name is required")
		return
	}
	if err := h.users.AdminSetDisplayName(r.Context(), userID, req.DisplayName); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			httputil.WriteErrorCode(w, http.StatusNotFound, httputil.CodeNotFound, "user not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not update user")
		return
	}
	user, err := h.users.GetByID(r.Context(), userID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load updated user")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, user)
}

type adminResetPasswordRequest struct {
	Password string `json:"password"`
}

// ResetPassword sets an admin-supplied password for a user. Existing refresh
// tokens are revoked by the store so the old credential can't be silently
// reused. (POST /users/{id}/reset-password)
func (h *UsersHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "id")
	var req adminResetPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "invalid request body")
		return
	}
	if err := store.ValidatePassword(req.Password); err != nil {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, err.Error())
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		httputil.WriteErrorCode(w, http.StatusInternalServerError, httputil.CodeInternal, "could not process password")
		return
	}
	if err := h.users.SetPassword(r.Context(), userID, hash); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			httputil.WriteErrorCode(w, http.StatusNotFound, httputil.CodeNotFound, "user not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not reset password")
		return
	}
	user, err := h.users.GetByID(r.Context(), userID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load updated user")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, user)
}

func (h *UsersHandler) GrantAdmin(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "id")
	if err := h.users.GrantAdminRole(r.Context(), userID); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			httputil.WriteErrorCode(w, http.StatusNotFound, httputil.CodeNotFound, "user not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not grant admin role")
		return
	}
	user, err := h.users.GetByID(r.Context(), userID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load updated user")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, user)
}

func (h *UsersHandler) RevokeAdmin(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "id")
	if claims, ok := auth.ClaimsFromContext(r.Context()); ok && claims.UserID == userID {
		httputil.WriteError(w, http.StatusBadRequest, "cannot revoke your own admin role")
		return
	}
	if err := h.users.RevokeAdminRole(r.Context(), userID); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			httputil.WriteErrorCode(w, http.StatusNotFound, httputil.CodeNotFound, "user does not have admin role")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not revoke admin role")
		return
	}
	user, err := h.users.GetByID(r.Context(), userID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load updated user")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, user)
}

// grantableRoles is the allowlist of roles an admin may assign through the
// generic role endpoints below. 'admin' keeps its own dedicated endpoints
// (with self-revoke protection) and is intentionally excluded here.
var grantableRoles = map[string]bool{
	"crime_insights": true,
	// Health Department staff — access to the Health Portal (ministry-level
	// scope); district and hospital scopes are provisioned via delegated
	// endpoints instead (see health-portal People tab).
	"health_dept": true,
	// Chief Minister / ministers — deeper governance insights (budget variance,
	// SLA laggards, fiscal ratios) that are not surfaced to the public.
	"cm_dashboard": true,
	// Finance Department staff — access to the Finance Portal for editing
	// state budget data (consolidated figures, allocations, actuals).
	"finance": true,
}

// GrantRole assigns an allowlisted role (e.g. 'crime_insights') to a user.
func (h *UsersHandler) GrantRole(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "id")
	role := chi.URLParam(r, "role")
	if !grantableRoles[role] {
		httputil.WriteError(w, http.StatusBadRequest, "role is not assignable")
		return
	}
	if err := h.users.GrantRole(r.Context(), userID, role); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			httputil.WriteErrorCode(w, http.StatusNotFound, httputil.CodeNotFound, "user not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not grant role")
		return
	}
	user, err := h.users.GetByID(r.Context(), userID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load updated user")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, user)
}

// RevokeRole removes an allowlisted role from a user.
func (h *UsersHandler) RevokeRole(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "id")
	role := chi.URLParam(r, "role")
	if !grantableRoles[role] {
		httputil.WriteError(w, http.StatusBadRequest, "role is not assignable")
		return
	}
	if err := h.users.RevokeRole(r.Context(), userID, role); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			httputil.WriteErrorCode(w, http.StatusNotFound, httputil.CodeNotFound, "user does not have that role")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not revoke role")
		return
	}
	user, err := h.users.GetByID(r.Context(), userID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load updated user")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, user)
}

func (h *UsersHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "id")

	// Prevent deleting the currently-authenticated admin.
	if claims, ok := auth.ClaimsFromContext(r.Context()); ok && claims.UserID == userID {
		httputil.WriteError(w, http.StatusBadRequest, "cannot delete your own account")
		return
	}

	if err := h.users.DeleteUser(r.Context(), userID); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			httputil.WriteErrorCode(w, http.StatusNotFound, httputil.CodeNotFound, "user not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not delete user")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
