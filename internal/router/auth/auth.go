package auth

import (
	"database/sql"

	"github.com/Taterbro/portfolio-backend/internal/config"
	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

var conf *oauth2.Config

func RegisterRoutes(r *gin.RouterGroup, cfg *config.Config, db *sql.DB) {
	h := NewHandler(cfg, db)
	conf = &oauth2.Config{
		ClientID:     h.cfg.GoogleKey,
		ClientSecret: h.cfg.GoogleSecret,
		RedirectURL:  "http://localhost:8080/api/auth/google/callback", // must match what you registered in Google Cloud Console
		Scopes: []string{
			"https://www.googleapis.com/auth/userinfo.email",
			"https://www.googleapis.com/auth/userinfo.profile",
		},
		Endpoint: google.Endpoint,
	}

	r.GET("/login", h.Login)
	r.GET("/google/callback", h.GoogleCallback)
}
