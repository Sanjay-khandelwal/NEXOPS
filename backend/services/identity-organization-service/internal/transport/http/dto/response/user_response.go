package response

import "time"

type UserResponse struct {
	ID                    string    `json:"id"`
	Email                 string    `json:"email"`
	FullName              string    `json:"full_name"`
	Status                string    `json:"status"`
	EmailVerified         bool      `json:"email_verified"`
	DefaultOrganizationID string    `json:"default_organization_id,omitempty"`
	CreatedAt             time.Time `json:"created_at"`
}
