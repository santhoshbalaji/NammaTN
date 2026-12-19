package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound           = errors.New("not found")
	ErrEmailTaken         = errors.New("email already registered")
	ErrInvalidCreds       = errors.New("invalid email or password")
	ErrAdminAccountGoogle = errors.New("this email belongs to an admin account; use the admin login page")
	ErrAdminAccountApple  = errors.New("this email belongs to an admin account; use the admin login page")
)

type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	DisplayName  string    `json:"displayName"`
	AvatarURL    string    `json:"avatarUrl"`
	Roles        []string  `json:"roles"`
	AuthProvider string    `json:"authProvider"`
	CreatedAt    time.Time `json:"createdAt"`

	// Profile / location fields (populated from users table columns).
	Phone                  string `json:"phone"`
	Address                string `json:"address"`
	DistrictID             *int   `json:"districtId"`
	TalukID                *int   `json:"talukId"`
	VillageID              *int   `json:"villageId"`
	AssemblyConstituencyID *int   `json:"assemblyConstituencyId"`
}

// UserProfile extends User with human-readable names for the joined FKs.
type UserProfile struct {
	User
	DistrictName             string `json:"districtName"`
	TalukName                string `json:"talukName"`
	VillageName              string `json:"villageName"`
	AssemblyConstituencyName string `json:"assemblyConstituencyName"`
	ACNumber                 int    `json:"acNumber"`
}

// UpdateProfileRequest carries the mutable fields a user can change.
type UpdateProfileRequest struct {
	Phone                  string `json:"phone"`
	Address                string `json:"address"`
	DistrictID             *int   `json:"districtId"`
	TalukID                *int   `json:"talukId"`
	VillageID              *int   `json:"villageId"`
	AssemblyConstituencyID *int   `json:"assemblyConstituencyId"`
}

type UserStore struct {
	pool *pgxpool.Pool
}

func NewUserStore(pool *pgxpool.Pool) *UserStore {
	return &UserStore{pool: pool}
}

// EnsureSchema brings existing user volumes forward with identity columns that
// db/init only applies to fresh volumes. Idempotent; safe to run on every boot.
func (s *UserStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		ALTER TABLE users ADD COLUMN IF NOT EXISTS apple_id TEXT;
		CREATE UNIQUE INDEX IF NOT EXISTS idx_users_apple_id
		  ON users (apple_id)
		  WHERE apple_id IS NOT NULL;`)
	return err
}

func (s *UserStore) EnsureRoles(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO roles (name) VALUES ('admin'), ('user'), ('official'), ('representative'), ('hospital_manager'), ('crime_insights'), ('finance'), ('health_dept'), ('health_district'), ('police'), ('cm_dashboard'), ('energy')
		ON CONFLICT (name) DO NOTHING`)
	return err
}

