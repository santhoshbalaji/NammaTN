package config

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Addr                  string
	Environment           string
	DatabaseURL           string
	JWTSecret             string
	AccessTokenTTL        time.Duration
	RefreshTokenTTL       time.Duration
	CORSOrigins           []string
	AdminEmail            string
	AdminPassword         string
	AllowRegistration     bool
	CookieSecure          bool
	CookieSameSite        http.SameSite
	CookieDomain          string
	GoogleClientID        string
	GoogleIOSClientID     string
	GoogleAndroidClientID string
	// AppleClientID is the audience for "Sign in with Apple" identity tokens from
	// the native iOS app — the app's bundle identifier.
	AppleClientID string
	// AppleWebClientID is the audience for Apple tokens minted on the web, i.e. the
	// Apple "Services ID". Empty until the web sign-in (item #1b) ships; the verifier
	// accepts whichever of these audiences is configured.
	AppleWebClientID string
	// RateLimitBackend selects the rate-limit store: "memory" (default, per
	// process) or "postgres" (shared across replicas — correct when scaling out).
	// BudgetWatchEnabled turns on the scheduled poll of the official budget
	// listings (internal/budgetwatch).
	BudgetWatchEnabled bool
	RateLimitBackend   string
	// DataEncryptionKey, when set, enables AES-256-GCM field encryption at rest for
	// the most sensitive free-text (bribe payment method). Empty = pass-through.
	DataEncryptionKey string
	WithheldPhoneKey  string
	Storage           StorageConfig
	Push              PushConfig
	App               AppConfig
	Petition          PetitionConfig
}

// PetitionConfig holds the Makkal Arangam signature milestones (a nil ladder
// means the built-in default) and the review gate's new-account window.
type PetitionConfig struct {
	MilestonesDistrict  []int
	MilestonesStatewide []int
	// NewAccountHours: a first post from an account younger than this is held
	// for review. 0 turns the rule off. PETITION_NEW_ACCOUNT_HOURS, default 24.
	NewAccountHours int
	// Per-account quotas (0 turns a rule off): petitions started per 24 hours
	// (PETITION_CREATE_PER_DAY, 2) and per 7 days (PETITION_CREATE_PER_WEEK,
	// 5); signatures added per 10 minutes (PETITION_SIGN_PER_10_MIN, 30) and
	// per 24 hours (PETITION_SIGN_PER_DAY, 60), or per 24 hours for an account
	// younger than NewAccountHours (PETITION_SIGN_PER_DAY_NEW_ACCOUNT, 25);
	// signatures withdrawn per minute (PETITION_WITHDRAW_PER_MINUTE, 30).
	CreatePerDay, CreatePerWeek                    int
	SignPer10Min, SignPerDay, SignPerDayNewAccount int
	WithdrawPerMinute                              int
}

// getEnvHours reads a whole number of hours from 0 to 720 (30 days). Anything
// else is logged and the fallback is used.
func getEnvHours(key string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 || n > 720 {
		log.Printf("%s must be a whole number of hours from 0 to 720; using %d", key, fallback)
		return fallback
	}
	return n
}

// getEnvCount reads a whole number from 0 to 100000. Anything else is logged
// and the fallback is used.
func getEnvCount(key string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 || n > 100000 {
		log.Printf("%s must be a whole number from 0 to 100000; using %d", key, fallback)
		return fallback
	}
	return n
}

// getEnvHTTPSURL reads an absolute https:// URL. Anything else is logged and
// ignored, so a typo never becomes a link.
func getEnvHTTPSURL(key string) string {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil {
		log.Printf("%s must be an https:// URL; ignoring it", key)
		return ""
	}
	return u.String()
}

// getEnvMilestones reads a comma-separated ladder of 1–5 strictly increasing
// positive integers. Anything else is logged and ignored.
func getEnvMilestones(key string) []int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]int, 0, len(parts))
	for _, part := range parts {
		n, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil || n <= 0 || len(out) == 5 || (len(out) > 0 && n <= out[len(out)-1]) {
			log.Printf("%s must be 1-5 strictly increasing positive integers; using the defaults", key)
			return nil
		}
		out = append(out, n)
	}
	return out
}

