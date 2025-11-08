package middleware

import (
	"fmt"
	"humadify/internal/dto"
	"log"
	"net/http"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
)

func CasbinMiddleware(enforcer *casbin.Enforcer) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := GetUserID(c)
		employeeID := GetEmployeeID(c)
		companyProfileID := GetCompanyProfileID(c)
		roleID := GetRoleID(c)
		if userID == "" {
			log.Printf("[ERROR] Unauthorized: user id=%s", userID)
			c.JSON(http.StatusUnauthorized, dto.Error{
				Message: "unauthorized",
				Detail: "user id not found in token",
			})
			c.Abort()
			return
		}

		if roleID == "" {
			log.Printf("[ERROR] Unauthorized: role id=%s", roleID)
			c.JSON(http.StatusUnauthorized, dto.Error{
				Message: "unauthorized",
				Detail: "role id not found in token",
			})
			c.Abort()
			return
		}

		if employeeID == "" {
			log.Printf("[ERROR] Unauthorized: employee id=%s", employeeID)
			c.JSON(http.StatusUnauthorized, dto.Error{
				Message: "unauthorized",
				Detail: "employee id not found in token",
			})
			c.Abort()
			return
		}

		obj := c.GetString("obj")
		act := c.GetString("act")
		if obj == "" {
			log.Printf("[ERROR] Unauthorized: obj=%s", obj)
			c.JSON(http.StatusForbidden, dto.Error{
				Message: "error in casbin middleware",
				Detail: "obj is empty",
			})
			c.Abort()
			return
		}

		if act == "" {
			log.Printf("[ERROR] Unauthorized: act=%s", act)
			c.JSON(http.StatusForbidden, dto.Error{
				Message: "error in casbin middleware",
				Detail: "act is empty",
			})
			c.Abort()
			return
		}

		sub := fmt.Sprintf("user:%s", userID)
		dom := fmt.Sprintf("company:%s", companyProfileID)

		allowed, err := enforcer.Enforce(sub, dom, obj, act)
		if err != nil {
			log.Printf("[ERROR] Unauthorized: sub=%s, dom=%s, obj=%s, act=%s", sub, dom, obj, act)
			c.JSON(http.StatusInternalServerError, dto.Error{
				Message: "error in casbin middleware",
				Detail: err.Error()})
			c.Abort()
			return
		}
		if !allowed {
			log.Printf("[ERROR] Forbidden: sub=%s, dom=%s, obj=%s, act=%s", sub, dom, obj, act)
			c.JSON(http.StatusForbidden, dto.Error{
				Message: "forbidden",
				Detail: "user is not allowed to perform this action",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
