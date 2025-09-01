package initialize

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/lib/pq"

	"github.com/luan-nguyen-huu/chat-app-backend/config"
)

func InitDB(ctx context.Context) *pgxpool.Pool {
	dsn := config.Cfg.GetDSN()

    pool, err := pgxpool.New(ctx, dsn)
    if err != nil {
        log.Fatalf("cannot connect to db: %v", err)
    }

    if err := pool.Ping(ctx); err != nil {
        log.Fatalf("cannot ping db: %v", err)
    }

    log.Println("Connected to Postgres!")
    return pool
}
