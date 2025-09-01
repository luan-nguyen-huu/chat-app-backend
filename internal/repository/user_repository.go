package repository

import (
	"context"

	"github.com/luan-nguyen-huu/chat-app-backend/internal/db/auth"
	"github.com/luan-nguyen-huu/chat-app-backend/internal/domain"
)

type UserRepository struct {
	 q *auth.Queries
}

func NewUserRepository(q *auth.Queries) domain.UserRepositoryInterface {
	return &UserRepository{q: q}
}

func (r *UserRepository) CreateUser(user *domain.User) error {
	params := auth.CreateUserParams{
		Username: user.Username,
		Password: user.Password,
		Bio:      user.Bio,
	}
	_, err := r.q.CreateUser(context.TODO(), params)
	return err
}