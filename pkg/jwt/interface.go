package jwt

import (
	"github.com/golang-jwt/jwt/v5"
)


type Claims struct {
	UserID string `json:"user_id"`
	jwt.RegisteredClaims
}


type Interface interface {
	
	GenerateToken(userID string) (string, error)

	
	ValidateToken(token string) (*Claims, error)

	
	ExtractUserID(token string) (string, error)

	
	RefreshToken(token string) (string, error)
}
