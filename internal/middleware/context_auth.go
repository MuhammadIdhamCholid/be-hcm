package middleware

import (
	"github.com/gin-gonic/gin"
)

const (
	CtxUserIDKey    = "user_id"
	CtxCompanyIDKey = "company_id"
	CtxRoleIDKey    = "role_id"
	CtxRoleKey      = "role"
	CtxEmployeeIDKey = "employee_id"
)

// helper function untuk ambil value dari context
func GetUserID(c *gin.Context) string {
	if val, exists := c.Get(CtxUserIDKey); exists {
		return val.(string)
	}
	return ""
}

func GetCompanyID(c *gin.Context) string {
	if val, exists := c.Get(CtxCompanyIDKey); exists {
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