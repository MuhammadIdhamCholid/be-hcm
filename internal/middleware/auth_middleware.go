package middleware

import (
	"context"
	"net/http"
	"strings"

	"hcmosi-backend/database"
	"hcmosi-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

func JwtAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing authorization header"})
			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization header"})
			c.Abort()
			return
		}

		claims, err := utils.ValidateJWT(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token", "details": err.Error()})
			c.Abort()
			return
		}

		// cek blacklist by jti
		ctx := context.Background()
		exists, err := database.RedisClient.Exists(ctx, "blacklist:"+claims.ID).Result()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "failed to check token blacklist",
				"details": err.Error(),
			})
			c.Abort()
			return
		}
		if exists > 0 {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "token has been revoked"})
			c.Abort()
			return
		}

		// simpan ke context
		c.Set(CtxUserIDKey, claims.UserID)
		c.Set(CtxCompanyIDKey, claims.CompanyID)
		c.Set(CtxRoleIDKey, claims.RoleID)
		c.Set(CtxRoleKey, claims.Role)
		c.Set("jti", claims.ID)
		c.Set("AccessToken", tokenString)
		c.Set("attr", claims.Attr)

		c.Next()
	}
}
