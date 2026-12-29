package service

import (
	"crypto/subtle"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/umarfarooq/pulsebid/internal/config"
)

var ErrInvalidCredentials = errors.New("invalid username or password")

type AuthService struct {
	username string
	password string
	secret   []byte
	ttl      time.Duration
}

type Claims struct {
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

func NewAuthService(cfg *config.Config) *AuthService {
	secret := cfg.JWTSecret
	if secret == "" {
		secret = "dev-only-insecure-secret-do-not-use-in-prod"
	}
	return &AuthService{
		username: cfg.AdminUsername,
		password: cfg.AdminPassword,
		secret:   []byte(secret),
		ttl:      cfg.JWTDuration,
	}
}

func (s *AuthService) Login(username, password string) (string, time.Time, error) {
	if s.username == "" || s.password == "" {
		return "", time.Time{}, ErrInvalidCredentials
	}
	userMatch := subtle.ConstantTimeCompare([]byte(username), []byte(s.username)) == 1
	passMatch := subtle.ConstantTimeCompare([]byte(password), []byte(s.password)) == 1
	if !userMatch || !passMatch {
		return "", time.Time{}, ErrInvalidCredentials
	}

	expiresAt := time.Now().UTC().Add(s.ttl)
	claims := Claims{
		Username: username,
		Role:     "admin",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   username,
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now().UTC()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(s.secret)
	if err != nil {
		return "", time.Time{}, err
	}
	return signed, expiresAt, nil
}

func (s *AuthService) VerifyToken(tokenStr string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return s.secret, nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}
