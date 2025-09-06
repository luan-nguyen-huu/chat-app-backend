package routers

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/luan-nguyen-huu/chat-app-backend/config"
	"github.com/luan-nguyen-huu/chat-app-backend/internal/initialize"
	"github.com/luan-nguyen-huu/chat-app-backend/internal/middlewares"
	utils "github.com/luan-nguyen-huu/chat-app-backend/internal/utils/jwt"
)

func RegisterRoutes(cfg *config.Config, usecases *initialize.Usecases) {
    cfg.HttpHandler = chi.NewRouter()
    r := cfg.HttpHandler

    r.Use(middlewares.CORSMiddleware())
    r.Use(middleware.Logger)

    tokenMaker := utils.NewJWTMaker(cfg.Token.AccessSecretKey, cfg.Token.RefreshSecretKey)

    ur := NewUserRouter(usecases.UserUsecase, tokenMaker)

    r.Route("/api/v1", func(r chi.Router) {
        ur.RegisterUserRouter(r)
    })
}
