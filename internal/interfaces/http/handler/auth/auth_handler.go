package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"

	domainErrors "github.com/burbble/clip-search/internal/domain/errors"
	"github.com/burbble/clip-search/internal/interfaces/http/response"
	authService "github.com/burbble/clip-search/internal/service/auth"
	"github.com/burbble/clip-search/pkg/logger"
)

type Handler struct {
	authService authService.Service
	validator   *validator.Validate
	logger      logger.Interface
}

func NewAuthHandler(
	authService authService.Service,
	validator *validator.Validate,
	logger logger.Interface,
) *Handler {
	return &Handler{
		authService: authService,
		validator:   validator,
		logger:      logger,
	}
}

// @Summary Register a new user
// @Description Create a new user account
// @Tags auth
// @Accept json
// @Produce json
// @Param request body RegisterRequest true "Registration data"
// @Success 201 {object} AuthResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 409 {object} response.ErrorResponse
// @Router /auth/register [post]
func (h *Handler) Register(c *gin.Context) {
	var req RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error(c.Request.Context(), "Failed to bind register request",
			zap.String("error", err.Error()),
		)
		response.Error(c, domainErrors.NewValidationError("Invalid request format"))
		return
	}

	if err := h.validator.Struct(&req); err != nil {
		h.logger.Error(c.Request.Context(), "Register request validation failed",
			zap.String("error", err.Error()),
		)
		response.Error(c, err)
		return
	}

	user, token, err := h.authService.Register(c.Request.Context(), req.Email, req.Password, req.Username, req.FullName)
	if err != nil {
		h.logger.Error(c.Request.Context(), "Registration failed",
			zap.String("error", err.Error()),
		)
		response.Error(c, err)
		return
	}

	authResp := ToAuthResponse(user, token)
	c.JSON(http.StatusCreated, response.Response{Data: authResp})
}

// @Summary Login user
// @Description Authenticate user and return token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Login credentials"
// @Success 200 {object} AuthResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Router /auth/login [post]
func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error(c.Request.Context(), "Failed to bind login request",
			zap.String("error", err.Error()),
		)
		response.Error(c, domainErrors.NewValidationError("Invalid request format"))
		return
	}

	if err := h.validator.Struct(&req); err != nil {
		h.logger.Error(c.Request.Context(), "Login request validation failed",
			zap.String("error", err.Error()),
		)
		response.Error(c, err)
		return
	}

	user, token, err := h.authService.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		h.logger.Error(c.Request.Context(), "Login failed",
			zap.String("error", err.Error()),
		)
		response.Error(c, err)
		return
	}

	authResp := ToAuthResponse(user, token)
	response.Success(c, authResp)
}

// @Summary Get user profile
// @Description Get current user profile information
// @Tags auth
// @Produce json
// @Security Bearer
// @Success 200 {object} UserResponse
// @Failure 401 {object} response.ErrorResponse
// @Router /auth/profile [get]
func (h *Handler) GetProfile(c *gin.Context) {

	token := extractTokenFromHeader(c)
	if token == "" {
		response.Error(c, domainErrors.NewUnauthorizedError("Authorization token is required"))
		return
	}

	user, err := h.authService.GetProfile(c.Request.Context(), token)
	if err != nil {
		h.logger.Error(c.Request.Context(), "Get profile failed",
			zap.String("error", err.Error()),
		)
		response.Error(c, err)
		return
	}

	userResp := ToUserResponse(user)
	response.Success(c, userResp)
}

func extractTokenFromHeader(c *gin.Context) string {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		return ""
	}

	const bearerPrefix = "Bearer "
	if len(authHeader) <= len(bearerPrefix) || authHeader[:len(bearerPrefix)] != bearerPrefix {
		return ""
	}

	return authHeader[len(bearerPrefix):]
}
