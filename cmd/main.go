package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/edemarobert/ecom_api.git/internal/env"
	"github.com/jackc/pgx/v5"
)

func main() {
	ctx := context.Background()

	cfg := config{
		addr: ":8080",
		db: dbConfig{
			dsn: env.GetString("GOOSE_DBSTRING", "host=localhost port=5432 user=postgres dbname=ecom password=asdfghjkl sslmode=disable"),
		},
	}

	//Logger
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	conn, err := pgx.Connect(ctx, cfg.db.dsn)
	if err != nil {
		panic(err)
		// os.Exit(1)
	}
	defer conn.Close(ctx)

	api := application{
		config: cfg,
	}

	logger.Info("Connect to database", "dsn", cfg.db.dsn)

	if err := api.run(api.mount()); err != nil {
		slog.Error("Server failed to start", "error", err)
		os.Exit(1)
	}

}
