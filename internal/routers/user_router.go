package routers

import (
	"github.com/go-chi/chi/v5"
	"github.com/luan-nguyen-huu/chat-app-backend/internal/handler"
	"github.com/luan-nguyen-huu/chat-app-backend/internal/usecase"
	"github.com/luan-nguyen-huu/chat-app-backend/internal/middlewares"
	token "github.com/luan-nguyen-huu/chat-app-backend/internal/utils/jwt"
)

type UserRouter struct {
	usecase usecase.UserUsecaseInterface
	token *token.JWTMaker
}

func NewUserRouter(usecase usecase.UserUsecaseInterface, token *token.JWTMaker) *UserRouter {
	return &UserRouter{
		usecase: usecase,
		token: token,}
}

func (ur *UserRouter) RegisterUserRouter(r chi.Router) {
	h := handler.NewUserHandler(ur.usecase)
	r.Route("/users", func(r chi.Router) {
		r.Post("/register", h.Register)
		r.Post("/login", h.Login)
		r.Post("/refresh", h.Refresh)
		r.With(middlewares.GetAuthMiddleware(ur.token)).Get("/me", h.GetMyProfile)
	})
}
