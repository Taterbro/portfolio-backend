package middleware

import (
	"net/http"
	"strings"

	"github.com/Taterbro/portfolio-backend/internal/router/auth"
	"github.com/gin-gonic/gin"
)

func AuthMiddleware(c *gin.Context) {
	header := c.GetHeader("Authorization")
	if header == "" {
		c.AbortWithStatusJSON(http.StatusUnauthorized, map[string]string{"message": "missing auth header"})
		return
	}

	parts := strings.Split(header, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		c.AbortWithStatusJSON(http.StatusUnauthorized, map[string]string{"message": "invalid token format"})
		return
	}

	token, err := auth.ValidateToken(parts[1])
	if err != nil || !token.Valid {
		c.AbortWithStatusJSON(http.StatusUnauthorized, map[string]string{"message": "invalid token"})
		return
	}

	c.Next()
}
