package auth

import (
	"database/sql"
	"net/http"

	"github.com/Taterbro/portfolio-backend/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/sessions"
	"github.com/markbates/goth"
	"github.com/markbates/goth/gothic"
	"github.com/markbates/goth/providers/google"
)

func RegisterRoutes(r *gin.RouterGroup, cfg *config.Config, db *sql.DB) {
	h := NewHandler(cfg, db)

	store := sessions.NewCookieStore([]byte(cfg.SessionSecret))
	store.MaxAge(86400 * 3) //no idea what this number is btw
	store.Options.Path = "/"
	store.Options.HttpOnly = true
	store.Options.Secure = false
	store.Options.SameSite = http.SameSiteLaxMode
	gothic.Store = store
	goth.UseProviders(google.New(h.cfg.GoogleKey, h.cfg.GoogleSecret, "http://localhost:8080/api/auth/google/callback"))

	r.GET("/login", h.Login)
	r.GET("/google/callback", h.GoogleCallback)
}
