package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"

	domainErrors "github.com/burbble/clip-search/internal/domain/errors"
	"github.com/burbble/clip-search/internal/interfaces/http/response"
	authService "github.com/burbble/clip-search/internal/service/auth"
	"github.com/burbble/clip-search/pkg/logger"
)


func AuthMiddleware(authSvc authService.Service, logger logger.Interface) gin.HandlerFunc {
	return func(c *gin.Context) {
		
		token := extractTokenFromHeader(c)
		if token == "" {
			logger.Error(c.Request.Context(), "Missing authorization token")
			response.Error(c, domainErrors.NewUnauthorizedError("Authorization token is required"))
			c.Abort()
			return
		}

		
		userID, err := authSvc.ValidateToken(c.Request.Context(), token)
		if err != nil {
			logger.Error(c.Request.Context(), "Token validation failed",
				zap.String("error", err.Error()),
			)
			response.Error(c, err)
			c.Abort()
			return
		}

		
		c.Set("user_id", userID)
		c.Set("token", token)

		
		c.Next()
	}
}



func OptionalAuthMiddleware(authSvc authService.Service, logger logger.Interface) gin.HandlerFunc {
	return func(c *gin.Context) {
		
		token := extractTokenFromHeader(c)
		if token == "" {
			
			c.Next()
			return
		}

		
		userID, err := authSvc.ValidateToken(c.Request.Context(), token)
		if err != nil {
			
			logger.Warn(c.Request.Context(), "Invalid token in optional auth",
				zap.String("error", err.Error()),
			)
			c.Next()
			return
		}

		
		c.Set("user_id", userID)
		c.Set("token", token)

		
		c.Next()
	}
}



func RequireRoleMiddleware(authSvc authService.Service, logger logger.Interface, allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		
		userID, exists := c.Get("user_id")
		if !exists {
			logger.Error(c.Request.Context(), "User ID not found in context - AuthMiddleware must be used before RequireRoleMiddleware")
			response.Error(c, domainErrors.NewUnauthorizedError("User not authenticated"))
			c.Abort()
			return
		}

		userUUID, ok := userID.(uuid.UUID)
		if !ok {
			logger.Error(c.Request.Context(), "Invalid user ID type in context")
			response.Error(c, domainErrors.NewInternalError("Internal server error"))
			c.Abort()
			return
		}

		
		token, exists := c.Get("token")
		if !exists {
			logger.Error(c.Request.Context(), "Token not found in context")
			response.Error(c, domainErrors.NewUnauthorizedError("Token not found"))
			c.Abort()
			return
		}

		tokenStr, ok := token.(string)
		if !ok {
			logger.Error(c.Request.Context(), "Invalid token type in context")
			response.Error(c, domainErrors.NewInternalError("Internal server error"))
			c.Abort()
			return
		}

		user, err := authSvc.GetProfile(c.Request.Context(), tokenStr)
		if err != nil {
			logger.Error(c.Request.Context(), "Failed to get user profile for role check",
				zap.String("user_id", userUUID.String()),
				zap.String("error", err.Error()),
			)
			response.Error(c, err)
			c.Abort()
			return
		}

		
		userRole := string(user.Role)
		hasRole := false
		for _, allowedRole := range allowedRoles {
			if userRole == allowedRole {
				hasRole = true
				break
			}
		}

		if !hasRole {
			logger.Error(c.Request.Context(), "User does not have required role",
				zap.String("user_id", userUUID.String()),
				zap.String("user_role", userRole),
				zap.Strings("allowed_roles", allowedRoles),
			)
			response.Error(c, domainErrors.NewForbiddenError("Insufficient permissions"))
			c.Abort()
			return
		}

		
		c.Set("user", user)

		
		c.Next()
	}
}


func AdminOnlyMiddleware(authSvc authService.Service, logger logger.Interface) gin.HandlerFunc {
	return RequireRoleMiddleware(authSvc, logger, "admin")
}


func ModeratorOrAdminMiddleware(authSvc authService.Service, logger logger.Interface) gin.HandlerFunc {
	return RequireRoleMiddleware(authSvc, logger, "admin", "moderator")
}


func extractTokenFromHeader(c *gin.Context) string {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		return ""
	}

	
	const bearerPrefix = "Bearer "
	if len(authHeader) <= len(bearerPrefix) || !strings.HasPrefix(authHeader, bearerPrefix) {
		return ""
	}

	return authHeader[len(bearerPrefix):]
}




func GetUserID(c *gin.Context) (uuid.UUID, bool) {
	userID, exists := c.Get("user_id")
	if !exists {
		return uuid.Nil, false
	}

	userUUID, ok := userID.(uuid.UUID)
	return userUUID, ok
}


func GetToken(c *gin.Context) (string, bool) {
	token, exists := c.Get("token")
	if !exists {
		return "", false
	}

	tokenStr, ok := token.(string)
	return tokenStr, ok
}


func IsAuthenticated(c *gin.Context) bool {
	_, exists := c.Get("user_id")
	return exists
}
