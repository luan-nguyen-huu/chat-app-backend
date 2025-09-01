package utils

import (
    "fmt"
    "time"

    "github.com/golang-jwt/jwt/v5"
    "github.com/google/uuid"
)

type JWTMaker struct {
    accessSecret  string
    refreshSecret string
}

func NewJWTMaker(accessSecret, refreshSecret string) *JWTMaker {
    return &JWTMaker{
        accessSecret:  accessSecret,
        refreshSecret: refreshSecret,
    }
}


func (maker *JWTMaker) CreateAccessToken(id uuid.UUID, duration time.Duration) (string, *UserClaims, error) {
    claims, err := newUserClaims(id, duration)
    if err != nil {
        return "", nil, err
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    tokenStr, err := token.SignedString([]byte(maker.accessSecret))
    if err != nil {
        return "", nil, fmt.Errorf("error signing access token: %w", err)
    }

    return tokenStr, claims, nil
}

func (maker *JWTMaker) CreateRefreshToken(id uuid.UUID, duration time.Duration) (string, *UserClaims, error) {
    claims, err := newUserClaims(id, duration)
    if err != nil {
        return "", nil, err
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    tokenStr, err := token.SignedString([]byte(maker.refreshSecret))
    if err != nil {
        return "", nil, fmt.Errorf("error signing refresh token: %w", err)
    }

    return tokenStr, claims, nil
}

func (maker *JWTMaker) VerifyAccessToken(tokenStr string) (*UserClaims, error) {
    return verifyToken(tokenStr, maker.accessSecret)
}

func (maker *JWTMaker) VerifyRefreshToken(tokenStr string) (*UserClaims, error) {
    return verifyToken(tokenStr, maker.refreshSecret)
}

