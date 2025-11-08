package handlers

import (
	"humadify/internal/dto"
	"humadify/internal/pages/services"
	"humadify/internal/utils"
	"log"
	"net/http"
	"strings"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AuthHandler struct {
	AuthService services.AuthServiceInterface
	Enforcer    *casbin.Enforcer
}

func NewAuthHandler(authService services.AuthServiceInterface, enforcer *casbin.Enforcer) *AuthHandler {
	return &AuthHandler{
		AuthService: authService,
		Enforcer:    enforcer,
	}
}

// OAuthLoginHandler godoc
// @Summary OAuth Login (Firebase)
// @Description Authenticate user via Firebase OAuth token and return access credentials.
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body dto.OAuthLoginRequest true "OAuth Login Request"
// @Success 200 {object} dto.LoginResponse "Successfully authenticated user"
// @Failure 400 {object} dto.Error "Invalid request payload"
// @Failure 401 {object} dto.Error "Invalid or expired Firebase token"
// @Failure 500 {object} dto.Error "Internal server error while processing login"
// @Router /api/oauth [post]
func (h *AuthHandler) OAuthLoginHandler(c *gin.Context) {
	var req dto.OAuthLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] OAuthLoginHandler - invalid request: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request",
			Detail:  err.Error(),
		})
		return
	}

	ipAddress := utils.GetIPAddress(c.Request)
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	token, err := h.AuthService.VerifyFirebaseIDToken(req.Token)
	if err != nil {
		log.Printf("[ERROR] OAuthLoginHandler - invalid firebase token | IP: %s | Reason: %v",
			ipAddress, err)
		c.JSON(http.StatusUnauthorized, dto.Error{
			Message: "invalid firebase token",
			Detail:  err.Error(),
		})
		return
	}

	resp, err := h.AuthService.HandleOAuthLogin(token, h.Enforcer, ipAddress)
	if err != nil {
		log.Printf("[ERROR] OAuthLoginHandler - failed to handle oauth login | UID: %s | IP: %s | Reason: %v",
			token.UID, ipAddress, err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "internal server error",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[INFO] OAuthLoginHandler - user UID: %s logged in via OAuth successfully | IP: %s",
		token.UID, ipAddress)

	c.JSON(http.StatusOK, resp)
}

// LoginManualHandler godoc
// @Summary Manual Login
// @Description Authenticate user manually using email and password.
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "Manual Login Request"
// @Success 200 {object} dto.LoginResponse "Successfully authenticated user"
// @Failure 400 {object} dto.Error "Invalid request payload"
// @Failure 401 {object} dto.Error "Unauthorized, invalid email or password"
// @Failure 500 {object} dto.Error "Internal server error while processing login"
// @Router /api/login [post]

func (h *AuthHandler) LoginManualHandler(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] LoginManualHandler - invalid request: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request",
			Detail:  err.Error(),
		})
		return
	}

	ipAddress := utils.GetIPAddress(c.Request)
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	resp, err := h.AuthService.LoginManual(req, ipAddress)
	if err != nil {
		errMsg := strings.ToLower(err.Error())
		if strings.Contains(errMsg, "invalid") {
			log.Printf("[WARN] LoginManualHandler - unauthorized login attempt | Email: %s | IP: %s | Reason: %v",
				req.Email, ipAddress, err)
			c.JSON(http.StatusUnauthorized, dto.Error{
				Message: "unauthorized",
				Detail:  err.Error(),
			})
			return
		}

		log.Printf("[ERROR] LoginManualHandler - internal server error | Email: %s | IP: %s | Reason: %v",
			req.Email, ipAddress, err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "internal server error",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[INFO] LoginManualHandler - user %s logged in successfully | IP: %s",
		req.Email, ipAddress)

	c.JSON(http.StatusOK, resp)
}

