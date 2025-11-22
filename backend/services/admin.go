package services

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type AdminService struct {
	password  string
	jwtSecret string
}

func NewAdminService(password, jwtSecret string) *AdminService {
	return &AdminService{
		password:  password,
		jwtSecret: jwtSecret,
	}
}

func (s *AdminService) ValidatePassword(password string) bool {
	return password == s.password
}

func (s *AdminService) GenerateToken() (string, error) {
	claims := jwt.MapClaims{
		"admin": true,
		"exp":   time.Now().Add(time.Hour * 24).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtSecret))
}

func (s *AdminService) ValidateToken(tokenString string) bool {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.jwtSecret), nil
	})

	if err != nil {
		return false
	}

	return token.Valid
}

