package auth

import (
	"net/http"
	"time"
)

const (
	// AccessCookieName holds the short-lived JWT access token (path "/").
	AccessCookieName = "tn_access"
	// RefreshCookieName holds the long-lived opaque refresh token. It is scoped
	// to the auth endpoints so it is not transmitted on ordinary API calls.
	RefreshCookieName = "tn_refresh"

	// SessionHintCookieName is a NON-httpOnly boolean flag ("1") telling the SPA
	// that a session probably exists, so it should ask /auth/me who the user is
	// instead of assuming anonymous. It carries no token and no PII.
	//
	// The SPA used to keep this hint in localStorage, which is per-ORIGIN — so
	// with a domain-scoped session cookie (COOKIE_DOMAIN=.nammatn.in) a user who
	// signed in on the apex was authenticated on <seat>.nammatn.in as far as the
	// server was concerned, but the SPA there saw no hint, never called
	// /auth/me, and rendered them logged out. A cookie hint inherits the same
	// Domain as the session itself, so it travels exactly as far.
	SessionHintCookieName = "tn_session"

	// refreshCookiePath limits where the refresh cookie is sent. It must match the
	// router's auth mount point (/api/v1/auth) so the browser includes the cookie
	// on /auth/refresh and /auth/logout but nowhere else.
	refreshCookiePath = "/api/v1/auth"
)

// CookieConfig captures the security attributes applied to auth cookies. They are
// derived from the environment (see config.Config) so production gets Secure
// cookies while local HTTP development still works.
type CookieConfig struct {
	Secure   bool
	SameSite http.SameSite
	Domain   string
}

func (c CookieConfig) write(w http.ResponseWriter, name, value, path string, maxAge int) {
	c.writeWith(w, name, value, path, maxAge, true)
}

func (c CookieConfig) writeWith(w http.ResponseWriter, name, value, path string, maxAge int, httpOnly bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     path,
		Domain:   c.Domain,
		MaxAge:   maxAge,
		HttpOnly: httpOnly,
		Secure:   c.Secure,
		SameSite: c.SameSite,
	})
}

// SetAuthCookies writes the access and refresh tokens as httpOnly cookies, plus
// the readable session hint (see SessionHintCookieName). The hint lives as long
// as the refresh token, so the SPA still attempts a silent refresh after the
// short-lived access cookie has expired.
func SetAuthCookies(w http.ResponseWriter, cfg CookieConfig, access, refresh string, accessTTL, refreshTTL time.Duration) {
	cfg.write(w, AccessCookieName, access, "/", int(accessTTL.Seconds()))
	cfg.write(w, RefreshCookieName, refresh, refreshCookiePath, int(refreshTTL.Seconds()))
	cfg.writeWith(w, SessionHintCookieName, "1", "/", int(refreshTTL.Seconds()), false)
}

// ClearAuthCookies expires the auth cookies and the session hint. The
// path/domain must match those used by SetAuthCookies or the browser will not
// remove them.
func ClearAuthCookies(w http.ResponseWriter, cfg CookieConfig) {
	cfg.write(w, AccessCookieName, "", "/", -1)
	cfg.write(w, RefreshCookieName, "", refreshCookiePath, -1)
	cfg.writeWith(w, SessionHintCookieName, "", "/", -1, false)
}
