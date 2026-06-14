package domains

import (
	"sync"
)

// AuthFixtures — test data for the auth domain.
type AuthFixtures struct {
	Emails    AuthEmailFixtures    `json:"emails"`
	Passwords AuthPasswordFixtures `json:"passwords"`
	Roles     AuthRoleFixtures     `json:"roles"`
	Tokens    AuthTokenFixtures    `json:"tokens"`
	Errors    AuthErrorFixtures    `json:"errors"`
}

// AuthEmailFixtures — test email addresses.
type AuthEmailFixtures struct {
	Single  string `json:"single"`  // Single — email for single-record scenarios.
	Current string `json:"current"` // Current — the user's current email (before update).
	Dup     string `json:"dup"`     // Dup — email already taken by another user.
}

// AuthPasswordFixtures — test passwords.
type AuthPasswordFixtures struct {
	Default string `json:"default"` // Default — default password for creating a user.
	Old     string `json:"old"`     // Old — the user's current password (before change).
	New     string `json:"2-new"`   // New — the new password.
	Correct string `json:"correct"` // Correct — correct password for the bcrypt check.
	Wrong   string `json:"wrong"`   // Wrong — incorrect password.
	Invite  string `json:"invite"`  // Invite — temporary password used on invite.
}

// AuthRoleFixtures — test role codes (nonexistent in the system).
type AuthRoleFixtures struct {
	Ghost string `json:"ghost"` // Ghost — nonexistent role for validation checks.
}

// AuthTokenFixtures — test JWT/refresh tokens.
type AuthTokenFixtures struct {
	Access      string `json:"access"`       // Access — dummy access token.
	RefreshRaw  string `json:"refresh_raw"`  // RefreshRaw — raw refresh token.
	RefreshHash string `json:"refresh_hash"` // RefreshHash — hash of the refresh token.
	NewAccess   string `json:"new_access"`   // NewAccess — refreshed access token.
	ExpiresIn   int    `json:"expires_in"`   // ExpiresIn — token TTL in seconds.
}

// AuthErrorFixtures — test error codes.
type AuthErrorFixtures struct {
	PgUniqueViolationCode string `json:"pg_unique_violation_code"` // PgUniqueViolationCode — PostgreSQL unique constraint violation code.
	Unused                string `json:"unused"`                   // Unused — marker for an error that must not be triggered.
}

var (
	authOnce sync.Once
	authFx   *AuthFixtures
)

// Auth returns the test fixtures for the auth domain.
//
// The values are hardcoded — neutral placeholders for auth-domain unit tests
// that don't require an external fixtures file.
func Auth() *AuthFixtures {
	authOnce.Do(func() {
		authFx = &AuthFixtures{
			Emails: AuthEmailFixtures{
				Single:  "u@example.com",
				Current: "old@example.com",
				Dup:     "dup@example.com",
			},
			Passwords: AuthPasswordFixtures{
				Default: "test-password",
				Old:     "old-password",
				New:     "new-password",
				Correct: "correct-password",
				Wrong:   "wrong-password",
				Invite:  "1234",
			},
			Roles: AuthRoleFixtures{
				Ghost: "ghost",
			},
			Tokens: AuthTokenFixtures{
				Access:      "access",
				RefreshRaw:  "refresh",
				RefreshHash: "hash",
				NewAccess:   "new-access",
				ExpiresIn:   3600,
			},
			Errors: AuthErrorFixtures{
				PgUniqueViolationCode: "23505",
				Unused:                "unused",
			},
		}
	})
	return authFx
}
