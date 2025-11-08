package middleware

import (
	"github.com/gin-gonic/gin"
)

const (
	CtxUserIDKey           = "user_id"
	CtxEmployeeIDKey       = "employee_id"
	CtxCompanyProfileIDKey = "company_profile_id"
	CtxRoleIDKey           = "role_id"
	CtxRoleKey             = "role"
)

func GetUserID(c *gin.Context) string {
	if val, exists := c.Get(CtxUserIDKey); exists {
		return val.(string)
	}
	return ""
}

func GetCompanyProfileID(c *gin.Context) string {
	if val, exists := c.Get(CtxCompanyProfileIDKey); exists {
		return val.(string)
	}
	return ""
}

func GetRoleID(c *gin.Context) string {
	if val, exists := c.Get(CtxRoleIDKey); exists {
		return val.(string)
	}
	return ""
}

func GetRole(c *gin.Context) string {
	if val, exists := c.Get(CtxRoleKey); exists {
		return val.(string)
	}
	return ""
}

func GetEmployeeID(c *gin.Context) string {
	if val, exists := c.Get(CtxEmployeeIDKey); exists {
		return val.(string)
	}
	return ""
}