// VerifyOTPHandler godoc
// @Summary Verify OTP
// @Description Verify user account by validating the OTP code sent to their email or phone.
// @Tags Authentication
// @Accept json
// @Produce json
// @Param user_id path string true "User ID (UUID)"
// @Param request body dto.VerifyOTPRequest true "Verify OTP Request"
// @Success 200 {object} dto.VerifyOTPResponse "OTP verified successfully"
// @Failure 400 {object} dto.Error "Invalid user ID or request payload"
// @Failure 401 {object} dto.Error "Unauthorized, invalid or expired OTP"
// @Router /api/verify-otp/{user_id} [post]
func (h *AuthHandler) VerifyOTPHandler(c *gin.Context) {
	param := c.Param("user_id")
	userID, err := uuid.Parse(param)
	if err != nil {
		log.Printf("[ERROR] VerifyOTPHandler - invalid parameter user id: %s, reason: %v", param, err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user_id",
			Detail:  err.Error(),
		})
		return
	}

	ipAddress := utils.GetIPAddress(c.Request)
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	var req dto.VerifyOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] VerifyOTPHandler - invalid request for user_id: %s, reason: %v", userID, err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request",
			Detail:  err.Error(),
		})
		return
	}

	resp, err := h.AuthService.VerifyOTP(userID, req.OTP, ipAddress)
	if err != nil {
		log.Printf("[ERROR] VerifyOTPHandler - OTP verification failed for user_id: %s, otp: %s, ip: %s, reason: %v",
			userID, req.OTP, ipAddress, err)
		c.JSON(http.StatusUnauthorized, dto.Error{
			Message: "unauthorized",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[INFO] VerifyOTPHandler - OTP verified successfully for user_id: %s from IP: %s",
		userID, ipAddress)
	c.JSON(http.StatusOK, resp)
}

// ResendOTPHandler godoc
// @Summary Resend OTP
// @Description Resend the OTP code for user verification (e.g., if the previous code expired or was not received).
// @Tags Authentication
// @Produce json
// @Param user_id path string true "User ID (UUID)"
// @Success 200 {object} dto.ResendOTPResponse "OTP resent successfully"
// @Failure 400 {object} dto.Error "Invalid user_id"
// @Failure 500 {object} dto.Error "Failed to resend OTP"
// @Router /api/resend-otp/{user_id} [post]
func (h *AuthHandler) ResendOTPHandler(c *gin.Context) {
	userIDParam := c.Param("user_id")
	userID, err := uuid.Parse(userIDParam)
	if err != nil {
		log.Printf("[ERROR] ResendOTPHandler - invalid user_id: %s, reason: %v", userIDParam, err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user_id",
			Detail:  err.Error(),
		})
		return
	}

	ipAddress := utils.GetIPAddress(c.Request)
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	resp, err := h.AuthService.ResendOTP(userID, ipAddress)
	if err != nil {
		log.Printf("[ERROR] ResendOTPHandler - failed to resend OTP for user_id: %s, reason: %v", userID, err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to resend otp",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[SUCCESS] ResendOTPHandler - OTP resent for user_id: %s from IP %s", userID, ipAddress)
	c.JSON(http.StatusOK, dto.ResendOTPResponse{
		Message: resp.Message,
	})
}

// LogoutHandler godoc
// @Security ApiKeyAuth
// @Summary Logout user
// @Description Invalidate the user's current session token, effectively logging them out of the system.
// @Tags Authentication
// @Produce json
// @Success 200 {object} dto.Success "Logout successful"
// @Failure 401 {object} dto.Error "Unauthorized, missing or invalid authorization header"
// @Failure 500 {object} dto.Error "Logout failed due to internal server error"
// @Router /api/logout [post]

func (h *AuthHandler) LogoutHandler(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		log.Printf("[ERROR] LogoutHandler - missing authorization header")
		c.JSON(http.StatusUnauthorized, dto.Error{
			Message: "unauthorized",
			Detail:  "authorization header is missing",
		})
		return
	}

	tokenParts := strings.SplitN(authHeader, " ", 2)
	if len(tokenParts) != 2 || strings.ToLower(tokenParts[0]) != "bearer" {
		log.Printf("[ERROR] LogoutHandler - invalid authorization header format: %s", authHeader)
		c.JSON(http.StatusUnauthorized, dto.Error{
			Message: "unauthorized",
			Detail:  "invalid authorization header format",
		})
		return
	}

	tokenStr := tokenParts[1]

	ipAddress := utils.GetIPAddress(c.Request)
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	if err := h.AuthService.Logout(tokenStr, ipAddress); err != nil {
		log.Printf("[ERROR] LogoutHandler - failed to logout, token: %s, reason: %v", tokenStr, err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "logout failed",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[INFO] LogoutHandler - user with token %s logged out successfully from IP %s", tokenStr, ipAddress)

	c.JSON(http.StatusOK, dto.Success{
		Message: "logout successful",
	})
}
