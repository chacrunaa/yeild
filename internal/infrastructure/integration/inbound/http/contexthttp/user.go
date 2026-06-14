package contexthttp

import (
	"context"
	"net/http"

	"github.com/google/uuid"
)

// RoleType is the user role. In the template-skeleton auth was removed; the type
// is kept as a domain-neutral string alias for signature compatibility.
type RoleType string

type userKeyType struct{}

var userKey = userKeyType{}

// UserContext holds the request user's data.
type UserContext struct {
	userID   uuid.UUID
	role     RoleType
	email    *string
	isActive bool
	claims   map[string]any
}

// NewUserContext creates a UserContext.
func NewUserContext(
	userID uuid.UUID,
	role RoleType,
	email *string,
	claims map[string]any,
) *UserContext {
	return &UserContext{
		userID: userID,
		role:   role,
		email:  email,
		claims: claims,
	}
}

// SetUserContext stores the UserContext in the context.
func SetUserContext(ctx context.Context, user *UserContext) context.Context {
	return context.WithValue(ctx, userKey, user)
}

// GetUserContext extracts the UserContext from the context.
func GetUserContext(ctx context.Context) (*UserContext, bool) {
	u, ok := ctx.Value(userKey).(*UserContext)
	return u, ok
}

// GetUserID extracts the user_id from the context.
func GetUserID(ctx context.Context) (uuid.UUID, bool) {
	if u, ok := GetUserContext(ctx); ok {
		return u.userID, u.userID != uuid.Nil
	}
	return uuid.Nil, false
}

func (c *UserContext) GetUserID() uuid.UUID {
	return c.userID
}

func (c *UserContext) GetRole() RoleType {
	return c.role
}

func (c *UserContext) GetEmail() *string {
	return c.email
}

func (c *UserContext) IsActive() bool {
	return c.isActive
}

func (c *UserContext) GetClaims() map[string]any {
	return c.claims
}

// RequireUserContext returns the UserContext from the request context. Since auth
// was removed, an empty UserContext is returned when none is present so that
// surviving handlers keep working without authentication.
func RequireUserContext(_ http.ResponseWriter, r *http.Request) (*UserContext, bool) {
	if userCtx, ok := GetUserContext(r.Context()); ok {
		return userCtx, true
	}
	return &UserContext{}, true
}
