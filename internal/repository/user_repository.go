package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/luan-nguyen-huu/chat-app-backend/internal/db/auth"
	"github.com/luan-nguyen-huu/chat-app-backend/internal/domain"
)

type UserRepository struct {
	 q *auth.Queries
}

func NewUserRepository(q *auth.Queries) domain.UserRepositoryInterface {
	return &UserRepository{q: q}
}

func (ur *UserRepository) RegisterUser(user *domain.User) error {
	_, err := ur.q.CreateUser(context.Background(), auth.CreateUserParams{
		Username: user.Username,
		Password: user.Password,
		Bio:      user.Bio,
	})
	return err
}

func (ur *UserRepository) GetUserByUsername(username string) (*domain.User, error) {
	user, err := ur.q.GetUserByUsername(context.Background(), username)
	if err != nil {
		return nil, err
	}
	return &domain.User{
		ID:        user.ID,
		Username:  user.Username,
		Password:  user.Password,
		Bio:       user.Bio,
	}, nil
}

func (ur *UserRepository) GetUserByID(id pgtype.UUID) (*domain.User, error) {
	user, err := ur.q.GetUser(context.Background(), id)
	if err != nil {
		return nil, err
	}
	return &domain.User{
		ID:        user.ID,
		Username:  user.Username,
		Bio:       user.Bio,
	}, nil
}