package domain

import "github.com/jackc/pgx/v5/pgtype"

type RefreshToken struct {
    ID         pgtype.UUID
    UserID     pgtype.UUID
    Revoked    bool
    Token     string
    ExpiresAt pgtype.Timestamptz
    CreatedAt pgtype.Timestamptz
}

type RefreshTokenRepositoryInterface interface {
    Save(token *RefreshToken) error
    RevokeRefreshToken(id pgtype.UUID) error
    IsTokenRevoked(id pgtype.UUID) (bool, error)
}