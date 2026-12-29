// Package enums holds the API's enumerations.
package enums

import "net/http"

// Message is every message the API can send, in one place.
//
// Controllers, services and error types refer to a constant; nobody writes a message
// literal at the call site, so wording stays consistent, reviewable and translatable.
type Message string

const (
	// Authentication
	Registered      Message = "Registration successful."
	LoggedIn        Message = "Login successful."
	TokenRefreshed  Message = "Token refreshed successfully."
	LoggedOut       Message = "Logged out successfully."
	PasswordChanged Message = "Password changed successfully. Please log in again."
	ProfileFetched  Message = "Profile retrieved successfully."

	// Users
	UsersFetched      Message = "Users retrieved successfully."
	UserFetched       Message = "User retrieved successfully."
	UserCreated       Message = "User created successfully."
	UserUpdated       Message = "User updated successfully."
	UserRolesAssigned Message = "Roles assigned to the user successfully."
	UserDeleted       Message = "User deleted successfully."

	// Roles
	RolesFetched            Message = "Roles retrieved successfully."
	RoleFetched             Message = "Role retrieved successfully."
	RoleCreated             Message = "Role created successfully."
	RoleUpdated             Message = "Role updated successfully."
	RolePermissionsAssigned Message = "Permissions assigned to the role successfully."
	RoleDeleted             Message = "Role deleted successfully."

	// Permissions
	PermissionsFetched Message = "Permissions retrieved successfully."
	PermissionFetched  Message = "Permission retrieved successfully."
	PermissionCreated  Message = "Permission created successfully."
	PermissionUpdated  Message = "Permission updated successfully."
	PermissionDeleted  Message = "Permission deleted successfully."

	// Business-rule failures
	InvalidCredentials  Message = "Invalid email or password."
	InvalidRefreshToken Message = "The refresh token is invalid, expired or has been revoked."
	AccountDisabled     Message = "This account has been disabled or locked. Please contact an administrator."
	CannotDeleteSelf    Message = "You cannot delete your own account."
	CannotDisableSelf   Message = "You cannot disable or lock your own account."
	ProtectedResource   Message = "Built-in roles and permissions cannot be renamed or deleted."
	MissingDefaultRole  Message = "The default role is missing. Run the RBAC seeder."

	// Generic failures (also the fallback for errors raised by the framework itself)
	ValidationFailed Message = "The given data was invalid."
	BadRequest       Message = "The request could not be processed."
	Unauthenticated  Message = "Authentication is required to access this resource."
	Forbidden        Message = "You do not have permission to perform this action."
	NotFound         Message = "The requested resource was not found."
	MethodNotAllowed Message = "This method is not allowed for the requested resource."
	TooManyRequests  Message = "Too many requests. Please slow down."
	ServerError      Message = "An unexpected error occurred. Please try again later."
)

// String returns the message text.
func (m Message) String() string { return string(m) }

// ForStatus is the generic message for an HTTP status raised by the framework itself
// (route misses, model-binding 404s, policy denials, throttling, panics...).
func ForStatus(status int) Message {
	switch status {
	case http.StatusBadRequest:
		return BadRequest
	case http.StatusUnauthorized:
		return Unauthenticated
	case http.StatusForbidden:
		return Forbidden
	case http.StatusNotFound:
		return NotFound
	case http.StatusMethodNotAllowed:
		return MethodNotAllowed
	case http.StatusUnprocessableEntity:
		return ValidationFailed
	case http.StatusTooManyRequests:
		return TooManyRequests
	default:
		return ServerError
	}
}
