package middleware

import (
	"context"
	"humadify/database"
	"humadify/internal/dto"
	"humadify/internal/models"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

func CheckProfileMiddleware(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := GetUserID(c)
		if userID == "" {
			log.Printf("[ERROR] Unauthorized: user id=%s", userID)
			c.JSON(http.StatusUnauthorized, dto.Error{
				Message: "unauthorized",
				Detail:  "user id not found in token",
			})
			c.Abort()
			return
		}

		ctx := context.Background()
		cacheKey := "user_profile_complete:" + userID

		val, err := database.RedisClient.Get(ctx, cacheKey).Result()
		if err == redis.Nil {
			var user models.User
			if err := db.First(&user, "id = ?", userID).Error; err != nil {
				log.Printf("[ERROR] failed to check profile status: %v", err)
				c.JSON(http.StatusUnauthorized, dto.Error{
					Message: "user not found",
					Detail:  err.Error(),
				})
				c.Abort()
				return
			}

			if user.NeedsProfile {
				database.RedisClient.Set(ctx, cacheKey, "false", time.Hour)
				log.Printf("[ERROR] profile not complete: %v", err)
				c.JSON(http.StatusForbidden, dto.Error{
					Message: "complete your profile first",
					Detail:  err.Error(),
				})
				c.Abort()
				return
			}

			database.RedisClient.Set(ctx, cacheKey, "true", time.Hour)
		} else if err != nil {
			log.Printf("[ERROR] failed to check profile status: %v", err)
			c.JSON(http.StatusInternalServerError, dto.Error{
				Message: "failed to check profile status",
				Detail:  err.Error(),
			})
			c.Abort()
			return
		} else if val == "false" {
			log.Printf("[ERROR] profile not complete")
			c.JSON(http.StatusForbidden, dto.Error{
				Message: "complete your profile first",
				Detail:  "profile not complete",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
