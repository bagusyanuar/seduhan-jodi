package domain

import "time"

// EventUserDeactivated is published when a user is deactivated in org.
const EventUserDeactivated = "org.user_deactivated"

// UserDeactivatedPayload is the outbox payload for EventUserDeactivated (version 1).
type UserDeactivatedPayload struct {
	UserID        string    `json:"user_id"`
	DeactivatedBy string    `json:"deactivated_by"`
	DeactivatedAt time.Time `json:"deactivated_at"`
}
