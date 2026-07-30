package router

import (
	"database/sql"

	"github.com/Taterbro/portfolio-backend/internal/config"
	"github.com/Taterbro/portfolio-backend/internal/router/auth"
	"github.com/Taterbro/portfolio-backend/internal/router/experience"
	"github.com/gin-gonic/gin"
)

func NewRouter(cfg *config.Config, db *sql.DB) *gin.Engine {
	r := gin.Default()
	api := r.Group("/api")

	auth.RegisterRoutes(api.Group("/auth"), cfg, db)
	experience.RegisterRoutes(api.Group("/experience"), cfg, db)

	return r
}