func (s *UserStore) CreateUser(ctx context.Context, email, passwordHash, displayName string, roleNames []string) (*User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var userID string
	err = tx.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, display_name)
		VALUES ($1, $2, $3)
		RETURNING id`, email, passwordHash, displayName).Scan(&userID)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate") || strings.Contains(err.Error(), "unique") {
			return nil, ErrEmailTaken
		}
		return nil, err
	}

	for _, role := range roleNames {
		_, err = tx.Exec(ctx, `
			INSERT INTO user_roles (user_id, role_id)
			SELECT $1, id FROM roles WHERE name = $2`, userID, role)
		if err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetByID(ctx, userID)
}

func (s *UserStore) GetByEmail(ctx context.Context, email string) (*User, string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	var u User
	var passwordHashPtr *string
	err := s.pool.QueryRow(ctx, `
		SELECT id, email, display_name, avatar_url, password_hash, created_at
		FROM users WHERE email = $1`, email).Scan(
		&u.ID, &u.Email, &u.DisplayName, &u.AvatarURL, &passwordHashPtr, &u.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, "", ErrNotFound
		}
		return nil, "", err
	}
	roles, err := s.rolesForUser(ctx, u.ID)
	if err != nil {
		return nil, "", err
	}
	u.Roles = roles
	hash := ""
	if passwordHashPtr != nil {
		hash = *passwordHashPtr
	}
	return &u, hash, nil
}

func (s *UserStore) GetByID(ctx context.Context, id string) (*User, error) {
	var u User
	err := s.pool.QueryRow(ctx, `
		SELECT id, email, display_name, avatar_url, auth_provider, created_at,
		       COALESCE(phone,''), COALESCE(address,''),
		       district_id, taluk_id, village_id, assembly_constituency_id
		FROM users WHERE id = $1`, id).Scan(
		&u.ID, &u.Email, &u.DisplayName, &u.AvatarURL, &u.AuthProvider, &u.CreatedAt,
		&u.Phone, &u.Address,
		&u.DistrictID, &u.TalukID, &u.VillageID, &u.AssemblyConstituencyID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	roles, err := s.rolesForUser(ctx, u.ID)
	if err != nil {
		return nil, err
	}
	u.Roles = roles
	return &u, nil
}

// GetProfile returns the user with joined human-readable jurisdiction names.
func (s *UserStore) GetProfile(ctx context.Context, id string) (*UserProfile, error) {
	var p UserProfile
	err := s.pool.QueryRow(ctx, `
		SELECT u.id, u.email, u.display_name, u.avatar_url, u.auth_provider, u.created_at,
		       COALESCE(u.phone,''), COALESCE(u.address,''),
		       u.district_id, u.taluk_id, u.village_id, u.assembly_constituency_id,
		       COALESCE(d.name,''), COALESCE(t.name,''), COALESCE(v.name,''),
		       COALESCE(ac.name,''), COALESCE(ac.ac_number,0)
		FROM users u
		LEFT JOIN districts               d  ON d.id  = u.district_id
		LEFT JOIN taluks                  t  ON t.id  = u.taluk_id
		LEFT JOIN villages                v  ON v.id  = u.village_id
		LEFT JOIN assembly_constituencies ac ON ac.id = u.assembly_constituency_id
		WHERE u.id = $1`, id).Scan(
		&p.ID, &p.Email, &p.DisplayName, &p.AvatarURL, &p.AuthProvider, &p.CreatedAt,
		&p.Phone, &p.Address,
		&p.DistrictID, &p.TalukID, &p.VillageID, &p.AssemblyConstituencyID,
		&p.DistrictName, &p.TalukName, &p.VillageName,
		&p.AssemblyConstituencyName, &p.ACNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	roles, err := s.rolesForUser(ctx, p.ID)
	if err != nil {
		return nil, err
	}
	p.Roles = roles
	return &p, nil
}

// UpdateProfile saves the mutable profile fields for a user.
func (s *UserStore) UpdateProfile(ctx context.Context, userID string, req UpdateProfileRequest) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE users SET
			phone                   = NULLIF($2, ''),
			address                 = NULLIF($3, ''),
			district_id             = $4,
			taluk_id                = $5,
			village_id              = $6,
			assembly_constituency_id = $7,
			updated_at              = now()
		WHERE id = $1`,
		userID,
		req.Phone, req.Address,
		req.DistrictID, req.TalukID, req.VillageID, req.AssemblyConstituencyID)
	return err
}

