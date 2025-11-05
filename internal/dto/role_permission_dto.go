package dto

import "github.com/google/uuid"

type RoleRequest struct {
	Name          string      `json:"name" binding:"required,min=3" example:"Admin"`
	Description   string      `json:"description" binding:"required" example:"Admin role"`
	PermissionIDs []uuid.UUID `json:"permissionIds" binding:"required" example:"1dsdajsnfaksjdkasd-asdkajnd1skdfakdjnf"`
}

type RoleResponse struct {
	Message string      `json:"message" example:"success"`
	Data    RolePayload `json:"data"`
}

type RolePayload struct {
	ID          uuid.UUID        `json:"id" example:"1dsdajsnfaksjdkasd-asdkajnd1skdfakdjnf"`
	Name        string           `json:"name" example:"Admin"`
	Description string           `json:"description" example:"Admin role"`
	Permissions []PermissionInfo `json:"permissions"`
}

type PermissionInfo struct {
	ID       string `json:"id" example:"1dsdajsnfaksjdkasd-asdkajnd1skdfakdjnf"`
	Name     string `json:"name" example:"Admin"`
	Action   string `json:"action" example:"read"`
	Resource string `json:"resource" example:"users"`
}

type RoleError struct {
	Error string `json:"error" example:"error"`
	Detail   string `json:"detail" example:"detail"`
}

type PermissionResponse struct {
	Message string            `json:"message" example:"success"`
	Data    []PermissionPayload `json:"data"`
}

type PermissionPayload struct {
	ID       uuid.UUID `json:"id" example:"1dsdajsnfaksjdkasd-asdkajnd1skdfakdjnf"`
	Name     string    `json:"name" example:"Admin"`
	Action   string    `json:"action" example:"read"`
	Resource string    `json:"resource" example:"users"`
}