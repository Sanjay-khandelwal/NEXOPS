package user

import "time"

type User struct {
	ID            string
	Email         string
	PasswordHash  string
	FullName      string
	Status        string
	EmailVerified bool
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