// AdminSetDisplayName renames a user. Admin-only maintenance — distinct from
// UpdateProfile (which a user runs on their own account and never touches the
// display name). ErrNotFound if the id doesn't exist.
func (s *UserStore) AdminSetDisplayName(ctx context.Context, userID, displayName string) error {
	tag, err := s.pool.Exec(ctx, `
		UPDATE users SET display_name = $2, updated_at = now() WHERE id = $1`,
		userID, displayName)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// SetPassword replaces a user's password hash (admin password reset). The caller
// hashes the new password first. ErrNotFound if the id doesn't exist. Also clears
// any outstanding refresh tokens so the old credential can't be silently reused.
func (s *UserStore) SetPassword(ctx context.Context, userID, passwordHash string) error {
	tag, err := s.pool.Exec(ctx, `
		UPDATE users SET password_hash = $2, updated_at = now() WHERE id = $1`,
		userID, passwordHash)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	_ = s.RevokeAllRefreshTokens(ctx, userID)
	return nil
}

func (s *UserStore) ListUsers(ctx context.Context) ([]User, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, email, display_name, avatar_url, auth_provider, created_at FROM users ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Email, &u.DisplayName, &u.AvatarURL, &u.AuthProvider, &u.CreatedAt); err != nil {
			return nil, err
		}
		u.Roles, err = s.rolesForUser(ctx, u.ID)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func (s *UserStore) rolesForUser(ctx context.Context, userID string) ([]string, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT r.name FROM roles r
		JOIN user_roles ur ON ur.role_id = r.id
		WHERE ur.user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var roles []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		roles = append(roles, name)
	}
	return roles, rows.Err()
}

// GrantAdminRole adds the 'admin' role to a user. Idempotent — safe to call
// even if the user already holds the role.
func (s *UserStore) GrantAdminRole(ctx context.Context, userID string) error {
	var exists bool
	if err := s.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)`, userID).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return ErrNotFound
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO user_roles (user_id, role_id)
		SELECT $1, id FROM roles WHERE name = 'admin'
		ON CONFLICT DO NOTHING`, userID)
	return err
}

// RevokeAdminRole removes the 'admin' role from a user.
// Returns ErrNotFound if the user does not hold the admin role.
func (s *UserStore) RevokeAdminRole(ctx context.Context, userID string) error {
	tag, err := s.pool.Exec(ctx, `
		DELETE FROM user_roles
		WHERE user_id = $1
		  AND role_id = (SELECT id FROM roles WHERE name = 'admin')`, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// GrantRole adds an arbitrary named role (e.g. 'crime_insights') to a user.
// Returns ErrNotFound if the user does not exist; a no-op if already granted.
// The caller is responsible for restricting which role names are assignable.
func (s *UserStore) GrantRole(ctx context.Context, userID, role string) error {
	var exists bool
	if err := s.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)`, userID).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return ErrNotFound
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO user_roles (user_id, role_id)
		SELECT $1, id FROM roles WHERE name = $2
		ON CONFLICT DO NOTHING`, userID, role)
	return err
}

// RevokeRole removes a named role from a user.
// Returns ErrNotFound if the user did not hold the role.
func (s *UserStore) RevokeRole(ctx context.Context, userID, role string) error {
	tag, err := s.pool.Exec(ctx, `
		DELETE FROM user_roles
		WHERE user_id = $1
		  AND role_id = (SELECT id FROM roles WHERE name = $2)`, userID, role)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteUser erases a user (DPDP right-to-erasure). FKs SET NULL the user's
// authored issues' reporter_user_id, preserving the public civic record while
// detaching the account; we additionally scrub the denormalized reporter_name
// (the only PII not covered by an FK) so nothing personally identifying remains.
// Votes, notifications, devices and refresh tokens cascade away.
func (s *UserStore) DeleteUser(ctx context.Context, userID string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	// Anonymize authored reports before the FK nulls the link.
	if _, err := tx.Exec(ctx,
		`UPDATE issues SET reporter_name = '' WHERE reporter_user_id = $1`, userID); err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `DELETE FROM users WHERE id = $1`, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return tx.Commit(ctx)
}

func (s *UserStore) EmailExists(ctx context.Context, email string) (bool, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	var exists bool
	err := s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`, email).Scan(&exists)
	return exists, err
}

func (s *UserStore) CreateRefreshToken(ctx context.Context, userID string, ttl time.Duration) (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token := hex.EncodeToString(raw)
	hash := hashToken(token)
	expiresAt := time.Now().Add(ttl)
	_, err := s.pool.Exec(ctx, `
		INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)`, userID, hash, expiresAt)
	if err != nil {
		return "", err
	}
	return token, nil
}

func (s *UserStore) ValidateRefreshToken(ctx context.Context, token string) (string, error) {
	hash := hashToken(token)
	var userID string
	err := s.pool.QueryRow(ctx, `
		SELECT user_id FROM refresh_tokens
		WHERE token_hash = $1 AND expires_at > now()`, hash).Scan(&userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrInvalidCreds
		}
		return "", err
	}
	return userID, nil
}

func (s *UserStore) RevokeRefreshToken(ctx context.Context, token string) error {
	hash := hashToken(token)
	_, err := s.pool.Exec(ctx, `DELETE FROM refresh_tokens WHERE token_hash = $1`, hash)
	return err
}

func (s *UserStore) RevokeAllRefreshTokens(ctx context.Context, userID string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM refresh_tokens WHERE user_id = $1`, userID)
	return err
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// SeedAdmin creates the configured bootstrap administrator only when its email
// does not already exist. An existing account owns its password in the database:
// password changes made through the admin UI must survive server restarts and
// deployments instead of being overwritten by ADMIN_PASSWORD.
func (s *UserStore) SeedAdmin(ctx context.Context, email, passwordHash, displayName string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	exists, err := s.EmailExists(ctx, email)
	if err != nil {
		return err
	}
	if !exists {
		_, err = s.CreateUser(ctx, email, passwordHash, displayName, []string{"admin", "user"})
		return err
	}
	return nil
}

