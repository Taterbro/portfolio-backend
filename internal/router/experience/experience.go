package experience

import (
	"database/sql"

	"github.com/Taterbro/portfolio-backend/internal/config"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(c *gin.RouterGroup, cfg *config.Config, db *sql.DB) {}
