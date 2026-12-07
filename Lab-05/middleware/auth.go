package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"incident-tracker/auth"
)

// AuthMiddleware перевіряє заголовок Authorization: Bearer <token>.
// При успіху кладе userID у контекст, інакше перериває запит зі статусом 401.
func AuthMiddleware(secretKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized access"})
			return
		}
		tokenString := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))

		claims, err := auth.ParseToken(tokenString, secretKey)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized access"})
			return
		}

		c.Set("userID", claims.UserID)
		c.Next()
	}
}
