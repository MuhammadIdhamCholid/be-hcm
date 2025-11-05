package handlers

import (
	"hcmosi-backend/internal/dto"
	"hcmosi-backend/internal/middleware"
	"hcmosi-backend/internal/services/role_permissions"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type RoleHandler struct {
	RoleService services.RoleServiceInterface
}

func NewRoleHandler(roleService services.RoleServiceInterface) *RoleHandler {
	return &RoleHandler{
		RoleService: roleService,
	}
}

// SearchRolesHandler searches for roles within a company
// @Summary Search Roles
// @Description Retrieves a list of roles for the authenticated company. Supports optional keyword filtering.
// @Tags Roles and Permissions
// @Accept json
// @Produce json
// @Param q query string false "Search keyword for filtering roles (e.g. role name, description)"
// @Success 200 {array} dto.RolePayload "Successful response with list of roles"
// @Failure 401 {object} dto.RoleError "Unauthorized (invalid or missing token / company ID)"
// @Failure 500 {object} dto.RoleError "Internal server error"
// @Router /api/role-and-permissions/search [get]
// @Security ApiKeyAuth
func (h *RoleHandler) SearchRolesHandler(c *gin.Context) {
	companyID, err := uuid.Parse(middleware.GetCompanyID(c))
	if err != nil {
		c.JSON(http.StatusUnauthorized, dto.RoleError{
			Error:  "invalid company ID",
			Detail: err.Error(),
		})
		return
	}

	keyword := c.Query("q") // ?q=HRD

	roles, err := h.RoleService.SearchRoles(companyID, keyword)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.RoleError{
			Error:  "failed to search roles",
			Detail: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Roles fetched successfully",
		"data":    roles,
	})
}

// GetAllRolesHandler retrieves all roles for a company
// @Summary Get All Roles
// @Description Retrieves a list of all roles associated with the authenticated company. Company ID is taken from the authentication context (JWT).
// @Tags Roles and Permissions
// @Accept json
// @Produce json
// @Success 200 {array} dto.RolePayload "Successful response with list of roles"
// @Failure 401 {object} dto.RoleError "Unauthorized (invalid or missing token / company ID)"
// @Failure 500 {object} dto.RoleError "Internal server error"
// @Router /api/role-and-permissions [get]
// @Security ApiKeyAuth
func (h *RoleHandler) GetAllRolesHandler(c *gin.Context) {
	companyID, err := uuid.Parse(middleware.GetCompanyID(c))
	if err != nil {
		c.JSON(http.StatusUnauthorized, dto.RoleError{
			Error:  "invalid company ID",
			Detail: err.Error(),
		})
		return
	}

	roles, err := h.RoleService.GetAllRoles(companyID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.RoleError{
			Error:  "failed to get roles",
			Detail: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Roles fetched successfully",
		"data":    roles,
	})
}

