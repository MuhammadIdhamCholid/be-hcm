package dto

import (
	"time"

	"github.com/google/uuid"
)

type CreateEmployeeRequest struct {
	EmployeeIDCard string     `json:"employeeIdCard" binding:"min=3,required" example:"1234567890"`
	Name           string     `json:"name" binding:"required" example:"Jono"`
	Email          string     `json:"email" binding:"required,email" example:"jono@example.com"`
	PhoneNumber    string     `json:"phoneNumber" binding:"required" example:"081234567890"`
	Status         string     `json:"status" example:"aktif"`  // default aktif
	RoleID         uuid.UUID  `json:"roleId" binding:"required" example:"1dsdajsnfaksjdkasd-asdkajnd1skdfakdjnf"`
	DateOfJoin     *time.Time `json:"dateOfJoin" example:"2022-01-01T00:00:00Z"`
}

type EmployeeResponse struct {
	Message string          `json:"message" example:"success"`
	Data    EmployeePayload `json:"data"`
}

type EmployeePayload struct {
	ID             uuid.UUID       `json:"id" example:"1dsdajsnfaksjdkasd-asdkajnd1skdfakdjnf"`
	UserID         uuid.UUID       `json:"userId" example:"1dsdajsnfaksjdkasd-asdkajnd1skdfakdjnf"`
	EmployeeIDCard string          `json:"employeeIdCard" example:"1234567890"`
	Name           string          `json:"name" example:"Jono"`
	Email          string          `json:"email" example:"jono@example.com"`
	PhoneNumber    string          `json:"phoneNumber" example:"081234567890"`
	Status         string          `json:"status" example:"aktif"`
	Role           RolePayloadMini `json:"role"`
	Position       string          `json:"position" example:"admin"`
	DateOfJoin     *time.Time      `json:"dateOfJoin" example:"2022-01-01T00:00:00Z"`
	CreatedAt      time.Time       `json:"createdAt" example:"2022-01-01T00:00:00Z"`
	UpdatedAt      time.Time       `json:"updatedAt" example:"2022-01-01T00:00:00Z"`
}

type RolePayloadMini struct {
	ID   uuid.UUID `json:"id" example:"1dsdajsnfaksjdkasd-asdkajnd1skdfakdjnf"`
	Name string    `json:"name" example:"HRD"`
}

type UpdateEmployeeRequest struct {
	EmployeeIDCard string     `json:"employeeIdCard" binding:"required"  example:"1234567890"`
	Name           string     `json:"name" binding:"required,min=3" example:"Joni"`
	Email          string     `json:"email" binding:"required,email" example:"joni@example.com"`
	PhoneNumber    string     `json:"phoneNumber" binding:"required" example:"081234567890"`
	Status         string     `json:"status" binding:"required" example:"aktif"`
	RoleID         uuid.UUID  `json:"roleId" binding:"required" example:"1dsdajsnfaksjdkasd-asdkajnd1skdfakdjnf"`
	DateOfJoin     *time.Time `json:"dateOfJoin" example:"2022-10-01T00:00:00Z"`
}

type EmployeeListResponse struct {
    Message string              `json:"message" example:"success"`
    Data    []EmployeePayload   `json:"data"`
}

type ImportEmployeeResult struct {
	Message string   `json:"message" example:"success"`
	Success []string `json:"success"`
	Fail    []string `json:"fail"`
}

type EmployeeError struct {
	Error string `json:"error" example:"error"`
	Detail string `json:"detail" example:"detail error"`
}