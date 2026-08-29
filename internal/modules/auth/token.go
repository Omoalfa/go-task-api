package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var ErrInvalidToken = errors.New("invalid token")

type TokenService interface {
	GenerateToken(userID int) (string, error)
	ValidateToken(token string) (int, error)
}

type JWTService struct {
	secret []byte
}

func NewJWTService(secret []byte) *JWTService {
	return &JWTService{secret: secret}
}

func (s *JWTService) GenerateToken(userID int) (string, error) {
	// Implement JWT token generation logic here
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(time.Hour * 72).Unix(),
		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(s.secret)
}

func (s *JWTService) ValidateToken(token string) (int, error) {
	// Implement JWT token validation logic here
	parsedToken, err := jwt.Parse(
		token,
		func(token *jwt.Token) (interface{}, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, jwt.ErrSignatureInvalid
			}

			return s.secret, nil
		},
	)

	if err != nil {
		return 0, ErrInvalidToken
	}

	if !parsedToken.Valid {
		return 0, ErrInvalidToken
	}

	// Extract user ID from claims

	claims, ok := parsedToken.Claims.(jwt.MapClaims)
	if !ok {
		return 0, ErrInvalidToken
	}

	userIDFloat, ok := claims["user_id"].(float64)
	if !ok {
		return 0, ErrInvalidToken
	}

	return int(userIDFloat), nil
}
