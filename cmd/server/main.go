package main

import (
	"log/slog"
	"os"

	"github.com/Taterbro/portfolio-backend/internal/config"
	models "github.com/Taterbro/portfolio-backend/internal/db"
	"github.com/Taterbro/portfolio-backend/internal/router"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load environment variables", "config_error", err)
		os.Exit(1)
	}

	db, err := models.Connect(cfg.DatabaseUrl)
	if err != nil {
		slog.Error("failed to connect to database", "db_connect_error", err)
		os.Exit(1)
	}
	defer db.Close()
	r := router.NewRouter(cfg, db)
	if err := r.Run(":8080"); err != nil {
		slog.Error("server failed to start", "error", err)
		os.Exit(1)
	}
}
