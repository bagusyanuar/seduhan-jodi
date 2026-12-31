package delivery

import "time"

// LoginRequest is the request body for POST /api/v1/auth/login.
type LoginRequest struct {
	Identifier string `json:"identifier" validate:"required,min=3,max=254"`
	Password   string `json:"password" validate:"required,max=72"`
}

// AccessTokenResponse is the token payload returned by login and refresh endpoints.
type AccessTokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int64  `json:"expires_in"`
}

// CurrentUserResponse represents the authenticated user summary in LoginResultResponse.
type CurrentUserResponse struct {
	ID                 string  `json:"id"`
	Name               string  `json:"name"`
	Username           string  `json:"username"`
	Email              *string `json:"email"`
	MustChangePassword bool    `json:"must_change_password"`
}

// LoginResultResponse is the response data for POST /api/v1/auth/login.
type LoginResultResponse struct {
	AccessTokenResponse
	User CurrentUserResponse `json:"user"`
}

// MeCompanyResponse represents the company summary in MeResponse.
type MeCompanyResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// MeResponse is the response data for GET /api/v1/auth/me.
type MeResponse struct {
	User        CurrentUserResponse `json:"user"`
	Company     MeCompanyResponse   `json:"company"`
	IsOwner     bool                `json:"is_owner"`
	Permissions []string            `json:"permissions"`
}

// ChangePasswordRequest is the request body for PUT /api/v1/auth/password.
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required,min=8,max=72,strongpassword"`
}

// UpdateProfileRequest is the request body for PATCH /api/v1/auth/profile.
type UpdateProfileRequest struct {
	Name string `json:"name" validate:"required,min=1,max=150"`
}

// SessionResponse represents an active web session in GET /api/v1/auth/sessions.
type SessionResponse struct {
	ID         string    `json:"id"`
	UserAgent  *string   `json:"user_agent"`
	IP         *string   `json:"ip"`
	CreatedAt  time.Time `json:"created_at"`
	LastUsedAt time.Time `json:"last_used_at"`
	ExpiresAt  time.Time `json:"expires_at"`
	Current    bool      `json:"current"`
}
