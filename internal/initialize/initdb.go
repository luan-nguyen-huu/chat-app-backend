package initialize

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/lib/pq"

	"github.com/luan-nguyen-huu/chat-app-backend/config"
)

func InitDB() *pgxpool.Pool {
	cfg := config.Load()
	dsn := cfg.GetDSN()

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		log.Fatalf("cannot connect to db: %v", err)
	}

	if err := pool.Ping(context.Background()); err != nil {
		log.Fatalf("cannot ping db: %v", err)
	}

	log.Println("Connected to Postgres with pgxpool!")
	return pool
}
