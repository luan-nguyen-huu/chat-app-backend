package utils

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)


type UserClaims struct {
    UserID uuid.UUID `json:"user_id"`
    jwt.RegisteredClaims
}

func newUserClaims(id uuid.UUID, duration time.Duration) (*UserClaims, error) {
    tokenID, err := uuid.NewRandom()
    if err != nil {
        return nil, fmt.Errorf("error generating token ID: %w", err)
    }

    return &UserClaims{
        UserID: id,
        RegisteredClaims: jwt.RegisteredClaims{
            ID:        tokenID.String(),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(duration)),
        },
    }, nil
}