package auth

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"

	"github.com/Taterbro/portfolio-backend/internal/api"
	"github.com/Taterbro/portfolio-backend/internal/config"
	"github.com/Taterbro/portfolio-backend/internal/db/models"
	"github.com/gin-gonic/gin"
	"github.com/markbates/goth/gothic"
)

type Handler struct {
	cfg *config.Config
	db  *sql.DB
}

func NewHandler(cfg *config.Config, db *sql.DB) *Handler {
	return &Handler{
		cfg: cfg,
		db:  db,
	}
}

func (h Handler) Login(c *gin.Context) {
	c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), "provider", "google"))
	gothic.BeginAuthHandler(c.Writer, c.Request)
}

func (h Handler) GoogleCallback(c *gin.Context) {
	c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), "provider", "google"))
	user, err := gothic.CompleteUserAuth(c.Writer, c.Request)
	if err != nil {
		slog.Error("error handling callback", "error", err)
		api.Error(c, http.StatusInternalServerError, "Error while handling callback", nil)
		return
	}
	q := models.New(h.db)
	_, err = q.QueryUser(c, user.Email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			slog.Info("error trying to find user", "user", user.Email)
			api.Error(c, http.StatusNotFound, "unauthorized", nil)
			return
		} else {
			slog.Info("db query error", "err", err)
			api.Error(c, http.StatusInternalServerError, "something went wrong", nil)
			return
		}

	}
	accessToken, err := GenerateJWTToken()
	if err != nil {
		slog.Error("error generating token", "error", err)
		api.Error(c, http.StatusInternalServerError, "Error while generating token", nil)
		return
	}
	api.Success(c, http.StatusOK, map[string]string{"token": accessToken})

}
