package auth

import (
	"context"

	"github.com/burbble/clip-search/internal/domain/entity"
	"github.com/google/uuid"
)


type Service interface {
	Register(ctx context.Context, email, password, username, fullName string) (*entity.User, string, error)
	Login(ctx context.Context, email, password string) (*entity.User, string, error)
	GetProfile(ctx context.Context, token string) (*entity.User, error)
	ValidateToken(ctx context.Context, token string) (uuid.UUID, error)
	ValidateCredentials(ctx context.Context, email, password string) (*entity.User, error)
	HashPassword(password string) (string, error)
	CheckPassword(password, hash string) error
}