// PushConfig holds the credentials for background push. Everything is empty by
// default, so push is completely inert until APNs and/or FCM are configured.
// The APNs flow is token-based (.p8 key);
// the FCM flow is the HTTP v1 API authenticated with a service account.
type PushConfig struct {
	APNsKeyP8         string // contents of AuthKey_XXXX.p8 (literal "\n" allowed)
	APNsKeyID         string
	APNsTeamID        string
	APNsTopic         string // app bundle id; defaults to in.nammatn.ios
	APNsProduction    bool   // true → production APNs host, false → sandbox
	FCMServiceAccount string // service-account JSON (or via FCM_SERVICE_ACCOUNT_FILE)
	FCMProjectID      string
}

// AppConfig drives GET /app-config: the per-platform minimum-supported and
// latest app versions for the forced-upgrade gate, plus remote feature flags.
type AppConfig struct {
	MinVersionIOS        string
	MinVersionAndroid    string
	LatestVersionIOS     string
	LatestVersionAndroid string
	// FeatureFlags is a remote-config map clients gate features on. Defaults are
	// set in Load and merged with the APP_FEATURE_FLAGS JSON override.
	FeatureFlags map[string]bool
	// OfficialMakkalArangamURL is the Government's own Makkal Arangam portal
	// (G.O.(Ms) No.31, 24.11.2026), linked from NammaTN Makkal Arangam once it
	// exists. Empty (the default) until it is launched; only an https:// URL is
	// accepted.
	OfficialMakkalArangamURL string
}

// StorageConfig holds settings for the S3-compatible media storage backend.
// When Endpoint is empty the upload feature is disabled; the legacy external
// photoUrl flow continues to work for existing issues.
type StorageConfig struct {
	// Endpoint is the MinIO S3 API URL the Go backend dials.
	// Local dev: http://minio:9000  Production: http://minio:9000 (internal Docker network)
	Endpoint string
	// ExternalEndpoint, when set, rewrites the host of presigned PUT URLs so
	// the browser can reach them. Needed in Docker Compose where the backend
	// reaches MinIO at http://minio:9000 but the browser uses http://localhost:9000.
	ExternalEndpoint string
	Bucket           string
	Region           string
	AccessKey        string
	SecretKey        string
	// PublicBase is the public URL prefix for serving uploaded objects, e.g.
	// http://localhost:9000/nammatn-uploads or https://media.nammatn.org
	PublicBase string
	// ProvisionBuckets creates the media buckets and manages the upload bucket policy.
	ProvisionBuckets bool
	// ProvisionReplacePolicy allows provisioning to replace a different upload bucket policy.
	ProvisionReplacePolicy bool
}

// Enabled reports whether all required storage fields are set.
func (s StorageConfig) Enabled() bool {
	return s.Endpoint != "" && s.Bucket != "" && s.AccessKey != "" && s.SecretKey != ""
}

// Known insecure placeholder values. In production the server refuses to start
// while any of these (or too-short values) are in use; see Validate.
const (
	defaultJWTSecret     = "dev-only-change-me-in-production"
	defaultAdminPassword = "admin123"
)

var insecureJWTSecrets = map[string]bool{
	defaultJWTSecret:                    true,
	"change-me-to-a-long-random-string": true,
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	return v == "1" || strings.EqualFold(v, "true") || strings.EqualFold(v, "yes")
}

func parseDuration(key string, fallback time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return fallback
	}
	return d
}

func parseSameSite(v string) http.SameSite {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "strict":
		return http.SameSiteStrictMode
	case "none":
		return http.SameSiteNoneMode
	default:
		return http.SameSiteLaxMode
	}
}

