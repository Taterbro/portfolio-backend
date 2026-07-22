package auth

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/Taterbro/portfolio-backend/internal/api"
	"github.com/Taterbro/portfolio-backend/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/markbates/goth/gothic"
)

type Handler struct {
	cfg *config.Config
}

func NewHandler(cfg *config.Config) *Handler {
	return &Handler{
		cfg: cfg,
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
		api.Error(c, http.StatusInternalServerError, "Error while handling callback")
		return
	}
	slog.Info("logged in!", "user-data", user)
}
