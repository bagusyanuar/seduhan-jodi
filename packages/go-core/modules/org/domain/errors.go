package domain

import "errors"

var (
	ErrInvalidCredentials    = errors.New("org: invalid credentials")
	ErrAccountLocked         = errors.New("org: account locked")
	ErrSessionInvalid        = errors.New("org: session invalid")
	ErrRefreshSuperseded     = errors.New("org: refresh token superseded")
	ErrCurrentPasswordWrong  = errors.New("org: current password is wrong")
	ErrNotFound              = errors.New("org: resource not found")
	ErrConflictStale         = errors.New("org: stale version conflict")
	ErrUsernameTaken         = errors.New("org: username already taken")
	ErrEmailTaken            = errors.New("org: email already taken")
	ErrRoleNameTaken         = errors.New("org: role name already taken")
	ErrLocationCodeTaken     = errors.New("org: location code already taken")
	ErrCannotDeactivateSelf  = errors.New("org: cannot deactivate self")
	ErrLastOwner             = errors.New("org: cannot remove or deactivate last owner")
	ErrOwnerOnly             = errors.New("org: owner role required")
	ErrBuiltinRoleProtected  = errors.New("org: built-in role is protected")
	ErrRoleInUse             = errors.New("org: role is in use by active users")
	ErrTaxNotConfigured      = errors.New("org: tax feature not configured")
	ErrUserNotFound          = errors.New("org: user not found")
	ErrRoleNotFound          = errors.New("org: role not found")
	ErrSessionNotFound       = errors.New("org: session not found")
	ErrIdentityNotFound      = errors.New("org: user identity not found")
)
