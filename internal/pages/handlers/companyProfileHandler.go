package handlers

import (
	"humadify/internal/dto"
	"humadify/internal/middleware"
	"humadify/internal/pages/services"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type CompanyProfileHandler struct {
	CompanyProfileService services.CompanyProfileServiceInterface
}

func NewCompanyProfileHandler(companyProfileService services.CompanyProfileServiceInterface) *CompanyProfileHandler {
	return &CompanyProfileHandler{
		CompanyProfileService: companyProfileService,
	}
}

// UpdateCompanyPictureHandler godoc
// @Security ApiKeyAuth
// @Summary Update company profile picture
// @Description Update or replace the company’s profile picture. Requires user and employee authentication.
// @Tags Company Profile
// @Accept multipart/form-data
// @Produce json
// @Param company_id path string true "Company ID (UUID)"
// @Param picture formData file true "Company profile picture file (PNG, JPG, JPEG)"
// @Success 200 {object} dto.CompanyProfileResponse "Company picture updated successfully"
// @Failure 400 {object} dto.Error "Invalid request parameters or body"
// @Failure 401 {object} dto.Error "Unauthorized - missing or invalid credentials"
// @Failure 500 {object} dto.Error "Failed to update company picture"
// @Router /api/company-profile/update/picture [put]
func (h *CompanyProfileHandler) UpdateCompanyPictureHandler(c *gin.Context) {
	userIDStr := middleware.GetUserID(c)
	employeeIDStr := middleware.GetEmployeeID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)
	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] UpdateCompanyPictureHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  err.Error(),
		})
		return
	}

	employeeID, err := uuid.Parse(employeeIDStr)
	if err != nil {
		log.Printf("[ERROR] UpdateCompanyPictureHandler - invalid employee ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid employee ID",
			Detail:  err.Error(),
		})
		return
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] UpdateCompanyPictureHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  err.Error(),
		})
		return
	}

	var req dto.CompanyPictureUpdate
	if err := c.ShouldBind(&req); err != nil {
		log.Printf("[ERROR] UpdateCompanyPictureHandler - invalid request body: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request body",
			Detail:  err.Error(),
		})
		return
	}

	resp, err := h.CompanyProfileService.UpdateCompanyPicture(userID, employeeID, companyID, &req, ipAddress)
	if err != nil {
		log.Printf("[ERROR] UpdateCompanyPictureHandler - failed to update company picture: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to update company picture",
			Detail:  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// UpdateCompanyInformationHandler godoc
// @Security ApiKeyAuth
// @Summary Update company information
// @Description Update general information of the company such as name, address, contact, and business details.
// @Tags Company Profile
// @Accept json
// @Produce json
// @Param request body dto.CompanyInformationUpdate true "Company information update payload"
// @Success 200 {object} dto.CompanyProfileResponse "Company information updated successfully"
// @Failure 400 {object} dto.Error "Invalid request body or parameters"
// @Failure 401 {object} dto.Error "Unauthorized - missing or invalid credentials"
// @Failure 500 {object} dto.Error "Failed to update company information"
// @Router /api/company-profile/update/company-information [put]
func (h *CompanyProfileHandler) UpdateCompanyInformationHandler(c *gin.Context) {
	userIDStr := middleware.GetUserID(c)
	employeeIDStr := middleware.GetEmployeeID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)
	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] UpdateCompanyInformationHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  err.Error(),
		})
		return
	}

	employeeID, err := uuid.Parse(employeeIDStr)
	if err != nil {
		log.Printf("[ERROR] UpdateCompanyInformationHandler - invalid employee ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid employee ID",
			Detail:  err.Error(),
		})
		return
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] UpdateCompanyInformationHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  err.Error(),
		})
		return
	}

	var req dto.CompanyInformationUpdate
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] UpdateCompanyInformationHandler - invalid JSON body: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid JSON body",
			Detail:  err.Error(),
		})
		return
	}

	resp, err := h.CompanyProfileService.UpdateCompanyInformation(userID, employeeID, companyID, &req, ipAddress)
	if err != nil {
		log.Printf("[ERROR] UpdateCompanyInformationHandler - failed to update company information: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to update company information",
			Detail:  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// UpdateOwnerInformationHandler godoc
// @Security ApiKeyAuth
// @Summary Update company owner information
// @Description Update the owner or founder details of the company such as name, email, and contact info.
// @Tags Company Profile
// @Accept json
// @Produce json
// @Param request body dto.OwnerInformationUpdate true "Owner information update payload"
// @Success 200 {object} dto.CompanyProfileResponse "Owner information updated successfully"
// @Failure 400 {object} dto.Error "Invalid request body or parameters"
// @Failure 401 {object} dto.Error "Unauthorized - missing or invalid credentials"
// @Failure 500 {object} dto.Error "Failed to update owner information"
// @Router /api/company/update/company-owner [put]
func (h *CompanyProfileHandler) UpdateOwnerInformationHandler(c *gin.Context) {

	userIDStr := middleware.GetUserID(c)
	employeeIDStr := middleware.GetEmployeeID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)
	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] UpdateOwnerInformationHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  err.Error(),
		})
		return
	}
	employeeID, err := uuid.Parse(employeeIDStr)
	if err != nil {
		log.Printf("[ERROR] UpdateOwnerInformationHandler - invalid employee ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid employee ID",
			Detail:  err.Error(),
		})
		return
	}
	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] UpdateOwnerInformationHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  err.Error(),
		})
		return
	}

	var req dto.OwnerInformationUpdate
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] UpdateOwnerInformationHandler - invalid JSON body: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid JSON body",
			Detail:  err.Error(),
		})
		return
	}

	resp, err := h.CompanyProfileService.UpdateOwnerInformation(userID, employeeID, companyID, &req, ipAddress)
	if err != nil {
		log.Printf("[ERROR] UpdateOwnerInformationHandler - failed to update owner information: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to update owner information",
			Detail:  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// GetCompanyDocumentsHandler godoc
// @Security ApiKeyAuth
// @Summary Get all company documents
// @Description Fetch all uploaded documents for a specific company
// @Tags Company Profile
// @Accept json
// @Produce json
// @Param company_id path string true "Company ID (UUID)"
// @Success 200 {object} dto.FileDocumentData "List of company documents"
// @Failure 400 {object} dto.Error "Invalid company ID"
// @Failure 500 {object} dto.Error "Failed to fetch company documents"
// @Router /api/company-profile/data/document [get]
func (h *CompanyProfileHandler) DataFilesCompanyHandler(c *gin.Context) {
	companyIDStr := middleware.GetCompanyProfileID(c)
	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] DataFilesCompanyHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  err.Error(),
		})
		return
	}

	resp, err := h.CompanyProfileService.DataFilesCompany(companyID)
	if err != nil {
		log.Printf("[ERROR] DataFilesCompanyHandler - failed to fetch company documents: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to fetch company documents",
			Detail:  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// UploadCompanyDocumentHandler godoc
// @Security ApiKeyAuth
// @Summary Upload a company document
// @Description Upload a new document (PDF, image, etc.) for the authenticated company profile.
// @Tags Company Profile
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "File to upload"
// @Param fileName formData string false "Custom file name (optional)"
// @Success 200 {object} dto.CompanyProfileResponse "Document uploaded successfully"
// @Failure 400 {object} dto.Error "Invalid company ID or missing file"
// @Failure 401 {object} dto.Error "Unauthorized - missing or invalid credentials"
// @Failure 404 {object} dto.Error "Company not found"
// @Failure 500 {object} dto.Error "Failed to upload company document"
// @Router /api/company-profile/create-document [post]
func (h *CompanyProfileHandler) UploadCompanyDocumentHandler(c *gin.Context) {
	companyIDStr := middleware.GetCompanyProfileID(c)

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] UploadCompanyDocumentHandler - invalid companyID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid companyID",
			Detail:  err.Error(),
		})
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		log.Printf("[ERROR] UploadCompanyDocumentHandler - no file uploaded: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "file is required",
			Detail:  err.Error(),
		})
		return
	}

	fileName := c.PostForm("fileName")
	if fileName == "" {
		fileName = file.Filename
	}

	userID, _ := uuid.Parse(middleware.GetUserID(c))
	employeeID, _ := uuid.Parse(middleware.GetEmployeeID(c))
	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	req := &dto.FileDocument{
		FileName: fileName,
		File:     file,
	}

	resp, err := h.CompanyProfileService.UploadCompanyDocument(userID, employeeID, companyID, req, ipAddress)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			log.Printf("[ERROR] UploadCompanyDocumentHandler - document not found: %v", err)
			c.JSON(http.StatusNotFound, dto.Error{
				Message: "document not found",
				Detail:  err.Error(),
			})
			return
		}

		log.Printf("[ERROR] UploadCompanyDocumentHandler - failed to upload document: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to upload document",
			Detail:  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// DeleteCompanyDocumentHandler godoc
// @Security ApiKeyAuth
// @Summary Delete a company document
// @Description Remove an existing company document by its file ID.
// @Tags Company Profile
// @Accept json
// @Produce json
// @Param file_id path string true "File ID (UUID)"
// @Success 200 {object} dto.Success "Company document deleted successfully"
// @Failure 400 {object} dto.Error "Invalid company ID or file ID"
// @Failure 401 {object} dto.Error "Unauthorized - missing or invalid credentials"
// @Failure 404 {object} dto.Error "Company or document not found"
// @Failure 500 {object} dto.Error "Failed to delete company document"
// @Router /api/company-profile/document/{file_id} [delete]
func (h *CompanyProfileHandler) DeleteCompanyDocumentHandler(c *gin.Context) {
	fileIDParam := c.Param("file_id")

	companyIDStr := middleware.GetCompanyProfileID(c)
	userIDStr := middleware.GetUserID(c)
	employeeIDStr := middleware.GetEmployeeID(c)

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] DeleteCompanyDocumentHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  err.Error(),
		})
		return
	}

	fileID, err := uuid.Parse(fileIDParam)
	if err != nil {
		log.Printf("[ERROR] DeleteCompanyDocumentHandler - invalid file ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid file ID",
			Detail:  err.Error(),
		})
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] DeleteCompanyDocumentHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  err.Error(),
		})
		return
	}

	employeeID, err := uuid.Parse(employeeIDStr)
	if err != nil {
		log.Printf("[ERROR] DeleteCompanyDocumentHandler - invalid employee ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid employee ID",
			Detail:  err.Error(),
		})
		return
	}

	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	_, err = h.CompanyProfileService.DeleteCompanyDocument(userID, employeeID, companyID, fileID, ipAddress)
	if err != nil {
		log.Printf("[ERROR] DeleteCompanyDocumentHandler - failed to delete company document: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "failed to delete company document",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[INFO] DeleteCompanyDocumentHandler - company document deleted successfully")
	c.JSON(http.StatusOK, dto.Success{
		Message: "company document deleted successfully",
	})
}

