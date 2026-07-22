package router

import (
	"github.com/Taterbro/portfolio-backend/internal/config"
	"github.com/Taterbro/portfolio-backend/internal/router/auth"
	"github.com/gin-gonic/gin"
)

func NewRouter(cfg *config.Config) *gin.Engine {
	r := gin.Default()
	api := r.Group("/api")

	auth.RegisterRoutes(api.Group("/auth"), cfg)

	return r
}