// UpsertGoogleUser finds an existing user by Google ID or email, or creates a
// new one. On each call the display name and avatar are refreshed. Returns
// ErrAdminAccountGoogle if the email belongs to a local-only admin account.
func (s *UserStore) UpsertGoogleUser(ctx context.Context, googleID, email, displayName, avatarURL string) (*User, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var userID string

	// 1. Find by Google ID (returning user).
	err = tx.QueryRow(ctx, `SELECT id FROM users WHERE google_id = $1`, googleID).Scan(&userID)
	if err == nil {
		// Refresh display name and avatar on every login.
		_, err = tx.Exec(ctx, `
			UPDATE users SET display_name = $1, avatar_url = $2, updated_at = now()
			WHERE id = $3`, displayName, avatarURL, userID)
		if err != nil {
			return nil, err
		}
	} else if errors.Is(err, pgx.ErrNoRows) {
		// 2. Find by email (e.g. pre-seeded admin or first Google login on this email).
		var authProvider string
		err2 := tx.QueryRow(ctx, `SELECT id, auth_provider FROM users WHERE email = $1`, email).Scan(&userID, &authProvider)
		if err2 == nil {
			// Block Google sign-in for local admin accounts.
			if authProvider == "local" {
				return nil, ErrAdminAccountGoogle
			}
			// Existing Google user missing google_id (shouldn't happen, but repair it).
			_, err = tx.Exec(ctx, `
				UPDATE users SET google_id = $1, display_name = $2, avatar_url = $3, updated_at = now()
				WHERE id = $4`, googleID, displayName, avatarURL, userID)
			if err != nil {
				return nil, err
			}
		} else if errors.Is(err2, pgx.ErrNoRows) {
			// 3. New user — create with Google auth.
			if dn := strings.TrimSpace(displayName); dn == "" {
				displayName = strings.Split(email, "@")[0]
			}
			err = tx.QueryRow(ctx, `
				INSERT INTO users (email, password_hash, display_name, google_id, auth_provider, avatar_url)
				VALUES ($1, NULL, $2, $3, 'google', $4)
				RETURNING id`, email, displayName, googleID, avatarURL).Scan(&userID)
			if err != nil {
				if strings.Contains(err.Error(), "duplicate") || strings.Contains(err.Error(), "unique") {
					return nil, ErrEmailTaken
				}
				return nil, err
			}
			_, err = tx.Exec(ctx, `
				INSERT INTO user_roles (user_id, role_id)
				SELECT $1, id FROM roles WHERE name = 'user'`, userID)
			if err != nil {
				return nil, err
			}
		} else {
			return nil, err2
		}
	} else {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetByID(ctx, userID)
}

// SeedHomeConstituency sets a user's home assembly constituency (and derives their
// district from it) ONLY when they don't already have one. Used to adopt the seat a
// user signed in from on a constituency portal, without ever overwriting a choice
// they've already made. acID is the assembly_constituencies row id.
func (s *UserStore) SeedHomeConstituency(ctx context.Context, userID string, acID int) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE users
		SET assembly_constituency_id = $2,
		    district_id = COALESCE(district_id, (SELECT district_id FROM assembly_constituencies WHERE id = $2)),
		    updated_at = now()
		WHERE id = $1 AND assembly_constituency_id IS NULL`, userID, acID)
	return err
}

// UpsertAppleUser finds an existing user by Apple ID ("sub") or email, or creates
// a new one. Unlike Google, Apple only returns the display name on the *first*
// authorization and the email may be a private relay (or absent on repeat logins),
// so we key on appleID and only refresh the name when a non-empty one is provided.
// Returns ErrAdminAccountApple if the email belongs to a local-only admin account.
func (s *UserStore) UpsertAppleUser(ctx context.Context, appleID, email, displayName string) (*User, error) {
	appleID = strings.TrimSpace(appleID)
	email = strings.ToLower(strings.TrimSpace(email))
	displayName = strings.TrimSpace(displayName)

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var userID string

	// 1. Find by Apple ID (returning user).
	err = tx.QueryRow(ctx, `SELECT id FROM users WHERE apple_id = $1`, appleID).Scan(&userID)
	if err == nil {
		// Refresh the display name only when Apple gave us one (first auth only).
		if displayName != "" {
			if _, err = tx.Exec(ctx, `
				UPDATE users SET display_name = $1, updated_at = now()
				WHERE id = $2`, displayName, userID); err != nil {
				return nil, err
			}
		}
	} else if errors.Is(err, pgx.ErrNoRows) {
		// 2. Find by email (e.g. an existing Google user, or first Apple login on a
		// known email). Skip when Apple hid the email (relay/absent).
		if email != "" {
			var authProvider string
			err2 := tx.QueryRow(ctx, `SELECT id, auth_provider FROM users WHERE email = $1`, email).Scan(&userID, &authProvider)
			if err2 == nil {
				// Block Apple sign-in for local admin accounts.
				if authProvider == "local" {
					return nil, ErrAdminAccountApple
				}
				// Link Apple to the existing account.
				if _, err = tx.Exec(ctx, `
					UPDATE users SET apple_id = $1, updated_at = now()
					WHERE id = $2`, appleID, userID); err != nil {
					return nil, err
				}
			} else if errors.Is(err2, pgx.ErrNoRows) {
				userID = ""
			} else {
				return nil, err2
			}
		}

		// 3. New user — create with Apple auth. The handler guarantees a non-empty
		// email (the identity token always carries one — real or a private relay).
		if userID == "" {
			dn := displayName
			if dn == "" {
				dn = strings.Split(email, "@")[0]
			}
			err = tx.QueryRow(ctx, `
				INSERT INTO users (email, password_hash, display_name, apple_id, auth_provider)
				VALUES ($1, NULL, $2, $3, 'apple')
				RETURNING id`, email, dn, appleID).Scan(&userID)
			if err != nil {
				if strings.Contains(err.Error(), "duplicate") || strings.Contains(err.Error(), "unique") {
					return nil, ErrEmailTaken
				}
				return nil, err
			}
			if _, err = tx.Exec(ctx, `
				INSERT INTO user_roles (user_id, role_id)
				SELECT $1, id FROM roles WHERE name = 'user'`, userID); err != nil {
				return nil, err
			}
		}
	} else {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetByID(ctx, userID)
}

func ValidatePassword(password string) error {
	if len(password) < 8 {
		return fmt.Errorf("password must be at least 8 characters")
	}
	return nil
}
