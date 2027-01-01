package delivery

import "time"

// LoginAttemptResponse is the response item for GET /api/v1/login-attempts.
type LoginAttemptResponse struct {
	ID            string           `json:"id"`
	Identifier    string           `json:"identifier"`
	User          *UserRefResponse `json:"user,omitempty"`
	Succeeded     bool             `json:"succeeded"`
	FailureReason *string          `json:"failure_reason"`
	IP            *string          `json:"ip"`
	UserAgent     *string          `json:"user_agent"`
	CreatedAt     time.Time        `json:"created_at"`
}
