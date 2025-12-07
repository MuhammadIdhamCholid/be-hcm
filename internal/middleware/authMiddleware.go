package middleware

import (
	"context"
	"humadify/database"
	"humadify/internal/dto"
	"humadify/internal/utils"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func JwtAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			log.Printf("[ERROR] JwtAuthMiddleware - missing authorization header")
			c.JSON(http.StatusUnauthorized, dto.Error{
				Message: "missing authorization header",
			})
			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == "" {
			log.Printf("[ERROR] JwtAuthMiddleware - invalid authorization header")
			c.JSON(http.StatusUnauthorized, dto.Error{
				Message: "invalid authorization header",
			})
			c.Abort()
			return
		}

		claims, err := utils.ValidateJWT(tokenString)
		if err != nil {
			log.Printf("[ERROR] JwtAuthMiddleware - invalid token: %v", err)
			c.JSON(http.StatusUnauthorized, dto.Error{
				Message: "invalid token",
				Detail:  err.Error(),
			})
			c.Abort()
			return
		}

		ctx := context.Background()
		exists, err := database.RedisClient.Exists(ctx, "blacklist:"+claims.ID).Result()
		if err != nil {
			log.Printf("[ERROR] JwtAuthMiddleware - failed to check token blacklist: %v", err)
			c.JSON(http.StatusInternalServerError, dto.Error{
				Message: "failed to check token blacklist",
				Detail:  err.Error(),
			})
			c.Abort()
			return
		}
		if exists > 0 {
			log.Printf("[ERROR] JwtAuthMiddleware - token has been revoked")
			c.JSON(http.StatusUnauthorized, dto.Error{
				Message: "token has been revoked",
			})
			c.Abort()
			return
		}

		// Set context values dari JWT claims
		c.Set(CtxUserIDKey, claims.UserID)
		c.Set(CtxEmployeeIDKey, claims.EmployeeID)
		c.Set(CtxCompanyProfileIDKey, claims.CompanyProfileID)
		c.Set(CtxRoleIDKey, claims.RoleID)
		c.Set(CtxRoleKey, claims.Role)
		c.Set("jti", claims.ID)
		c.Set("AccessToken", tokenString)

		c.Next()
	}
}
