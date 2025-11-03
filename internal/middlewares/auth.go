package middlewares

import (
	"event-booker/internal/response"
	"event-booker/pkg/jwt"
	"github.com/wb-go/wbf/ginext"
	"net/http"
	"strings"
	"time"
)

const bearerPrefix = "Bearer "

func Auth(manager *jwt.Manager) ginext.HandlerFunc {
	return func(c *ginext.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, bearerPrefix) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, response.Error("unauthorized"))
			return
		}

		token := strings.TrimPrefix(authHeader, bearerPrefix)

		claims, err := manager.ParseToken(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, response.Error("unauthorized"))
			return
		}

		if claims.ExpiresAt != nil && time.Now().After(claims.ExpiresAt.Time) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, response.Error("token expired"))
			return
		}

		c.Set("user_id", claims.UserID)
		c.Next()
	}
}
