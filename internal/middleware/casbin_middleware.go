package middleware

import (
	"fmt"
	"log"
	"net/http"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
)

func CasbinMiddleware(enforcer *casbin.Enforcer) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := GetUserID(c)
		companyID := GetCompanyID(c)
		roleID := GetRoleID(c)
		if userID == "" || companyID == "" || roleID == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing user_id or company_id or role_id in context"})
			c.Abort()
			return
		}

		obj := c.GetString("obj")
		act := c.GetString("act")
		if obj == "" || act == "" {
			c.JSON(http.StatusForbidden, gin.H{"error": "missing obj or act in context"})
			c.Abort()
			return
		}

		sub := fmt.Sprintf("user:%s", userID)
		dom := fmt.Sprintf("company:%s", companyID)

		allowed, err := enforcer.Enforce(sub, dom, obj, act)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			c.Abort()
			return
		}
		if !allowed {
			log.Printf("❌ Forbidden: sub=%s, dom=%s, obj=%s, act=%s", sub, dom, obj, act)
			c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			c.Abort()
			return
		}

		c.Next()
	}
}
