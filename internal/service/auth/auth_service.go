package auth

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"

	"github.com/burbble/clip-search/internal/domain/entity"
	domainErrors "github.com/burbble/clip-search/internal/domain/errors"
	userRepo "github.com/burbble/clip-search/internal/infrastructure/repository/user"
	"github.com/burbble/clip-search/pkg/jwt"
	"github.com/burbble/clip-search/pkg/logger"
)

type authService struct {
	userRepo userRepo.Repository
	jwt      jwt.Interface
	logger   logger.Interface
}


func NewAuthService(
	userRepo userRepo.Repository,
	jwt jwt.Interface,
	logger logger.Interface,
) Service {
	return &authService{
		userRepo: userRepo,
		jwt:      jwt,
		logger:   logger,
	}
}


func (s *authService) Register(ctx context.Context, email, password, username, fullName string) (*entity.User, string, error) {
	
	if err := s.validateRegistrationInput(email, password, username); err != nil {
		return nil, "", err
	}

	
	exists, err := s.userRepo.EmailExists(ctx, email)
	if err != nil {
		s.logger.Error(ctx, "Failed to check email existence",
			zap.String("email", email),
			zap.String("error", err.Error()),
		)
		return nil, "", domainErrors.NewInternalError("failed to check email existence")
	}
	if exists {
		return nil, "", domainErrors.NewConflictError("email already exists")
	}

	
	exists, err = s.userRepo.UsernameExists(ctx, username)
	if err != nil {
		s.logger.Error(ctx, "Failed to check username existence",
			zap.String("username", username),
			zap.String("error", err.Error()),
		)
		return nil, "", domainErrors.NewInternalError("failed to check username existence")
	}
	if exists {
		return nil, "", domainErrors.NewConflictError("username already exists")
	}

	
	passwordHash, err := s.HashPassword(password)
	if err != nil {
		s.logger.Error(ctx, "Failed to hash password",
			zap.String("error", err.Error()),
		)
		return nil, "", domainErrors.NewInternalError("failed to hash password")
	}

	
	var fullNamePtr *string
	if fullName != "" {
		fullNamePtr = &fullName
	}
	user := entity.NewUser(email, username, fullNamePtr)
	user.PasswordHash = passwordHash

	
	if err := s.userRepo.Create(ctx, user); err != nil {
		s.logger.Error(ctx, "Failed to create user",
			zap.String("email", email),
			zap.String("username", username),
			zap.String("error", err.Error()),
		)
		return nil, "", err 
	}

	
	token, err := s.jwt.GenerateToken(user.ID.String())
	if err != nil {
		s.logger.Error(ctx, "Failed to generate token",
			zap.String("user_id", user.ID.String()),
			zap.String("error", err.Error()),
		)
		return nil, "", domainErrors.NewInternalError("failed to generate token")
	}

	s.logger.Info(ctx, "User registered successfully",
		zap.String("user_id", user.ID.String()),
		zap.String("email", user.Email),
		zap.String("username", user.Username),
	)

	return user, token, nil
}


func (s *authService) Login(ctx context.Context, email, password string) (*entity.User, string, error) {
	
	user, err := s.ValidateCredentials(ctx, email, password)
	if err != nil {
		return nil, "", err
	}

	
	token, err := s.jwt.GenerateToken(user.ID.String())
	if err != nil {
		s.logger.Error(ctx, "Failed to generate token",
			zap.String("user_id", user.ID.String()),
			zap.String("error", err.Error()),
		)
		return nil, "", domainErrors.NewInternalError("failed to generate token")
	}

	s.logger.Info(ctx, "User logged in successfully",
		zap.String("user_id", user.ID.String()),
		zap.String("email", user.Email),
	)

	return user, token, nil
}


func (s *authService) GetProfile(ctx context.Context, token string) (*entity.User, error) {
	userID, err := s.ValidateToken(ctx, token)
	if err != nil {
		return nil, err
	}

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		if domainErrors.IsNotFoundError(err) {
			return nil, domainErrors.NewUnauthorizedError("user not found")
		}
		s.logger.Error(ctx, "Failed to get user profile",
			zap.String("user_id", userID.String()),
			zap.String("error", err.Error()),
		)
		return nil, domainErrors.NewInternalError("failed to get user profile")
	}

	return user, nil
}


func (s *authService) ValidateToken(ctx context.Context, token string) (uuid.UUID, error) {
	claims, err := s.jwt.ValidateToken(token)
	if err != nil {
		return uuid.Nil, domainErrors.NewUnauthorizedError("invalid or expired token")
	}

	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return uuid.Nil, domainErrors.NewUnauthorizedError("invalid token format")
	}

	return userID, nil
}


func (s *authService) ValidateCredentials(ctx context.Context, email, password string) (*entity.User, error) {
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		if domainErrors.IsNotFoundError(err) {
			return nil, domainErrors.NewUnauthorizedError("invalid credentials")
		}
		s.logger.Error(ctx, "Failed to get user by email",
			zap.String("email", email),
			zap.String("error", err.Error()),
		)
		return nil, domainErrors.NewInternalError("failed to validate credentials")
	}

	if err := s.CheckPassword(password, user.PasswordHash); err != nil {
		return nil, domainErrors.NewUnauthorizedError("invalid credentials")
	}

	return user, nil
}


func (s *authService) HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}


func (s *authService) CheckPassword(password, hash string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}


func (s *authService) validateRegistrationInput(email, password, username string) error {
	if email == "" {
		return domainErrors.NewValidationError("email is required")
	}
	if password == "" {
		return domainErrors.NewValidationError("password is required")
	}
	if username == "" {
		return domainErrors.NewValidationError("username is required")
	}

	if err := s.validateEmail(email); err != nil {
		return err
	}
	if err := s.validatePassword(password); err != nil {
		return err
	}
	if err := s.validateUsername(username); err != nil {
		return err
	}

	return nil
}

func (s *authService) validateEmail(email string) error {
	email = strings.TrimSpace(email)
	if email == "" {
		return domainErrors.NewValidationError("email cannot be empty")
	}
	if !strings.Contains(email, "@") || !strings.Contains(email, ".") {
		return domainErrors.NewValidationError("invalid email format")
	}
	return nil
}

func (s *authService) validatePassword(password string) error {
	if len(password) < 6 {
		return domainErrors.NewValidationError("password must be at least 6 characters long")
	}
	return nil
}

func (s *authService) validateUsername(username string) error {
	username = strings.TrimSpace(username)
	if len(username) < 3 {
		return domainErrors.NewValidationError("username must be at least 3 characters long")
	}
	if len(username) > 50 {
		return domainErrors.NewValidationError("username must be at most 50 characters long")
	}
	return nil
}
