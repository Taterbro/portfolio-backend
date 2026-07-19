package main

import (
	"context"
	"database/sql"
	"log/slog"
	"os"

	"github.com/Taterbro/portfolio-backend/internal/db/models"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	err := godotenv.Load()
	ctx := context.Background()

	if err != nil {
		slog.Error("Failed to load .env", "error", err)
		os.Exit(1)
	}
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
	}

	q := models.New(db)
	user, err := q.CreateUser(ctx, "veecipher@gmail.com")
	if err != nil {
		slog.Error("failed to seed database", "err", err)
		os.Exit(1)
	}
	slog.Info("seeded successfully", "id", user.ID, "email", user.Email)
}
