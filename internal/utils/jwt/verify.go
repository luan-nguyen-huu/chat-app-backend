package utils

import (
	"fmt"

	"github.com/golang-jwt/jwt/v5"
)

func verifyToken(tokenStr, secret string) (*UserClaims, error) {
    token, err := jwt.ParseWithClaims(tokenStr, &UserClaims{}, func(token *jwt.Token) (interface{}, error) {
        if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, fmt.Errorf("invalid token signing method")
        }
        return []byte(secret), nil
    })
    if err != nil {
        return nil, fmt.Errorf("error parsing token: %w", err)
    }

    claims, ok := token.Claims.(*UserClaims)
    if !ok {
        return nil, fmt.Errorf("invalid token claims")
    }

    return claims, nil
}