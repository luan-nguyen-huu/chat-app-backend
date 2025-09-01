package usecase

import (
	"github.com/luan-nguyen-huu/chat-app-backend/internal/domain"
)

type UserUsecase struct {
	repo domain.UserRepositoryInterface
}

type UserUsecaseInterface interface {
	CreateUser(user *domain.User) error
}

func NewUserUsecase(repo domain.UserRepositoryInterface) *UserUsecase {
	return &UserUsecase{repo: repo}
}

func (u *UserUsecase) CreateUser(user *domain.User) error {
	return u.repo.CreateUser(user)
}