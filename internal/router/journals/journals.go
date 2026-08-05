package journals

import (
	"database/sql"

	"github.com/Taterbro/portfolio-backend/internal/config"
	"github.com/Taterbro/portfolio-backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.RouterGroup, cfg *config.Config, db *sql.DB) {
	h := NewHandler(cfg, db)
	r.GET("/", h.GetJournals)
	protected := r.Group("")
	protected.Use(middleware.AuthMiddleware)
	protected.POST("/", h.AddJournal)
	protected.PUT("/:id", h.EditJournal)
	protected.PUT("/:id/tags", h.ResetTags)
	protected.DELETE("/:id", h.DeleteJournal)

}
