package main

import (
	"context"
	"fmt"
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
    http.ListenAndServe(addr, cfg.HttpHandler)
}
