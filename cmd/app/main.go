package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/luan-nguyen-huu/chat-app-backend/config"
	"github.com/luan-nguyen-huu/chat-app-backend/internal/initialize"
	"github.com/luan-nguyen-huu/chat-app-backend/internal/routers"
)

func main() {
	ctx := context.Background()

	db := initialize.InitDB(ctx)
	defer db.Close()

	usecases := initialize.InitUsecase(db)

	cfg := config.Cfg
	routers.RegisterRoutes(&cfg, usecases)

	addr := fmt.Sprintf("%s:%d", cfg.API.Host, cfg.API.Port)
	log.Printf("Server starting at %s\n", addr)

	if err := http.ListenAndServe(addr, cfg.HttpHandler); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
