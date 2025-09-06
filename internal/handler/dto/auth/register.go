// internal/dto/register_request.go
package dto

import (
	"errors"
	"regexp"
)

type RegisterRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Bio      string `json:"bio"`
}

func (r RegisterRequest) Validate() error {
	// --- username checks ---
	if r.Username == "" || r.Password == "" {
		return errors.New("username and password are required")
	}

	if len(r.Username) < 3 || len(r.Username) > 30 {
		return errors.New("username must be between 3 and 30 characters")
	}
	if !regexp.MustCompile(`^[a-zA-Z0-9_]+$`).MatchString(r.Username) {
		return errors.New("username can only contain letters, numbers, and underscores")
	}

	// --- password checks ---
	if len(r.Password) < 8 {
		return errors.New("password must be at least 8 characters")
	}

	hasLower := regexp.MustCompile(`[a-z]`).MatchString(r.Password)
	hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(r.Password)
	hasNumber := regexp.MustCompile(`[0-9]`).MatchString(r.Password)
	hasSpecial := regexp.MustCompile(`[^a-zA-Z0-9]`).MatchString(r.Password)

	if !hasLower || !hasUpper || !hasNumber || !hasSpecial {
		return errors.New("password must contain uppercase, lowercase, number, and special character")
	}

	// --- bio check ---
	if len(r.Bio) > 255 {
		return errors.New("bio must not exceed 255 characters")
	}

	return nil
}

