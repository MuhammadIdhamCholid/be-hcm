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
// @ID UpdateCompanyPictureHandler
// @Summary Update Company Profile Picture
// @Description Update or replace the company's profile picture (JPG, JPEG, or PNG). Requires authentication.
// @Tags Company-Profile
// @Security BearerToken
// @Accept multipart/form-data
// @Produce json
// @Param picture formData file true "Company profile picture file (PNG, JPG, JPEG)"
// @Success 200 {object} dto.CompanyProfileResponse "Company picture updated successfully"
// @Failure 400 {object} dto.Error "Invalid request parameters or file"
// @Failure 401 {object} dto.Error "Unauthorized - missing or invalid credentials"
// @Failure 404 {object} dto.Error "Company not found"
// @Failure 500 {object} dto.Error "Failed to update company picture"
// @Router /api/company-profile/update/picture [put]
func (h *CompanyProfileHandler) UpdateCompanyPictureHandler(c *gin.Context) {
	// --- Extract Context Values ---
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

	file, err := c.FormFile("picture")
	if err != nil {
		log.Printf("[ERROR] UpdateCompanyPictureHandler - missing or invalid file: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "picture file is required (PNG, JPG, JPEG)",
			Detail:  err.Error(),
		})
		return
	}

	if !strings.HasSuffix(strings.ToLower(file.Filename), ".png") &&
		!strings.HasSuffix(strings.ToLower(file.Filename), ".jpg") &&
		!strings.HasSuffix(strings.ToLower(file.Filename), ".jpeg") {
		log.Printf("[WARN] UpdateCompanyPictureHandler - invalid file type: %s", file.Filename)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid file type, only PNG, JPG, and JPEG are allowed",
			Detail:  file.Filename,
		})
		return
	}

	req := &dto.CompanyPictureUpdate{
		Picture: file,
	}

	resp, err := h.CompanyProfileService.UpdateCompanyPicture(userID, employeeID, companyID, req, ipAddress)
	if err != nil {
		switch {
		case strings.Contains(strings.ToLower(err.Error()), "not found"):
			log.Printf("[WARN] UpdateCompanyPictureHandler - company not found: %v", err)
			c.JSON(http.StatusNotFound, dto.Error{
				Message: "company not found",
				Detail:  err.Error(),
			})
		default:
			log.Printf("[ERROR] UpdateCompanyPictureHandler - failed to update company picture: %v", err)
			c.JSON(http.StatusInternalServerError, dto.Error{
				Message: "failed to update company picture",
				Detail:  err.Error(),
			})
		}
		return
	}

	log.Printf("[INFO] UpdateCompanyPictureHandler - company picture updated successfully | companyID: %s", companyID)
	c.JSON(http.StatusOK, resp)
}

// UpdateCompanyInformationHandler godoc
// @ID UpdateCompanyInformationHandler
// @Summary Update Company Information
// @Description Update general company information such as name, address, contact details, and business details.
// @Tags Company-Profile
// @Security BearerToken
// @Accept json
// @Produce json
// @Param request body dto.CompanyInformationUpdate true "Company information update payload"
// @Success 200 {object} dto.CompanyProfileResponse "Company information updated successfully"
// @Failure 400 {object} dto.Error "Invalid request body or parameters"
// @Failure 401 {object} dto.Error "Unauthorized - missing or invalid credentials"
// @Failure 404 {object} dto.Error "Company not found"
// @Failure 500 {object} dto.Error "Failed to update company information"
// @Router /api/company-profile/update/information [put]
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
		log.Printf("[ERROR] UpdateCompanyInformationHandler - invalid request payload: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request payload",
			Detail:  err.Error(),
		})
		return
	}

	resp, err := h.CompanyProfileService.UpdateCompanyInformation(userID, employeeID, companyID, &req, ipAddress)
	if err != nil {
		switch {
		case strings.Contains(strings.ToLower(err.Error()), "not found"):
			log.Printf("[WARN] UpdateCompanyInformationHandler - company not found: %v", err)
			c.JSON(http.StatusNotFound, dto.Error{
				Message: "company not found",
				Detail:  err.Error(),
			})
		default:
			log.Printf("[ERROR] UpdateCompanyInformationHandler - failed to update company information: %v", err)
			c.JSON(http.StatusInternalServerError, dto.Error{
				Message: "failed to update company information",
				Detail:  err.Error(),
			})
		}
		return
	}

	log.Printf("[INFO] UpdateCompanyInformationHandler - company information updated successfully | companyID: %s", companyID)
	c.JSON(http.StatusOK, resp)
}