// DataCompanyProfileHandler godoc
// @Security ApiKeyAuth
// @Summary Get company profile data
// @Description Retrieve the detailed company profile for the authenticated user's company.
// @Tags Company Profile
// @Accept json
// @Produce json
// @Success 200 {object} dto.CompanyProfileResponse "Company profile retrieved successfully"
// @Failure 400 {object} dto.Error "Invalid company ID"
// @Failure 401 {object} dto.Error "Unauthorized - missing or invalid credentials"
// @Failure 404 {object} dto.Error "Company profile not found"
// @Failure 500 {object} dto.Error "Failed to retrieve company profile"
// @Router /api/company-profile/data [get]
func (h *CompanyProfileHandler) DataCompanyProfileHandler(c *gin.Context) {
	companyIDStr := middleware.GetCompanyProfileID(c)

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] DataCompanyProfileHandler - invalid companyID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  err.Error(),
		})
		return
	}

	resp, err := h.CompanyProfileService.DataCompanyProfile(companyID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			log.Printf("[ERROR] DataCompanyProfileHandler - company profile not found: %v", err)
			c.JSON(http.StatusNotFound, dto.Error{
				Message: "company profile not found",
				Detail:  err.Error(),
			})
			return
		}

		log.Printf("[ERROR] DataCompanyProfileHandler - failed to get company profile: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to get company profile",
			Detail:  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}
