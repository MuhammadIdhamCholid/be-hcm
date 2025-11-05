package middleware

import (
	"context"
	"hcmosi-backend/database"
	"hcmosi-backend/internal/models"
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
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			c.Abort()
			return
		}

		ctx := context.Background()
		cacheKey := "user_profile_complete:" + userID

		val, err := database.RedisClient.Get(ctx, cacheKey).Result()
		if err == redis.Nil {
			// Cek DB kalau belum ada di cache
			var user models.Users
			if err := db.First(&user, "id = ?", userID).Error; err != nil {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "user not found"})
				c.Abort()
				return
			}

			if user.NeedsProfile {
				// User wajib isi profil
				database.RedisClient.Set(ctx, cacheKey, "false", time.Hour)
				c.JSON(http.StatusForbidden, gin.H{"error": "complete your profile first"})
				c.Abort()
				return
			}

			// Profil sudah lengkap
			database.RedisClient.Set(ctx, cacheKey, "true", time.Hour)
		} else if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to check profile status"})
			c.Abort()
			return
		} else if val == "false" {
			c.JSON(http.StatusForbidden, gin.H{"error": "complete your profile first"})
			c.Abort()
			return
		}

		c.Next()
	}
}
