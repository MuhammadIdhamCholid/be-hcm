package handlers

import (
	"hcmosi-backend/internal/dto"
	"hcmosi-backend/internal/middleware"
	"hcmosi-backend/internal/services/company"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type CompanyHandler struct {
	CompanyService services.CompanyServiceInterface
}

func NewCompanyHandler(companyService services.CompanyServiceInterface) *CompanyHandler {
	return &CompanyHandler{CompanyService: companyService}
}

// GetCompanyProfileHandler godoc
// @Summary Get company profile
// @Description Mengambil detail profil company berdasarkan company_id dari JWT token
// @Tags Company Profile
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.CompanyProfileResponse
// @Failure 400 {object} dto.CompanyError
// @Failure 401 {object} dto.CompanyError
// @Failure 404 {object} dto.CompanyError
// @Router /api/company/profile [get]
func (h *CompanyHandler) GetCompanyProfileHandler(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	if companyIDStr == "" {
		c.JSON(http.StatusUnauthorized, dto.CompanyError{
			Error:  "unauthorized",
			Detail: "companyID not found in token",
		})
		return
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.CompanyError{
			Error:  "invalid_id",
			Detail: "companyID is not valid UUID",
		})
		return
	}

	resp, err := h.CompanyService.GetCompanyProfile(companyID)
	if err != nil {
		c.JSON(http.StatusNotFound, dto.CompanyError{
			Error:  "not_found",
			Detail: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// UpdateCompanyHandler godoc
// @Summary      Update company data
// @Description  Update the details of a company. Requires a valid JWT containing userID and companyID.
// @Tags         Company Profile
// @Accept       json
// @Produce      json
// @Param        body  body      dto.UpdateCompanyProfileRequest  true  "Update Company Request"
// @Success      200   {object}  dto.CompanyProfileResponse
// @Failure      400   {object}  dto.CompanyError  "Invalid request payload or invalid UUID"
// @Failure      401   {object}  dto.CompanyError  "Missing or invalid JWT token"
// @Failure      500   {object}  dto.CompanyError  "Internal server error"
// @Router       /api/company/{id} [put]
// @Security     ApiKeyAuth
func (h *CompanyHandler) UpdateCompanyHandler(c *gin.Context) {
	var req dto.UpdateCompanyProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.CompanyError{
			Error:  "invalid request payload",
			Detail: err.Error(),
		})
		return
	}

	userIDStr := middleware.GetUserID(c)
	companyIDStr := middleware.GetCompanyID(c)

	if userIDStr == "" || companyIDStr == "" {
		c.JSON(http.StatusUnauthorized, dto.CompanyError{
			Error:  "unauthorized",
			Detail: "missing user or company ID in token",
		})
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.CompanyError{
			Error: "invalid userId in token",
			Detail: err.Error(),
		})
		return
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.CompanyError{
			Error: "invalid companyId in token",
			Detail: err.Error(),
		})
		return
	}

	resp, err := h.CompanyService.UpdateCompany(userID, companyID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.CompanyError{
			Error:  "failed to update company",
			Detail: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// UpdateCompanyLocationHandler godoc
// @Summary      Update company location
// @Description  Update company office location (address, latitude, longitude, radius). If latitude/longitude not provided, will resolve via OSM.
// @Tags         Company Profile
// @Accept       json
// @Produce      json
// @Param        body  body      dto.UpdateCompanyLocationRequest  true  "Update Company Location Request"
// @Success      200   {object}  dto.UpdateCompanyLocationResponse
// @Failure      400   {object}  dto.CompanyError  "Invalid request payload or invalid UUID"
// @Failure      401   {object}  dto.CompanyError  "Missing or invalid JWT token"
// @Failure      404   {object}  dto.CompanyError  "Company not found"
// @Failure      500   {object}  dto.CompanyError  "Internal server error"
// @Router       /api/company/location [put]
// @Security     ApiKeyAuth
func (h *CompanyHandler) UpdateCompanyLocationHandler(c *gin.Context) {
	var req dto.UpdateCompanyLocationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.CompanyError{
			Error:  "invalid request payload",
			Detail: err.Error(),
		})
		return
	}

	userIDStr := middleware.GetUserID(c)
	companyIDStr := middleware.GetCompanyID(c)

	if userIDStr == "" || companyIDStr == "" {
		c.JSON(http.StatusUnauthorized, dto.CompanyError{
			Error:  "unauthorized",
			Detail: "missing user or company ID in token",
		})
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.CompanyError{
			Error:  "invalid userId in token",
			Detail: err.Error(),
		})
		return
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.CompanyError{
			Error:  "invalid companyId in token",
			Detail: err.Error(),
		})
		return
	}

	ctx := c.Request.Context()
	resp, err := h.CompanyService.UpdateCompanyLocation(ctx, userID, companyID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.CompanyError{
			Error:  "failed to update company location",
			Detail: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}
