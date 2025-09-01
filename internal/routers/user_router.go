package routers

import (
	"github.com/go-chi/chi/v5"
	"github.com/luan-nguyen-huu/chat-app-backend/internal/handler"
	"github.com/luan-nguyen-huu/chat-app-backend/internal/usecase"
)

type UserRouter struct {
	usecase usecase.UserUsecaseInterface
}

func NewUserRouter(usecase usecase.UserUsecaseInterface) *UserRouter {
	return &UserRouter{usecase: usecase}
}

func (ur *UserRouter) RegisterUserRouter(r chi.Router) {
	h := handler.NewUserHandler(ur.usecase)
	r.Route("/users", func(r chi.Router) {
		r.Post("/", h.CreateUser)
	})
}