func Load() Config {
	cors := getEnv("CORS_ORIGINS", "http://localhost:4200")
	var origins []string
	for _, o := range strings.Split(cors, ",") {
		if trimmed := strings.TrimSpace(o); trimmed != "" {
			origins = append(origins, trimmed)
		}
	}

	env := normalizeEnvironment(getEnv("APP_ENV", "development"))
	sameSite := parseSameSite(getEnv("COOKIE_SAMESITE", "lax"))
	cookieSecure := getEnvBool("COOKIE_SECURE", env == "production")
	if sameSite == http.SameSiteNoneMode {
		// Browsers reject SameSite=None cookies that are not also Secure.
		cookieSecure = true
	}

	return Config{
		Addr:              getEnv("ADDR", ":8080"),
		Environment:       env,
		DatabaseURL:       os.Getenv("DATABASE_URL"),
		JWTSecret:         getEnv("JWT_SECRET", defaultJWTSecret),
		AccessTokenTTL:    parseDuration("JWT_ACCESS_TTL", time.Hour),
		RefreshTokenTTL:   parseDuration("JWT_REFRESH_TTL", 7*24*time.Hour),
		CORSOrigins:       origins,
		AdminEmail:        getEnv("ADMIN_EMAIL", "admin@example.com"),
		AdminPassword:     getEnv("ADMIN_PASSWORD", defaultAdminPassword),
		AllowRegistration: getEnvBool("ALLOW_REGISTRATION", true),
		CookieSecure:      cookieSecure,
		CookieSameSite:    sameSite,
		CookieDomain:      getEnv("COOKIE_DOMAIN", ""),
		GoogleClientID:    os.Getenv("GOOGLE_CLIENT_ID"),
		// The iOS OAuth client ID is a public identifier (not a secret — it ships
		// inside the iOS app binary), so it defaults to the known NammaTN iOS
		// client and works without any VPS env change. Override via env if rotated.
		GoogleIOSClientID: getEnv("GOOGLE_IOS_CLIENT_ID", "875300393873-lmpglccpl03gv6ahn4d5csk6uuvb998n.apps.googleusercontent.com"),
		// The Android app uses Credential Manager with the *web* client ID as its
		// server-client-id, so Android ID tokens carry the web client's audience and
		// are already accepted via GOOGLE_CLIENT_ID. This separate var is for the case
		// where a dedicated Android OAuth client ID is used as the token audience.
		GoogleAndroidClientID: getEnv("GOOGLE_ANDROID_CLIENT_ID", ""),
		// The Apple client ID is a public identifier (the app's bundle ID), so it
		// defaults to the NammaTN bundle and needs no VPS env change for native iOS.
		AppleClientID:    getEnv("APPLE_CLIENT_ID", "in.nammatn.ios"),
		AppleWebClientID: getEnv("APPLE_WEB_CLIENT_ID", ""),
		// Off by default: polling official sites is opted into per host.
		BudgetWatchEnabled: getEnvBool("BUDGET_WATCH_ENABLED", false),
		RateLimitBackend:   getEnv("RATE_LIMIT_BACKEND", "memory"),
		DataEncryptionKey:  getEnv("DATA_ENCRYPTION_KEY", ""),
		WithheldPhoneKey:   os.Getenv("WITHHELD_PHONE_KEY"),
		Storage: StorageConfig{
			Endpoint:               getEnv("STORAGE_ENDPOINT", ""),
			ExternalEndpoint:       getEnv("STORAGE_EXTERNAL_ENDPOINT", ""),
			Bucket:                 getEnv("STORAGE_BUCKET", ""),
			Region:                 getEnv("STORAGE_REGION", "auto"),
			AccessKey:              getEnv("STORAGE_ACCESS_KEY", ""),
			SecretKey:              getEnv("STORAGE_SECRET_KEY", ""),
			PublicBase:             getEnv("STORAGE_PUBLIC_BASE", ""),
			ProvisionBuckets:       getEnvBool("STORAGE_PROVISION_BUCKETS", false),
			ProvisionReplacePolicy: getEnvBool("STORAGE_PROVISION_REPLACE_POLICY", false),
		},
		Petition: PetitionConfig{
			MilestonesDistrict:   getEnvMilestones("PETITION_MILESTONES_DISTRICT"),
			MilestonesStatewide:  getEnvMilestones("PETITION_MILESTONES_STATEWIDE"),
			NewAccountHours:      getEnvHours("PETITION_NEW_ACCOUNT_HOURS", 24),
			CreatePerDay:         getEnvCount("PETITION_CREATE_PER_DAY", 2),
			CreatePerWeek:        getEnvCount("PETITION_CREATE_PER_WEEK", 5),
			SignPer10Min:         getEnvCount("PETITION_SIGN_PER_10_MIN", 30),
			SignPerDay:           getEnvCount("PETITION_SIGN_PER_DAY", 60),
			SignPerDayNewAccount: getEnvCount("PETITION_SIGN_PER_DAY_NEW_ACCOUNT", 25),
			WithdrawPerMinute:    getEnvCount("PETITION_WITHDRAW_PER_MINUTE", 30),
		},
		Push: PushConfig{
			APNsKeyP8:         getEnvOrFile("APNS_KEY_P8", "APNS_KEY_P8_FILE"),
			APNsKeyID:         getEnv("APNS_KEY_ID", ""),
			APNsTeamID:        getEnv("APNS_TEAM_ID", ""),
			APNsTopic:         getEnv("APNS_TOPIC", "in.nammatn.ios"),
			APNsProduction:    getEnvBool("APNS_PRODUCTION", false),
			FCMServiceAccount: getEnvOrFile("FCM_SERVICE_ACCOUNT", "FCM_SERVICE_ACCOUNT_FILE"),
			FCMProjectID:      getEnv("FCM_PROJECT_ID", ""),
		},
		App: AppConfig{
			MinVersionIOS:        getEnv("APP_MIN_VERSION_IOS", "1.0.0"),
			MinVersionAndroid:    getEnv("APP_MIN_VERSION_ANDROID", "1.0.0"),
			LatestVersionIOS:     getEnv("APP_LATEST_VERSION_IOS", "1.0.0"),
			LatestVersionAndroid: getEnv("APP_LATEST_VERSION_ANDROID", "1.0.0"),
			FeatureFlags:         loadFeatureFlags(),

			OfficialMakkalArangamURL: getEnvHTTPSURL("OFFICIAL_MAKKAL_ARANGAM_URL"),
		},
	}
}

