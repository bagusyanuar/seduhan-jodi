package delivery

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
