package delivery

import "time"

// RoleRefResponse represents a minimal role reference embedded in user responses.
type RoleRefResponse struct {
	ID   string  `json:"id"`
	Name string  `json:"name"`
	Code *string `json:"code"`
}

// UserListItemResponse is the response item for GET /api/v1/users.
type UserListItemResponse struct {
	ID                 string            `json:"id"`
	Name               string            `json:"name"`
	Username           string            `json:"username"`
	Email              *string           `json:"email"`
	Status             string            `json:"status"`
	MustChangePassword bool              `json:"must_change_password"`
	LastLoginAt        *time.Time        `json:"last_login_at"`
	Roles              []RoleRefResponse `json:"roles"`
}

// UserDetailResponse is the response data for GET/PUT/activate/deactivate user endpoints.
type UserDetailResponse struct {
	UserListItemResponse
	Version            int       `json:"version"`
	ActiveSessionCount int       `json:"active_session_count"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// CreateUserRequest is the request body for POST /api/v1/users.
type CreateUserRequest struct {
	Name     string   `json:"name" validate:"required,min=1,max=150"`
	Username string   `json:"username" validate:"required,min=3,max=50"`
	Email    *string  `json:"email" validate:"omitempty,email,max=254"`
	RoleIDs  []string `json:"role_ids" validate:"required,min=1,dive,uuid"`
}

// UpdateUserRequest is the request body for PUT /api/v1/users/{id}.
type UpdateUserRequest struct {
	Name     string   `json:"name" validate:"required,min=1,max=150"`
	Username string   `json:"username" validate:"required,min=3,max=50"`
	Email    *string  `json:"email" validate:"omitempty,email,max=254"`
	RoleIDs  []string `json:"role_ids" validate:"required,min=1,dive,uuid"`
	Version  int      `json:"version" validate:"required,gte=1"`
}

// TemporaryPasswordResponse is the response data for POST /api/v1/users/{id}/reset-password.
type TemporaryPasswordResponse struct {
	TemporaryPassword string `json:"temporary_password"`
}

// UserWithTemporaryPasswordResponse is the response data for POST /api/v1/users.
type UserWithTemporaryPasswordResponse struct {
	User              UserDetailResponse `json:"user"`
	TemporaryPassword string             `json:"temporary_password"`
}

// LookupItemResponse is the minimal picker item returned by lookup endpoints.
type LookupItemResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
