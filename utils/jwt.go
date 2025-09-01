package utils

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTClaims struct {
	UserID uint   `json:"uid"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

/* ===== Helpers TTL dari ENV ===== */

func accessTTL() time.Duration {
	// ACCESS_TOKEN_TTL_MIN (default 60 menit)
	min := 60
	if v := strings.TrimSpace(os.Getenv("ACCESS_TOKEN_TTL_MIN")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			min = n
		}
	}
	return time.Duration(min) * time.Minute
}

func refreshTTLDays() int {
	// REFRESH_TOKEN_TTL_DAYS (default 30 hari)
	d := 30
	if v := strings.TrimSpace(os.Getenv("REFRESH_TOKEN_TTL_DAYS")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			d = n
		}
	}
	return d
}

/* ===== Signers ===== */

func SignAccessToken(userID uint, role string) (string, error) {
	secret := os.Getenv("JWT_ACCESS_SECRET")
	if secret == "" {
		secret = os.Getenv("JWT_SECRET")
	}

	now := time.Now()
	claims := &JWTClaims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(accessTTL())),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}

	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString([]byte(secret))
}

func SignRefreshToken(userID uint, role string) (string, error) {
	secret := os.Getenv("JWT_REFRESH_SECRET")
	if secret == "" {
		secret = os.Getenv("JWT_SECRET")
	}

	now := time.Now()
	claims := &JWTClaims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour * 24 * time.Duration(refreshTTLDays()))),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}

	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString([]byte(secret))
}

/* ===== Backward compatibility ===== */

func SignJWT(userID uint, role string) (string, error) {
	// tetap ada supaya kode lama yang memanggil SignJWT tidak error
	return SignAccessToken(userID, role)
}
