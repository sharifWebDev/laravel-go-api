// Package services is the business-logic layer. Services enforce the rules (lockout, token
// rotation, protected built-in roles, "you can't delete yourself"), manage transactions and call
// repositories for storage. They know nothing about HTTP.
//
// This package is also the framework's dependency container: Laravel calls New once at boot
// and handlers fetch the result with From(r).
package services

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/repositories"
)

// Security holds the authentication hardening settings, all overridable from the environment.
type Security struct {
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	// MaxFailedLogins is how many failed logins lock the account out.
	MaxFailedLogins int
	LockoutDuration time.Duration
	// DocsEnabled serves Swagger UI. Off by default: enable it in development only.
	DocsEnabled bool
	// SeedAdminEmail and SeedAdminPassword are used only by the RBAC seeder.
	SeedAdminEmail    string
	SeedAdminPassword string
}

type Services struct {
	Security    Security
	Auth        *AuthService
	Users       *UserService
	Roles       *RoleService
	Permissions *PermissionService
	Tokens      *TokenService
	Access      *AccessService
}

// New wires repositories into services. It is the composition root: the only place that
// knows which concrete types are used.
func New(env *config.Env, app *laravel.App) Services {
	security := Security{
		AccessTokenTTL:    time.Duration(env.Int("ACCESS_TOKEN_TTL_MINUTES", 15)) * time.Minute,
		RefreshTokenTTL:   time.Duration(env.Int("REFRESH_TOKEN_TTL_DAYS", 7)) * 24 * time.Hour,
		MaxFailedLogins:   env.Int("MAX_FAILED_LOGINS", 5),
		LockoutDuration:   time.Duration(env.Int("LOCKOUT_MINUTES", 15)) * time.Minute,
		DocsEnabled:       env.Bool("DOCS_ENABLED", false),
		SeedAdminEmail:    env.String("SEED_ADMIN_EMAIL", "admin@example.com"),
		SeedAdminPassword: env.String("SEED_ADMIN_PASSWORD", "Admin@12345"),
	}

	users := repositories.NewUserRepository()
	roles := repositories.NewRoleRepository()
	permissions := repositories.NewPermissionRepository()
	accessTokens := repositories.NewAccessTokenRepository()
	refreshTokens := repositories.NewRefreshTokenRepository()

	tokens := NewTokenService(security, users, accessTokens, refreshTokens)

	return Services{
		Security:    security,
		Tokens:      tokens,
		Access:      NewAccessService(users),
		Auth:        NewAuthService(security, users, roles, tokens),
		Users:       NewUserService(users, tokens),
		Roles:       NewRoleService(roles),
		Permissions: NewPermissionService(permissions),
	}
}

// From returns the application's services from a request or any context Laravel hands you.
func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
