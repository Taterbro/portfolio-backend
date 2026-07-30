package router

import (
	"database/sql"

	"github.com/Taterbro/portfolio-backend/internal/config"
	"github.com/Taterbro/portfolio-backend/internal/middleware"
	"github.com/Taterbro/portfolio-backend/internal/router/auth"
	"github.com/Taterbro/portfolio-backend/internal/router/experience"
	"github.com/gin-gonic/gin"
)

func NewRouter(cfg *config.Config, db *sql.DB) *gin.Engine {
	r := gin.Default()
	api := r.Group("/api")
	protected := api.Group("")
	protected.Use(middleware.AuthMiddleware)

	auth.RegisterRoutes(api.Group("/auth"), cfg, db)
	experience.RegisterRoutes(protected.Group("/experience"), cfg, db)

	return r
}