// UpdateOwnerInformationHandler godoc
// @ID UpdateOwnerInformationHandler
// @Summary Update Company Owner Information
// @Description Update the owner or founder details of the authenticated company, including name, email, and contact information.
// @Tags Company-Profile
// @Security BearerToken
// @Accept json
// @Produce json
// @Param request body dto.OwnerInformationUpdate true "Owner information update payload"
// @Success 200 {object} dto.CompanyProfileResponse "Owner information updated successfully"
// @Failure 400 {object} dto.Error "Invalid request body or parameters"
// @Failure 401 {object} dto.Error "Unauthorized - missing or invalid credentials"
// @Failure 404 {object} dto.Error "Company or owner not found"
// @Failure 500 {object} dto.Error "Failed to update owner information"
// @Router /api/company-profile/update/owner [put]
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
			Message: "invalid request payload",
			Detail:  err.Error(),
		})
		return
	}

	resp, err := h.CompanyProfileService.UpdateOwnerInformation(userID, employeeID, companyID, &req, ipAddress)
	if err != nil {
		switch {
		case strings.Contains(strings.ToLower(err.Error()), "not found"):
			log.Printf("[WARN] UpdateOwnerInformationHandler - company or owner not found: %v", err)
			c.JSON(http.StatusNotFound, dto.Error{
				Message: "company or owner not found",
				Detail:  err.Error(),
			})
		default:
			log.Printf("[ERROR] UpdateOwnerInformationHandler - failed to update owner information: %v", err)
			c.JSON(http.StatusInternalServerError, dto.Error{
				Message: "failed to update owner information",
				Detail:  err.Error(),
			})
		}
		return
	}

	log.Printf("[INFO] UpdateOwnerInformationHandler - owner information updated successfully for companyID: %s", companyID)
	c.JSON(http.StatusOK, resp)
}

// DataFilesCompanyHandler godoc
// @ID DataFilesCompanyHandler
// @Summary Get All Company Documents
// @Description Retrieve all uploaded documents for the authenticated company.
// @Tags Company-Profile
// @Security BearerToken
// @Accept json
// @Produce json
// @Success 200 {object} dto.FileDocumentData "List of company documents retrieved successfully"
// @Failure 400 {object} dto.Error "Invalid or missing company ID"
// @Failure 401 {object} dto.Error "Unauthorized - missing or invalid credentials"
// @Failure 404 {object} dto.Error "No documents found for the company"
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
		switch {
		case strings.Contains(strings.ToLower(err.Error()), "not found"):
			log.Printf("[WARN] DataFilesCompanyHandler - no documents found for companyID: %s", companyID)
			c.JSON(http.StatusNotFound, dto.Error{
				Message: "no documents found",
				Detail:  err.Error(),
			})
		default:
			log.Printf("[ERROR] DataFilesCompanyHandler - failed to fetch company documents: %v", err)
			c.JSON(http.StatusInternalServerError, dto.Error{
				Message: "failed to fetch company documents",
				Detail:  err.Error(),
			})
		}
		return
	}

	log.Printf("[INFO] DataFilesCompanyHandler - successfully retrieved documents for companyID: %s", companyID)

	c.JSON(http.StatusOK, resp)
}

// UploadCompanyDocumentHandler godoc
// @ID UploadCompanyDocumentHandler
// @Summary Upload a Company Document
// @Description Upload a new document (PDF, image, etc.) for the authenticated company profile.
// @Tags Company-Profile
// @Security BearerToken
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
			Message: "invalid company ID",
			Detail:  err.Error(),
		})
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		log.Printf("[ERROR] UploadCompanyDocumentHandler - missing or invalid file: %v", err)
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

	userIDStr := middleware.GetUserID(c)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] UploadCompanyDocumentHandler - invalid userID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  err.Error(),
		})
		return
	}

	employeeIDStr := middleware.GetEmployeeID(c)
	employeeID, err := uuid.Parse(employeeIDStr)
	if err != nil {
		log.Printf("[ERROR] UploadCompanyDocumentHandler - invalid employeeID: %v", err)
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

	req := &dto.FileDocument{
		FileName: fileName,
		File:     file,
	}

	resp, err := h.CompanyProfileService.UploadCompanyDocument(userID, employeeID, companyID, req, ipAddress)
	if err != nil {
		switch {
		case strings.Contains(strings.ToLower(err.Error()), "not found"):
			log.Printf("[WARN] UploadCompanyDocumentHandler - company not found | companyID: %s", companyID)
			c.JSON(http.StatusNotFound, dto.Error{
				Message: "company not found",
				Detail:  err.Error(),
			})
		case strings.Contains(strings.ToLower(err.Error()), "unauthorized"):
			log.Printf("[WARN] UploadCompanyDocumentHandler - unauthorized upload attempt | userID: %s", userID)
			c.JSON(http.StatusUnauthorized, dto.Error{
				Message: "unauthorized",
				Detail:  "you are not allowed to upload documents for this company",
			})
		default:
			log.Printf("[ERROR] UploadCompanyDocumentHandler - internal error | companyID: %s | Reason: %v", companyID, err)
			c.JSON(http.StatusInternalServerError, dto.Error{
				Message: "failed to upload company document",
				Detail:  "internal server error while uploading document",
			})
		}
		return
	}

	log.Printf("[INFO] UploadCompanyDocumentHandler - document uploaded successfully | companyID: %s | userID: %s | IP: %s | fileName: %s",
		companyID, userID, ipAddress, fileName)

	c.JSON(http.StatusOK, resp)
}

