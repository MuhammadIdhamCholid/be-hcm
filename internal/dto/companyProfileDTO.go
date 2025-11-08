package dto

import "mime/multipart"

type CompanyPictureUpdate struct {
	CoverPicture *multipart.FileHeader `form:"coverPicture" json:"coverPicture" binding:"omitempty"`
	Picture      *multipart.FileHeader `form:"picture" json:"picture" binding:"omitempty"`
}

type CompanyInformationUpdate struct {
	Name          *string `form:"name" json:"name" binding:"required"`
	FoundedYear   *string `form:"foundedYear" json:"foundedYear" binding:"omitempty"`
	BussinessType *string `form:"bussinessType" json:"bussinessType" binding:"required"`
	Email         *string `form:"email" json:"email" binding:"omitempty,email"`
	Telephone     *string `form:"telephone" json:"telephone" binding:"omitempty"`
	Website       *string `form:"website" json:"website" binding:"omitempty"`
	NPWP          *string `form:"npwp" json:"npwp" binding:"omitempty"`
	RegionCode    *string `form:"regionCode" json:"regionCode" binding:"omitempty"`
	Address       *string `form:"address" json:"address" binding:"omitempty"`
	Instagram     *string `form:"instagram" json:"instagram" binding:"omitempty"`
	Facebook      *string `form:"facebook" json:"facebook" binding:"omitempty"`
	Youtube       *string `form:"youtube" json:"youtube" binding:"omitempty"`
}

type OwnerInformationUpdate struct {
	OwnerName        *string `form:"ownerName" json:"ownerName" binding:"omitempty"`
	OwnerPosition    *string `form:"ownerPosition" json:"ownerPosition" binding:"omitempty"`
	OwnerEmail       *string `form:"ownerEmail" json:"ownerEmail" binding:"omitempty,email"`
	OwnerPhoneNumber *string `form:"ownerPhoneNumber" json:"ownerPhoneNumber" binding:"omitempty"`
}

type FileDocument struct {
	FileName string                `form:"fileName" json:"fileName" binding:"required"`
	File     *multipart.FileHeader `form:"file" json:"file" binding:"required"`
}

type FileDocumentData struct {
	ID       string `json:"id"`
	FileName string `json:"fileName"`
	File     string `json:"file"`
}

type CompanyProfileResponse struct {
	ID string `json:"id"`
	// Company Picture and basic
	IDCompany     string `json:"idCompany"`
	Name          string `json:"name"`
	EmployeeCount int    `json:"employeeCount"`
	CoverPicture  string `json:"coverPicture"`
	Picture       string `json:"picture"`
	PackageName   string `json:"packageName"`
	IsActive      bool   `json:"isActive"`
	BussinessType string `json:"bussinessType"`

	// Company Information
	FoundedYear string `json:"foundedYear"`
	Email       string `json:"email"`
	Telephone   string `json:"telephone"`
	Website     string `json:"website"`
	NPWP        string `json:"npwp"`
	RegionCode  string `json:"regionCode"`
	Address     string `json:"address"`
	Instagram   string `json:"instagram"`
	Facebook    string `json:"facebook"`
	Youtube     string `json:"youtube"`

	// Owner Information
	OwnerName        string `json:"ownerName"`
	OwnerPosition    string `json:"ownerPosition"`
	OwnerEmail       string `json:"ownerEmail"`
	OwnerPhoneNumber string `json:"ownerPhoneNumber"`

	// File Document
	File []FileDocumentData `json:"file"`

	// Package dan Status
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
}