// getEnvOrFile returns the value of keyEnv, or — when that is empty — the
// contents of the file named by fileEnv. Lets secrets (push keys, service
// accounts) be supplied inline or as a mounted file.
func getEnvOrFile(keyEnv, fileEnv string) string {
	if v := os.Getenv(keyEnv); v != "" {
		return v
	}
	if path := os.Getenv(fileEnv); path != "" {
		if b, err := os.ReadFile(path); err == nil {
			return string(b)
		}
	}
	return ""
}

// defaultFeatureFlags is the built-in remote-config baseline. APP_FEATURE_FLAGS
// (a JSON object) overrides individual entries at boot.
func defaultFeatureFlags() map[string]bool {
	return map[string]bool{
		"pushNotifications":     true,
		"openData":              true,
		"industriesObservatory": true,
		"offlineOutbox":         true,
		// Launch only after the public/admin feedback flow has completed QA.
		"productFeedback": false,
	}
}

func loadFeatureFlags() map[string]bool {
	flags := defaultFeatureFlags()
	if raw := os.Getenv("APP_FEATURE_FLAGS"); raw != "" {
		var override map[string]bool
		if err := json.Unmarshal([]byte(raw), &override); err == nil {
			for k, v := range override {
				flags[k] = v
			}
		}
	}
	return flags
}

func normalizeEnvironment(env string) string {
	env = strings.ToLower(strings.TrimSpace(env))
	if env == "prod" {
		return "production"
	}
	return env
}

// IsProduction reports whether the configured environment is production.
func (c Config) IsProduction() bool {
	return normalizeEnvironment(c.Environment) == "production"
}

// UsesInsecureDefaults reports whether the JWT secret or admin password is a
// well-known placeholder — used to warn loudly in development.
func (c Config) UsesInsecureDefaults() bool {
	return insecureJWTSecrets[c.JWTSecret] || c.AdminPassword == defaultAdminPassword
}

// Validate enforces security invariants that must hold in production. It is a
// no-op outside production so local development keeps the friction-free defaults.
func (c Config) Validate() error {
	if !c.IsProduction() {
		return nil
	}
	var problems []string
	if insecureJWTSecrets[c.JWTSecret] || len(c.JWTSecret) < 32 {
		problems = append(problems, "JWT_SECRET must be a random value of at least 32 characters (not a placeholder)")
	}
	if c.AdminPassword == defaultAdminPassword || len(c.AdminPassword) < 12 {
		problems = append(problems, "ADMIN_PASSWORD must be at least 12 characters (not the default)")
	}
	for _, o := range c.CORSOrigins {
		if o == "*" {
			problems = append(problems, `CORS_ORIGINS must not contain "*"`)
		}
	}
	if c.GoogleClientID == "" {
		problems = append(problems, "GOOGLE_CLIENT_ID is required (needed for citizen sign-in)")
	}
	if len(problems) > 0 {
		return fmt.Errorf("insecure production configuration:\n  - %s", strings.Join(problems, "\n  - "))
	}
	return nil
}
