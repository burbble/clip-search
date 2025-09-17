package errors

import (
	"errors"
)


var (
	
	ErrUserNotFound       = errors.New("user not found")
	ErrUserAlreadyExists  = errors.New("user already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserNotActive      = errors.New("user account is not active")
	ErrUserNotVerified    = errors.New("user account is not verified")
	ErrInvalidUserRole    = errors.New("invalid user role")

	
	ErrVideoNotFound      = errors.New("video not found")
	ErrVideoNotPublished  = errors.New("video is not published")
	ErrVideoDeleted       = errors.New("video has been deleted")
	ErrVideoNotApproved   = errors.New("video is not approved")
	ErrInvalidVideoStatus = errors.New("invalid video status")
	ErrVideoAccessDenied  = errors.New("access to video denied")

	
	ErrCategoryNotFound    = errors.New("category not found")
	ErrCategoryNotActive   = errors.New("category is not active")
	ErrInvalidCategorySlug = errors.New("invalid category slug")

	
	ErrSessionNotFound     = errors.New("session not found")
	ErrSessionExpired      = errors.New("session has expired")
	ErrSessionNotActive    = errors.New("session is not active")
	ErrInvalidSessionToken = errors.New("invalid session token")

	
	ErrEventNotFound         = errors.New("event not found")
	ErrDuplicateEvent        = errors.New("duplicate event")
	ErrInvalidEventType      = errors.New("invalid event type")
	ErrEventProcessingFailed = errors.New("event processing failed")

	
	ErrEmptySearchQuery    = errors.New("search query cannot be empty")
	ErrInvalidSearchParams = errors.New("invalid search parameters")
	ErrSearchTimeout       = errors.New("search request timeout")

	
	ErrUnauthorized     = errors.New("unauthorized")
	ErrTokenExpired     = errors.New("token has expired")
	ErrTokenInvalid     = errors.New("token is invalid")
	ErrPermissionDenied = errors.New("permission denied")

	
	ErrInvalidInput         = errors.New("invalid input")
	ErrRequiredFieldMissing = errors.New("required field is missing")
	ErrInvalidEmailFormat   = errors.New("invalid email format")
	ErrPasswordTooWeak      = errors.New("password is too weak")
	ErrInvalidUUID          = errors.New("invalid UUID format")

	
	ErrDatabaseConnection   = errors.New("database connection error")
	ErrCacheConnection      = errors.New("cache connection error")
	ErrExternalServiceError = errors.New("external service error")
	ErrConfigurationError   = errors.New("configuration error")

	
	ErrRateLimitExceeded = errors.New("rate limit exceeded")
	ErrTooManyRequests   = errors.New("too many requests")
)


func NewValidationError(message string) *DomainError {
	return NewError(400, "VALIDATION_ERROR", message)
}

func NewNotFoundError(resource, id string) *DomainError {
	return NewError(404, "NOT_FOUND", resource+" with id '"+id+"' not found")
}

func NewUnauthorizedError(message string) *DomainError {
	return NewError(401, "UNAUTHORIZED", message)
}

func NewForbiddenError(message string) *DomainError {
	return NewError(403, "FORBIDDEN", message)
}

func NewConflictError(message string) *DomainError {
	return NewError(409, "CONFLICT", message)
}

func NewInternalError(message string) *DomainError {
	return NewError(500, "INTERNAL_ERROR", message)
}

func NewServiceUnavailableError(message string) *DomainError {
	return NewError(503, "SERVICE_UNAVAILABLE", message)
}


func IsNotFoundError(err error) bool {
	var domainErr *DomainError
	if errors.As(err, &domainErr) {
		return domainErr.Status == 404
	}

	return errors.Is(err, ErrUserNotFound) ||
		errors.Is(err, ErrVideoNotFound) ||
		errors.Is(err, ErrCategoryNotFound) ||
		errors.Is(err, ErrSessionNotFound) ||
		errors.Is(err, ErrEventNotFound)
}

func IsValidationError(err error) bool {
	var domainErr *DomainError
	if errors.As(err, &domainErr) {
		return domainErr.Status == 400
	}

	return errors.Is(err, ErrInvalidInput) ||
		errors.Is(err, ErrRequiredFieldMissing) ||
		errors.Is(err, ErrInvalidEmailFormat) ||
		errors.Is(err, ErrPasswordTooWeak) ||
		errors.Is(err, ErrInvalidUUID)
}

func IsUnauthorizedError(err error) bool {
	var domainErr *DomainError
	if errors.As(err, &domainErr) {
		return domainErr.Status == 401
	}

	return errors.Is(err, ErrUnauthorized) ||
		errors.Is(err, ErrTokenExpired) ||
		errors.Is(err, ErrTokenInvalid) ||
		errors.Is(err, ErrInvalidCredentials)
}

func IsForbiddenError(err error) bool {
	var domainErr *DomainError
	if errors.As(err, &domainErr) {
		return domainErr.Status == 403
	}

	return errors.Is(err, ErrPermissionDenied) ||
		errors.Is(err, ErrVideoAccessDenied)
}

func IsConflictError(err error) bool {
	var domainErr *DomainError
	if errors.As(err, &domainErr) {
		return domainErr.Status == 409
	}

	return errors.Is(err, ErrUserAlreadyExists) ||
		errors.Is(err, ErrDuplicateEvent)
}
