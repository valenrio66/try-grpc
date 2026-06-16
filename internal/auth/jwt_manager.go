package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/valenrio66/try-grpc/internal/config"
)

type JWTManager struct {
	secretKey string
}

func NewJWTManager(cfg *config.Config) *JWTManager {
	return &JWTManager{
		secretKey: cfg.JWTSecret,
	}
}

func (manager *JWTManager) GenerateToken(userID string, role string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":  userID,
		"role": role,
		"exp":  time.Now().Add(24 * time.Hour).Unix(),
		"iat":  time.Now().Unix(),
	})

	return token.SignedString([]byte(manager.secretKey))
}