// DeleteCompanyDocumentHandler godoc
// @ID DeleteCompanyDocumentHandler
// @Summary Delete a Company Document
// @Description Remove an existing company document by its file ID.
// @Tags Company-Profile
// @Security BearerToken
// @Accept json
// @Produce json
// @Param file_id path string true "File ID (UUID)"
// @Success 200 {object} dto.Success "Company document deleted successfully"
// @Failure 400 {object} dto.Error "Invalid request parameters (company ID, user ID, employee ID, or file ID)"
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
		log.Printf("[ERROR] DeleteCompanyDocumentHandler - invalid companyID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  err.Error(),
		})
		return
	}

	fileID, err := uuid.Parse(fileIDParam)
	if err != nil {
		log.Printf("[ERROR] DeleteCompanyDocumentHandler - invalid fileID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid file ID",
			Detail:  err.Error(),
		})
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] DeleteCompanyDocumentHandler - invalid userID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  err.Error(),
		})
		return
	}

	employeeID, err := uuid.Parse(employeeIDStr)
	if err != nil {
		log.Printf("[ERROR] DeleteCompanyDocumentHandler - invalid employeeID: %v", err)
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
		switch {
		case strings.Contains(strings.ToLower(err.Error()), "not found"):
			log.Printf("[WARN] DeleteCompanyDocumentHandler - document not found | fileID: %s", fileID)
			c.JSON(http.StatusNotFound, dto.Error{
				Message: "document not found",
				Detail:  err.Error(),
			})
		case strings.Contains(strings.ToLower(err.Error()), "unauthorized"):
			log.Printf("[WARN] DeleteCompanyDocumentHandler - unauthorized attempt | userID: %s | IP: %s", userID, ipAddress)
			c.JSON(http.StatusUnauthorized, dto.Error{
				Message: "unauthorized",
				Detail:  "you are not allowed to delete this document",
			})
		default:
			log.Printf("[ERROR] DeleteCompanyDocumentHandler - failed to delete document | fileID: %s | Reason: %v", fileID, err)
			c.JSON(http.StatusInternalServerError, dto.Error{
				Message: "failed to delete company document",
				Detail:  "internal server error while deleting document",
			})
		}
		return
	}

	log.Printf("[INFO] DeleteCompanyDocumentHandler - document deleted successfully | fileID: %s | userID: %s | IP: %s",
		fileID, userID, ipAddress)

	c.JSON(http.StatusOK, dto.Success{
		Message: "company document deleted successfully",
	})
}

// DataCompanyProfileHandler godoc
// @ID DataCompanyProfileHandler
// @Summary Get Company Profile Data
// @Description Retrieve detailed company profile information for the authenticated user's company.
// @Tags Company-Profile
// @Security BearerToken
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
	if companyIDStr == "" {
		log.Printf("[WARN] DataCompanyProfileHandler - missing companyProfileID in context")
		c.JSON(http.StatusUnauthorized, dto.Error{
			Message: "unauthorized",
			Detail:  "missing or invalid company profile ID",
		})
		return
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] DataCompanyProfileHandler - invalid companyProfileID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID format",
			Detail:  err.Error(),
		})
		return
	}

	resp, err := h.CompanyProfileService.DataCompanyProfile(companyID)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "not found") {
			log.Printf("[WARN] DataCompanyProfileHandler - company profile not found | ID: %s", companyID)
			c.JSON(http.StatusNotFound, dto.Error{
				Message: "company profile not found",
				Detail:  err.Error(),
			})
			return
		}

		log.Printf("[ERROR] DataCompanyProfileHandler - failed to retrieve company profile | ID: %s | Reason: %v",
			companyID, err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to retrieve company profile",
			Detail:  "an unexpected error occurred while processing your request",
		})
		return
	}

	log.Printf("[INFO] DataCompanyProfileHandler - company profile retrieved successfully | ID: %s", companyID)
	c.JSON(http.StatusOK, resp)
}
