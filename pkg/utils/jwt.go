package utils

import (
	"service-auth/internal/domain"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

//var secretKey = []byte(os.Getenv("SECRET_KEY"))

func GenerateToken(user *domain.User) (string, string, error) {
	claims := domain.AuthClaims{
		UserID: user.ID,
		Email:  user.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)), // Access Token 建議短一點
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	accessToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SigningString()
	if err != nil {
		return "", "", err
	}

	refreshTokenClaims := jwt.RegisteredClaims{
		Subject:   string(user.ID),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(7 * 24 * time.Hour)),
	}
	refreshToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshTokenClaims).SigningString()
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}
