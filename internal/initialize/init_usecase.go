package initialize

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/luan-nguyen-huu/chat-app-backend/config"
	"github.com/luan-nguyen-huu/chat-app-backend/internal/db/auth"
	"github.com/luan-nguyen-huu/chat-app-backend/internal/db/refresh"
	"github.com/luan-nguyen-huu/chat-app-backend/internal/repository"
	"github.com/luan-nguyen-huu/chat-app-backend/internal/usecase"
	token "github.com/luan-nguyen-huu/chat-app-backend/internal/utils/jwt"
)

type Usecases struct {
	UserUsecase *usecase.UserUsecase
}

func InitUsecase(db *pgxpool.Pool) *Usecases {
	auth := auth.New(db)
	refresh := refresh.New(db)

	userRepo := repository.NewUserRepository(auth)
	refreshRepo := repository.NewRefreshRepository(refresh)

	tokenMaker := token.NewJWTMaker(
		config.Cfg.Token.AccessSecretKey,
		config.Cfg.Token.RefreshSecretKey,
	)

	userUC := usecase.NewUserUsecase(userRepo, refreshRepo, tokenMaker)

	return &Usecases{
		UserUsecase: userUC,
	}
}
