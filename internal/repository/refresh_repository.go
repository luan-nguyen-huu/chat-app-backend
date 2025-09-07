package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/luan-nguyen-huu/chat-app-backend/internal/db/refresh"
	"github.com/luan-nguyen-huu/chat-app-backend/internal/domain"
)

type RefreshRepository struct {
	refresh *refresh.Queries
}

func NewRefreshRepository(refresh *refresh.Queries) domain.RefreshTokenRepositoryInterface {
	return &RefreshRepository{refresh: refresh}
}

func (r *RefreshRepository) Save(token *domain.RefreshToken) error {
	_, err := r.refresh.CreateRefreshToken(context.Background(), refresh.CreateRefreshTokenParams{
		ID:       token.ID,
		Token:     token.Token,
		UserID:    token.UserID,
		ExpiresAt: token.ExpiresAt,
	})
	return err
}

func (r *RefreshRepository) IsTokenRevoked(id pgtype.UUID) (bool, error) {
	token, err := r.refresh.GetRefreshToken(context.Background(), id)
	if err != nil {
		return false, err
	}
	return token.Revoked, nil
}

func (r *RefreshRepository) RevokeRefreshToken(id pgtype.UUID) error {
	return r.refresh.RevokeRefreshToken(context.Background(), id)
}
