package usecase

import (
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/luan-nguyen-huu/chat-app-backend/config"
	"github.com/luan-nguyen-huu/chat-app-backend/internal/domain"
	"github.com/luan-nguyen-huu/chat-app-backend/internal/utils"
	token "github.com/luan-nguyen-huu/chat-app-backend/internal/utils/jwt"
)

type UserUsecase struct {
	repo domain.UserRepositoryInterface
	repoRefresh domain.RefreshTokenRepositoryInterface
	token *token.JWTMaker
}

type UserUsecaseInterface interface {
	RegisterUser(username string, password string, bio string) error
	LoginUser(username, password string) (string, string, error)
	GetMyProfile(userID string) (*domain.User, error)
	Refresh(refresh	string) (string, string, error)
}

func NewUserUsecase(repo domain.UserRepositoryInterface, repoRefresh domain.RefreshTokenRepositoryInterface,token *token.JWTMaker) *UserUsecase {
	return &UserUsecase{
		repo: repo,
		repoRefresh: repoRefresh,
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

	accessToken, _, err := u.token.CreateAccessToken(user.ID, config.Cfg.Token.AccessTTL)
	if err != nil {
		return "", "", err
	}

	refreshToken, claims, err := u.token.CreateRefreshToken(user.ID, config.Cfg.Token.RefreshTTL)
	if err != nil {
		return "", "", err
	}

	uid := pgtype.UUID{}
	if err := uid.Scan(claims.ID); err != nil {
		return "", "", fmt.Errorf("invalid claims.ID: %v", err)
	}
	if err := u.repoRefresh.Save(&domain.RefreshToken{
		ID:        uid,
		Token:     refreshToken,
		UserID:    user.ID,
		ExpiresAt: pgtype.Timestamptz{Time: time.Now().UTC().Add(config.Cfg.Token.RefreshTTL), Valid: true},
	}); err != nil {
		return "", "", fmt.Errorf("failed to save refresh token: %v", err)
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

func (u *UserUsecase) Refresh(refresh string) (string, string, error) {
	claims, err := u.token.VerifyRefreshToken(refresh)
	if err != nil {
		return "", "", fmt.Errorf("invalid refresh token: %v", err)
	}

	var tokenID pgtype.UUID
	if err := tokenID.Scan(claims.ID); err != nil {
		return "", "", fmt.Errorf("invalid token ID: %v", err)
	}

	revoked, err := u.repoRefresh.IsTokenRevoked(tokenID)
	if err != nil {
		return "", "", fmt.Errorf("failed to check token: %v", err)
	}
	if revoked {
		return "", "", fmt.Errorf("refresh token already revoked")
	}

	if err := u.repoRefresh.RevokeRefreshToken(tokenID); err != nil {
		return "", "", fmt.Errorf("failed to revoke token: %v", err)
	}

	accessToken, _, err := u.token.CreateAccessToken(claims.UserID, config.Cfg.Token.AccessTTL)
	if err != nil {
		return "", "", fmt.Errorf("failed to create access token: %v", err)
	}

	newRefreshToken, newClaim, err := u.token.CreateRefreshToken(claims.UserID, config.Cfg.Token.RefreshTTL)
	if err != nil {
		return "", "", fmt.Errorf("failed to create refresh token: %v", err)
	}

	var newUID pgtype.UUID
	if err := newUID.Scan(newClaim.ID); err != nil {
		return "", "", fmt.Errorf("invalid newClaim.ID: %v", err)
	}
	if err := u.repoRefresh.Save(&domain.RefreshToken{
		ID:        newUID,
		Token:     newRefreshToken,
		UserID:    claims.UserID,
		ExpiresAt: pgtype.Timestamptz{Time: time.Now().UTC().Add(config.Cfg.Token.RefreshTTL), Valid: true},
	}); err != nil {
		return "", "", fmt.Errorf("failed to save new refresh token: %v", err)
	}

	return accessToken, newRefreshToken, nil
}
