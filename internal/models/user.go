package models

import "time"

const dobLayout = "2006-01-02"

// ── Request DTOs ──────────────────────────────────────────────────────────────

// CreateUserRequest is the JSON body for POST /users.
type CreateUserRequest struct {
	Name string `json:"name" validate:"required,min=2,max=100"`
	DOB  string `json:"dob"  validate:"required,dob_format,dob_not_future"`
}

// UpdateUserRequest is the JSON body for PUT /users/:id.
type UpdateUserRequest struct {
	Name string `json:"name" validate:"required,min=2,max=100"`
	DOB  string `json:"dob"  validate:"required,dob_format,dob_not_future"`
}

// ── Response DTOs ─────────────────────────────────────────────────────────────

// UserResponse is returned by create and update endpoints (no age).
type UserResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	DOB  string `json:"dob"`
}

// UserWithAgeResponse is returned by get endpoints (includes computed age).
type UserWithAgeResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	DOB  string `json:"dob"`
	Age  int    `json:"age"`
}

// ValidationErrorResponse is returned on 422 Unprocessable Entity.
type ValidationErrorResponse struct {
	Error   string   `json:"error"`
	Details []string `json:"details"`
}

// ErrorResponse is the general error envelope.
type ErrorResponse struct {
	Error string `json:"error"`
}

// ── Helpers ───────────────────────────────────────────────────────────────────

// DOBLayout is the canonical date format used throughout the project.
func DOBLayout() string { return dobLayout }

// CalculateAge returns the number of completed years between dob and today.
func CalculateAge(dob time.Time) int {
	now := time.Now()
	years := now.Year() - dob.Year()
	// Subtract a year if the birthday hasn't occurred yet this calendar year.
	if now.Month() < dob.Month() ||
		(now.Month() == dob.Month() && now.Day() < dob.Day()) {
		years--
	}
	return years
}