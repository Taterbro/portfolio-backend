package experience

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
	r.GET("/", h.GetExperience)
	r.GET("/:id", h.GetSingleExperience)
	protected.POST("/", h.AddExperience)
	protected.PUT("/:id/tags", h.ReplaceTags)
	protected.DELETE("/:id/tags/:tag", h.DeleteSingleTag)
	protected.PUT("/:id", h.EditExperience)

}
