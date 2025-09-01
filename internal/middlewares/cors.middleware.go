package middlewares

import (
	"net/http"

	"github.com/luan-nguyen-huu/chat-app-backend/config"
	"github.com/go-chi/cors"
)

func CORSMiddleware() func(http.Handler) http.Handler {
	return cors.Handler(cors.Options{
		AllowedOrigins:   []string{config.Cfg.Frontend},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token", "Cache-Control", "Last-Event-ID"},
		ExposedHeaders:   []string{"Link", "Content-Type", "Cache-Control", "Connection"},
		AllowCredentials: true,
		MaxAge:           300,
	})
}