// GetAllPermissionsHandler retrieves all permissions for a company
// @Summary Get All Permission
// @Description Retrieves a list of all permissions associated with the authenticated company. Company ID is taken from the authentication context (JWT).
// @Tags Roles and Permissions
// @Accept json
// @Produce json
// @Success 200 {array} dto.PermissionPayload "Successful response with list of roles"
// @Failure 401 {object} dto.RoleError "Unauthorized (invalid or missing token / company ID)"
// @Failure 500 {object} dto.RoleError "Internal server error"
// @Router /api/permissions [get]
// @Security ApiKeyAuth
func (h *RoleHandler) GetAllPermissionsHandler(c *gin.Context) {
	companyID, err := uuid.Parse(middleware.GetCompanyID(c))
	if err != nil {
		c.JSON(http.StatusUnauthorized, dto.RoleError{
			Error:  "invalid company ID",
			Detail: err.Error(),
		})
		return
	}

	permissions, err := h.RoleService.GetAllPermissions(companyID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.RoleError{
			Error:  "internal_error",
			Detail: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.PermissionResponse{
		Message: "success",
		Data:    permissions,
	})
}

// CreateRoleHandler creates a new role with permissions
// @Summary Create Role
// @Description Creates a new role with specified permissions for a company. User and company IDs are taken from the authentication context (JWT).
// @Tags Roles and Permissions
// @Accept json
// @Produce json
// @Param request body dto.RoleRequest true "Role creation request data"
// @Success 200 {object} dto.RoleResponse "Successful role creation response"
// @Failure 400 {object} dto.RoleError "Invalid request payload or missing permissions"
// @Failure 401 {object} dto.RoleError "Unauthorized (invalid or missing token)"
// @Failure 500 {object} dto.RoleError "Internal server error"
// @Router /api/role-and-permissions [post]
// @Security ApiKeyAuth
func (h *RoleHandler) CreateRoleHandler(c *gin.Context) {
	var req dto.RoleRequest

	userIDStr := middleware.GetUserID(c)
	companyIDStr := middleware.GetCompanyID(c)
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.RoleError{
			Error:  "invalid request payload",
			Detail: err.Error(),
		})
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusUnauthorized, dto.RoleError{
			Error:  "invalid user ID",
			Detail: err.Error(),
		})
		return
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		c.JSON(http.StatusUnauthorized, dto.RoleError{
			Error:  "invalid company ID",
			Detail: err.Error(),
		})
		return
	}

	resp, err := h.RoleService.CreateRoleWithPermissions(userID, companyID, req)
	if err != nil {
		if strings.Contains(err.Error(), "permissions are required") {
			c.JSON(http.StatusBadRequest, dto.RoleError{
				Error:  "permissions are required",
				Detail: err.Error(),
			})
			return
		}

		c.JSON(http.StatusInternalServerError, dto.RoleError{
			Error:  "failed to create role",
			Detail: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// UpdateRoleHandler updates an existing role with permissions
// @Summary Update Role
// @Description Updates a role's details and permissions for a specific company. User and company IDs are taken from the authentication context (JWT).
// @Tags Roles and Permissions
// @Accept json
// @Produce json
// @Param id path string true "Role ID (UUID)"
// @Param request body dto.RoleRequest true "Role update request data"
// @Success 200 {object} dto.RoleResponse "Successful role update response"
// @Failure 400 {object} dto.RoleError "Invalid request payload or role ID"
// @Failure 401 {object} dto.RoleError "Unauthorized (invalid or missing token)"
// @Failure 500 {object} dto.RoleError "Internal server error"
// @Router /api/role-and-permissions/{id} [put]
// @Security ApiKeyAuth
func (h *RoleHandler) UpdateRoleHandler(c *gin.Context) {
	var req dto.RoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.RoleError{
			Error:  "invalid request payload",
			Detail: err.Error(),
		})
		return
	}

	roleID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.RoleError{
			Error:  "invalid role ID",
			Detail: err.Error(),
		})
		return
	}

	userID, err := uuid.Parse(middleware.GetUserID(c))
	if err != nil {
		c.JSON(http.StatusUnauthorized, dto.RoleError{
			Error:  "invalid user ID",
			Detail: err.Error(),
		})
		return
	}

	companyID, err := uuid.Parse(middleware.GetCompanyID(c))
	if err != nil {
		c.JSON(http.StatusUnauthorized, dto.RoleError{
			Error:  "invalid company ID",
			Detail: err.Error(),
		})
		return
	}

	resp, err := h.RoleService.UpdateRoleWithPermissions(roleID, userID, companyID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.RoleError{
			Error:  "failed to update role",
			Detail: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// DeleteRoleHandler deletes a role
// @Summary Delete Role
// @Description Deletes a specific role for a company. Company ID is taken from the authentication context (JWT).
// @Tags Roles and Permissions
// @Accept json
// @Produce json
// @Param id path string true "Role ID (UUID)"
// @Success 200 {object} dto.RoleResponse "Successful role deletion response"
// @Failure 400 {object} dto.RoleError "Invalid role ID"
// @Failure 401 {object} dto.RoleError "Unauthorized (invalid or missing token)"
// @Failure 500 {object} dto.RoleError "Internal server error"
// @Router /api/role-and-permissions/{id} [delete]
// @Security ApiKeyAuth
func (h *RoleHandler) DeleteRoleHandler(c *gin.Context) {
	roleID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.RoleError{
			Error:  "invalid role ID",
			Detail: err.Error(),
		})
		return
	}

	companyID, err := uuid.Parse(middleware.GetCompanyID(c))
	if err != nil {
		c.JSON(http.StatusUnauthorized, dto.RoleError{
			Error:  "invalid company ID",
			Detail: err.Error(),
		})
		return
	}

	userID, err := uuid.Parse(middleware.GetUserID(c))
	if err != nil {
		c.JSON(http.StatusUnauthorized, dto.RoleError{
			Error:  "invalid user ID",
			Detail: err.Error(),
		})
		return
	}

	resp, err := h.RoleService.DeleteRole(userID, roleID, companyID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.RoleError{
			Error:  "failed to delete role",
			Detail: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}
