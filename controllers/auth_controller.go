package controllers

import (
	"errors"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"

	"go-backend/config"
	"go-backend/models"
	"go-backend/utils"
)

type RegisterReq struct {
	Email    string `json:"email" binding:"required,email"`
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginReq struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

/* ========= Helpers: refresh cookie ========= */

func refreshCookieMaxAge() int {
	// REFRESH_TOKEN_TTL_DAYS (opsional). Default 30 hari.
	d := 30
	if v := strings.TrimSpace(os.Getenv("REFRESH_TOKEN_TTL_DAYS")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			d = n
		}
	}
	return int((time.Hour * 24 * time.Duration(d)).Seconds())
}

func setRefreshCookie(c *gin.Context, token string) {
	isProd := os.Getenv("NODE_ENV") == "production"

	// Dev: SameSite=Lax + Secure=false (biar jalan di http://localhost)
	// Prod: SameSite=None + Secure=true (untuk cross-site)
	if isProd {
		c.SetSameSite(http.SameSiteNoneMode)
	} else {
		c.SetSameSite(http.SameSiteLaxMode)
	}

	c.SetCookie(
		"refresh_token",
		token,
		refreshCookieMaxAge(), // max-age (detik)
		"/",                   // path
		"",                    // domain (biarkan kosong => current host)
		isProd,                // secure
		true,                  // httpOnly
	)
}

func clearRefreshCookie(c *gin.Context) {
	isProd := os.Getenv("NODE_ENV") == "production"
	if isProd {
		c.SetSameSite(http.SameSiteNoneMode)
	} else {
		c.SetSameSite(http.SameSiteLaxMode)
	}
	// max-age negatif untuk menghapus cookie
	c.SetCookie("refresh_token", "", -1, "/", "", isProd, true)
}

/* ========= Endpoints ========= */

// @Summary Register user
// @Tags Auth
// @Accept json
// @Produce json
// @Param payload body RegisterReq true "Register payload"
// @Success 200 {object} map[string]any
// @Router /auth/register [post]
func Register(c *gin.Context) {
	var req RegisterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	username := strings.TrimSpace(req.Username)

	hash, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)

	user := models.User{
		Email:        email,
		Username:     username,
		PasswordHash: string(hash),
		Role:         "user",
	}

	if err := config.DB.WithContext(c).Create(&user).Error; err != nil {
		// tangkap unique_violation (PG 23505)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			utils.BadRequest(c, "Email sudah terdaftar")
			return
		}
		utils.ServerError(c, err.Error())
		return
	}

	access, _ := utils.SignAccessToken(user.ID, user.Role)
	refresh, _ := utils.SignRefreshToken(user.ID, user.Role)
	setRefreshCookie(c, refresh)

	utils.OK(c, gin.H{"token": access, "user": user})
}

// @Summary Login
// @Tags Auth
// @Accept json
// @Produce json
// @Param payload body LoginReq true "Login payload"
// @Success 200 {object} map[string]any
// @Router /auth/login [post]
func Login(c *gin.Context) {
	var req LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	var user models.User
	if err := config.DB.WithContext(c).
		Where(`LOWER("email") = ?`, email).
		First(&user).Error; err != nil {
		utils.Unauthorized(c, "Email/password salah")
		return
	}

	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)) != nil {
		utils.Unauthorized(c, "Email/password salah")
		return
	}

	access, _ := utils.SignAccessToken(user.ID, user.Role)
	refresh, _ := utils.SignRefreshToken(user.ID, user.Role)
	setRefreshCookie(c, refresh)

	utils.OK(c, gin.H{"token": access, "user": user})
}

// @Summary Refresh access token (pakai cookie refresh_token)
// @Tags Auth
// @Produce json
// @Success 200 {object} map[string]any
// @Failure 401 {object} map[string]any
// @Router /auth/refresh [post]
func Refresh(c *gin.Context) {
	rt, err := c.Cookie("refresh_token")
	if err != nil || rt == "" {
		utils.Unauthorized(c, "No refresh token")
		return
	}

	secret := []byte(os.Getenv("JWT_REFRESH_SECRET"))
	if len(secret) == 0 {
		secret = []byte(os.Getenv("JWT_SECRET"))
	}

	tok, err := jwt.ParseWithClaims(rt, &utils.JWTClaims{}, func(t *jwt.Token) (interface{}, error) {
		return secret, nil
	})
	if err != nil || !tok.Valid {
		utils.Unauthorized(c, "Invalid refresh token")
		return
	}
	claims, ok := tok.Claims.(*utils.JWTClaims)
	if !ok {
		utils.Unauthorized(c, "Invalid claims")
		return
	}

	// optional: pastikan user masih ada & boleh login
	var user models.User
	if err := config.DB.WithContext(c).First(&user, claims.UserID).Error; err != nil {
		utils.Unauthorized(c, "Unauthorized")
		return
	}

	// issue access baru (+ optional rotate refresh)
	newAccess, _ := utils.SignAccessToken(user.ID, user.Role)
	newRefresh, _ := utils.SignRefreshToken(user.ID, user.Role)
	setRefreshCookie(c, newRefresh)

	utils.OK(c, gin.H{"token": newAccess})
}

// @Summary Logout (hapus cookie refresh_token)
// @Tags Auth
// @Produce json
// @Success 200 {object} map[string]any
// @Router /auth/logout [post]
func Logout(c *gin.Context) {
	clearRefreshCookie(c)
	utils.OK(c, gin.H{"logout": true})
}
