package initialize

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/luan-nguyen-huu/chat-app-backend/internal/db/auth"
	"github.com/luan-nguyen-huu/chat-app-backend/internal/repository"
	"github.com/luan-nguyen-huu/chat-app-backend/internal/usecase"
)

type Usecases struct {
	UserUsecase *usecase.UserUsecase
}

func InitUsecase(db *pgxpool.Pool) *Usecases {
	queries := auth.New(db)                  
	userRepo := repository.NewUserRepository(queries)
	userUC := usecase.NewUserUsecase(userRepo)

	return &Usecases{
		UserUsecase: userUC,
	}
}
