package usecase

import (
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/luan-nguyen-huu/chat-app-backend/config"
	"github.com/luan-nguyen-huu/chat-app-backend/internal/domain"
	"github.com/luan-nguyen-huu/chat-app-backend/internal/utils"
	token "github.com/luan-nguyen-huu/chat-app-backend/internal/utils/jwt"
)

type UserUsecase struct {
	repo domain.UserRepositoryInterface
	token *token.JWTMaker
}

type UserUsecaseInterface interface {
	RegisterUser(username string, password string, bio string) error
	LoginUser(username, password string) (string, string, error)
	GetMyProfile(userID string) (*domain.User, error)
}

func NewUserUsecase(repo domain.UserRepositoryInterface, token *token.JWTMaker) *UserUsecase {
	return &UserUsecase{
		repo: repo,
		token: token,
	}
}

func (u *UserUsecase) RegisterUser(username string, password string, bio string) error {
	hashing, err := utils.HashPassword(password)
	if err != nil {
		log.Println("Error hashing password:", err)
	}
	user := &domain.User{
		Username: username,
		Password: hashing,
		Bio:      pgtype.Text{String: bio, Valid: true},
	}
	return u.repo.RegisterUser(user)
}

func (u *UserUsecase) LoginUser(username, password string) (string, string, error) {
    user, err := u.repo.GetUserByUsername(username)
    if err != nil {
        return "", "", err
    }

    if err := utils.CheckPasswordHash(password, user.Password); err != nil {
        return "", "", fmt.Errorf("invalid username or password")
    }

    accessToken, _, err := u.token.CreateAccessToken(user.ID.Bytes, config.Cfg.Token.AccessTTL)
    if err != nil {
        return "", "", err
    }

    refreshToken, _, err := u.token.CreateRefreshToken(user.ID.Bytes, config.Cfg.Token.RefreshTTL)
    if err != nil {
        return "", "", err
    }

    return accessToken, refreshToken, nil
}


func (u *UserUsecase) GetMyProfile(userID string) (*domain.User, error) {
	uid := pgtype.UUID{}
	err := uid.Scan(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid userID: %v", err)
	}
	return u.repo.GetUserByID(uid)
}
