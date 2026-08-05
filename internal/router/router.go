package router

import (
	"database/sql"

	"github.com/Taterbro/portfolio-backend/internal/config"
	"github.com/Taterbro/portfolio-backend/internal/router/auth"
	"github.com/Taterbro/portfolio-backend/internal/router/experience"
	"github.com/Taterbro/portfolio-backend/internal/router/featured"
	"github.com/Taterbro/portfolio-backend/internal/router/journals"
	"github.com/Taterbro/portfolio-backend/internal/router/projects"
	"github.com/gin-gonic/gin"
)

func NewRouter(cfg *config.Config, db *sql.DB) *gin.Engine {
	r := gin.Default()
	r.Static("/uploads", "uploads")
	api := r.Group("/api")

	api.Static("/uploads", "./uploads")
	auth.RegisterRoutes(api.Group("/auth"), cfg, db)
	experience.RegisterRoutes(api.Group("/experience"), cfg, db)
	projects.RegisterRoutes(api.Group("/projects/all"), cfg, db)
	featured.RegisterRoutes(api.Group("/projects/featured"), cfg, db)
	journals.RegisterRoutes(api.Group("/journals"), cfg, db)

	return r
}
