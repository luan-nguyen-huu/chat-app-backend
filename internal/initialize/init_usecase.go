package initialize

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/luan-nguyen-huu/chat-app-backend/config"
	"github.com/luan-nguyen-huu/chat-app-backend/internal/db/auth"
	"github.com/luan-nguyen-huu/chat-app-backend/internal/repository"
	"github.com/luan-nguyen-huu/chat-app-backend/internal/usecase"
	token "github.com/luan-nguyen-huu/chat-app-backend/internal/utils/jwt"
)

type Usecases struct {
	UserUsecase *usecase.UserUsecase
}

func InitUsecase(db *pgxpool.Pool) *Usecases {
	queries := auth.New(db)
	userRepo := repository.NewUserRepository(queries)

	tokenMaker := token.NewJWTMaker(
		config.Cfg.Token.AccessSecretKey,
		config.Cfg.Token.RefreshSecretKey,
	)

	userUC := usecase.NewUserUsecase(userRepo, tokenMaker)

	return &Usecases{
		UserUsecase: userUC,
	}
}
