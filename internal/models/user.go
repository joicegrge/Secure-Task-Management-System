// Package models holds the data structures used across the API.
package models

import "time"

// User is one registered account.
// PasswordHash stores the bcrypt hash of the password, never the plain-text password.
// The json:"-" tag makes sure the hash is never included in any API response.
type User struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Role         string    `json:"role"` // "user" or "admin"
	CreatedAt    time.Time `json:"createdAt"`
}
