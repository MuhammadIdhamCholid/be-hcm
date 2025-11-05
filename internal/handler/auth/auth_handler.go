package handlers

import (
	"net/http"
	"strings"

	"hcmosi-backend/internal/dto"
	"hcmosi-backend/internal/services/auth"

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

// OAuthLoginHandler handles OAuth login using Firebase ID token
// @Summary OAuth Login
// @Description Authenticates a user using a Firebase ID token and returns user details and access token
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body dto.OAuthLoginRequest true "OAuth login request containing Firebase ID token"
// @Success 200 {object} dto.OAuthLoginResponse "Successful login response with user details and access token"
// @Failure 400 {object} dto.OAuthLoginError "Invalid request payload example({"error":"invalid request","detail":"invalid request payload"})"
// @Failure 401 {object} dto.OAuthLoginError "Invalid Firebase token example({"error":"invalid firebase token","detail":"invalid firebase token"})"
// @Failure 500 {object} dto.OAuthLoginError "Internal server error example({"error":"internal server error","detail":"internal server error"})"
// @Router /api/oauth [post]
func (h *AuthHandler) OAuthLoginHandler(c *gin.Context) {
	var req dto.OAuthLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.OAuthLoginError{
			Error:  "invalid request",
			Detail: err.Error(),
		})
		return
	}

	token, err := h.AuthService.VerifyFirebaseIDToken(req.IDToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, dto.OAuthLoginError{
			Error:  "invalid firebase token",
			Detail: err.Error(),
		})
		return
	}

	resp, err := h.AuthService.HandleOAuthLogin(token, h.Enforcer)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.OAuthLoginError{
			Error:  "internal server error",
			Detail: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// LoginManualHandler handles manual login with credentials
// @Summary Manual Login
// @Description Authenticates a user using manual login credentials (email/username and password)
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "Manual login request containing user credentials"
// @Success 200 {object} dto.LoginResponse "Successful login response with user details"
// @Failure 400 {object} dto.LoginError "Invalid request payload example({"error":"invalid request","detail":"invalid request payload"})"
// @Failure 401 {object} dto.LoginError "Unauthorized due to invalid credentials example({"error":"unauthorized","detail":"invalid credentials"})"
// @Failure 500 {object} dto.LoginError "Internal server error example({"error":"internal server error","detail":"internal server error"})"
// @Router /api/login [post]
func (h *AuthHandler) LoginManualHandler(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.LoginError{
			Error:  "invalid request",
			Detail: err.Error(),
		})
		return
	}

	resp, err := h.AuthService.LoginManual(req)
	if err != nil {
		// kalau "invalid email or password" → unauthorized
		if strings.Contains(err.Error(), "invalid") {
			c.JSON(http.StatusUnauthorized, dto.LoginError{
				Error:  "unauthorized",
				Detail: err.Error(),
			})
			return
		}
		// lainnya dianggap server error
		c.JSON(http.StatusInternalServerError, dto.LoginError{
			Error:  "internal server error",
			Detail: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// VerifyOTPHandler godoc
// @Summary      Verify OTP for user login
// @Description  Verify the OTP sent to user's email and generate access token if valid
// @Tags         OTP
// @Accept       json
// @Produce      json
// @Param        body  body      dto.VerifyOTPRequest  true  "Verify OTP Request"
// @Success      200   {object}  dto.VerifyOTPResponse
// @Failure      400   {object}  dto.OTPError           "Invalid request"
// @Failure      401   {object}  dto.OTPError           "Unauthorized / invalid OTP"
// @Router       /api/verify-otp/{id} [post]
func (h *AuthHandler) VerifyOTPHandler(c *gin.Context) {
	// ambil user_id dari param
	userIDParam := c.Param("user_id")
	userID, err := uuid.Parse(userIDParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.OTPError{
			Error:  "invalid user_id",
			Detail: err.Error(),
		})
		return
	}

	// bind body (OTP)
	var req dto.VerifyOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.OTPError{
			Error:  "invalid request",
			Detail: err.Error(),
		})
		return
	}

	// call service
	resp, err := h.AuthService.VerifyOTP(userID, req.OTP)
	if err != nil {
		c.JSON(http.StatusUnauthorized, dto.OTPError{
			Error:  "unauthorized",
			Detail: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// ResendOTPHandler godoc
// @Summary      Resend OTP to user's email
// @Description  Send a new OTP code to the user's email for login verification
// @Tags         OTP
// @Accept       json
// @Produce      json
// @Success      200   {object}  dto.SendOTPResponse
// @Failure      400   {object}  dto.OTPError           "Invalid request"
// @Failure      500   {object}  dto.OTPError           "Failed to send OTP"
// @Router       /api/resend-otp/{id} [post]
func (h *AuthHandler) ResendOTPHandler(c *gin.Context) {
	// ambil user_id dari path param
	userIDParam := c.Param("user_id")
	userID, err := uuid.Parse(userIDParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.OTPError{
			Error:  "invalid user_id",
			Detail: err.Error(),
		})
		return
	}

	// call service
	resp, err := h.AuthService.ResendOTP(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.OTPError{
			Error:  "failed to resend otp",
			Detail: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// LogoutHandler handles user logout
// @Summary User Logout
// @Description Invalidates the provided Bearer token to log out the user
// @Tags Authentication
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer token in the format 'Bearer <token>'"
// @Success 200 {object} dto.LogoutResponse "Successful logout response"
// @Failure 400 {object} dto.LogoutError "Invalid request or malformed Authorization header example({"error":"error","detail":"detail"})"
// @Failure 401 {object} dto.LogoutError "Unauthorized due to missing or invalid Authorization header example({"error":"error","detail":"detail"})"
// @Failure 500 {object} dto.LogoutError "Internal server error example({"error":"error","detail":"detail"})"
// @Router /api/logout [post]
// @Security ApiKeyAuth
func (h *AuthHandler) LogoutHandler(c *gin.Context) {
    authHeader := c.GetHeader("Authorization")
    if authHeader == "" {
        c.JSON(http.StatusUnauthorized, dto.LogoutError{
            Error:  "unauthorized",
            Detail: "authorization header is missing",
        })
        return
    }

    tokenParts := strings.SplitN(authHeader, " ", 2)
    if len(tokenParts) != 2 || strings.ToLower(tokenParts[0]) != "bearer" {
        c.JSON(http.StatusUnauthorized, dto.LogoutError{
            Error:  "unauthorized",
            Detail: "invalid authorization header format",
        })
        return
    }

    tokenStr := tokenParts[1]

    if err := h.AuthService.Logout(tokenStr); err != nil {
        c.JSON(http.StatusInternalServerError, dto.LogoutError{
            Error:  "logout_failed",
            Detail: err.Error(),
        })
        return
    }

    c.JSON(http.StatusOK, dto.LogoutResponse{
        Message: "logout successful",
    })
}
