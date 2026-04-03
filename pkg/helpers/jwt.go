package helpers

import (
	"errors"
	"os"
	"time"

	"github.com/1107-adishjain/finguard/pkg/models"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

var ErrJWTSecretNotConfigured = errors.New("jwt secret is not configured")

// Claims are custom JWT claims used by FinGuard.
type Claims struct {
	UserID string          `json:"user_id"`
	Email  string          `json:"email"`
	Role   models.UserRole `json:"role"`
	jwt.RegisteredClaims
}

// GenerateJWT creates access and refresh tokens for the given user.
func GenerateJWT(userID uuid.UUID, email string, role models.UserRole) (accessToken, refreshToken string, err error) {
	secret, err := getJWTSecret()
	if err != nil {
		return "", "", err
	}

	now := time.Now().UTC()
	accessExp := now.Add(10 * time.Minute)
	refreshExp := now.Add(7 * 24 * time.Hour)

	accessClaims := &Claims{
		UserID: userID.String(),
		Email:  email,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(accessExp),
			Subject:   userID.String(),
		},
	}

	accessTokenJwt := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessToken, err = accessTokenJwt.SignedString(secret)
	if err != nil {
		return "", "", err
	}

	refreshClaims := &Claims{
		UserID: userID.String(),
		Email:  email,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(refreshExp),
			Subject:   userID.String(),
		},
	}

	refreshTokenJwt := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshToken, err = refreshTokenJwt.SignedString(secret)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

// VerifyJWT parses and validates a JWT string.
func VerifyJWT(tokenString string) (*Claims, error) {
	secret, err := getJWTSecret()
	if err != nil {
		return nil, err
	}

	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		return secret, nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*Claims)
	if !ok {
		return nil, errors.New("invalid token claims")
	}
	return claims, nil
}

func getJWTSecret() ([]byte, error) {
	secret := []byte(os.Getenv("JWT_SECRET"))
	if len(secret) == 0 {
		return nil, ErrJWTSecretNotConfigured
	}
	return secret, nil
}
