package featured

import (
	"database/sql"

	"github.com/Taterbro/portfolio-backend/internal/config"
	"github.com/Taterbro/portfolio-backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.RouterGroup, cfg *config.Config, db *sql.DB) {
	h := NewHandler(cfg, db)
	protected := r.Group("")
	protected.Use(middleware.AuthMiddleware)
	protected.POST("/", h.AddProject)
	protected.PUT("/:id", h.EditProject)
	protected.PUT("/:id/tags", h.ResetTags)
	protected.DELETE("/:id", h.DeleteProject)
	protected.PUT("/:id/tags", h.ResetTags)
	r.GET("/", h.GetProjects)

}
