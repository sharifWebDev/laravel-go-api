package repositories

import (
	"context"
	"time"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/models"
)

// accessRelations eager-loads a user's roles and each role's permissions.
const accessRelations = "roles.permissions"

type UserRepository struct{}

func NewUserRepository() *UserRepository { return &UserRepository{} }

// Paginate returns one page of users with their roles and permissions loaded.
func (UserRepository) Paginate(ctx context.Context, page pagination.Page) (*pagination.Paginator[models.User], error) {
	return model.Query[models.User]().
		With(accessRelations).
		OrderBy("created_at").
		OrderBy("id").
		Paginate(ctx, page)
}

// FindWithAccess returns the user with roles and permissions loaded; a missing user is a 404.
func (UserRepository) FindWithAccess(ctx context.Context, id uuid.UUID) (models.User, error) {
	return model.Query[models.User]().With(accessRelations).WhereEq("id", id).First(ctx)
}

// Find returns nil when there is no such user.
func (UserRepository) Find(ctx context.Context, id uuid.UUID) (*models.User, error) {
	return orNil(model.Find[models.User](ctx, id))
}

// FindByEmail returns nil when there is no such user. Emails are stored lower-cased.
func (UserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	return orNil(model.Query[models.User]().WhereEq("email", email).First(ctx))
}

// Create inserts a user; passwordHash must already be hashed.
func (UserRepository) Create(ctx context.Context, fullName, email, passwordHash string) (models.User, error) {
	user := models.User{FullName: fullName, Email: email, Password: passwordHash, IsActive: true}
	err := model.Create(ctx, &user)

	return user, err
}

func (UserRepository) UpdateProfile(ctx context.Context, id uuid.UUID, fullName, email string, isActive, isLocked bool) error {
	_, err := model.Query[models.User]().WhereEq("id", id).Update(ctx, db.Values{
		"full_name":  fullName,
		"email":      email,
		"is_active":  isActive,
		"is_locked":  isLocked,
		"updated_at": time.Now(),
	})

	return err
}

func (UserRepository) SetPassword(ctx context.Context, id uuid.UUID, passwordHash string) error {
	_, err := model.Query[models.User]().WhereEq("id", id).Update(ctx, db.Values{
		"password":   passwordHash,
		"updated_at": time.Now(),
	})

	return err
}

func (UserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := model.Query[models.User]().WhereEq("id", id).Delete(ctx)

	return err
}

// EmailTaken reports whether another user (not `except`) already uses the email.
func (UserRepository) EmailTaken(ctx context.Context, email string, except uuid.UUID) (bool, error) {
	query := model.Query[models.User]().WhereEq("email", email)
	if except != (uuid.UUID{}) {
		query = query.Where("id", "!=", except)
	}

	return query.Exists(ctx)
}

// --- Brute-force bookkeeping -------------------------------------------------------------

// IncrementFailedLogins is one atomic UPDATE ... SET n = n + 1, so concurrent guesses can't
// race past the limit.
func (UserRepository) IncrementFailedLogins(ctx context.Context, id uuid.UUID) error {
	_, err := model.Query[models.User]().WhereEq("id", id).Increment(ctx, "failed_login_attempts", 1)

	return err
}

func (UserRepository) FailedLoginAttempts(ctx context.Context, id uuid.UUID) (int, error) {
	user, err := model.Find[models.User](ctx, id)

	return user.FailedLoginAttempts, err
}

func (UserRepository) LockUntil(ctx context.Context, id uuid.UUID, until time.Time) error {
	_, err := model.Query[models.User]().WhereEq("id", id).Update(ctx, db.Values{"locked_until": until})

	return err
}

func (UserRepository) ResetFailedLogins(ctx context.Context, id uuid.UUID) error {
	_, err := model.Query[models.User]().WhereEq("id", id).Update(ctx, db.Values{
		"failed_login_attempts": 0,
		"locked_until":          nil,
	})

	return err
}

// --- Role assignment ---------------------------------------------------------------------

func (UserRepository) AttachRoles(ctx context.Context, user *models.User, roleIDs []uuid.UUID) error {
	return model.AttachTo(ctx, user, "roles", roleIDs...)
}

// SyncRoles replaces the user's roles with exactly roleIDs.
func (UserRepository) SyncRoles(ctx context.Context, user *models.User, roleIDs []uuid.UUID) error {
	_, err := model.Sync(ctx, user, "roles", roleIDs)

	return err
}
