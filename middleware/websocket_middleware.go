package middleware

import (
	"context"
	"net/http"
	"strings"

	"pet-community/service"
	"pet-community/types"

	"github.com/gin-gonic/gin"
)

func WebSocketAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.Query("token")
		if token == "" {
			authHeader := c.GetHeader("Authorization")
			if strings.HasPrefix(authHeader, "Bearer ") {
				token = strings.TrimPrefix(authHeader, "Bearer ")
			}
		}

		if token == "" {
			c.JSON(http.StatusUnauthorized, types.ErrorResponse(types.CodeUnauthorized, "请登录"))
			c.Abort()
			return
		}

		userID, err := service.ParseUserToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, types.ErrorResponse(types.CodeTokenExpired, "登录已过期"))
			c.Abort()
			return
		}

		ctx := context.WithValue(c.Request.Context(), "user_id", userID)
		c.Request = c.Request.WithContext(ctx)

		c.Next()
	}
}
