package controllers

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"

	"go-backend/config"
	"go-backend/models"
	"go-backend/utils"
)

// ChangePassReq payload untuk ganti password
type ChangePassReq struct {
	OldPassword string `json:"oldPassword" binding:"required"`
	NewPassword string `json:"newPassword" binding:"required,min=6"`
}

// ChangePassword godoc
// @Summary User: change password
// @Tags User
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param payload body ChangePassReq true "old & new password"
// @Success 200 {object} map[string]any
// @Failure 400 {object} map[string]any
// @Failure 401 {object} map[string]any
// @Router /user/password [patch]
func ChangePassword(c *gin.Context) {
	uid := c.GetUint("uid")

	var req ChangePassReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	var user models.User
	if err := config.DB.WithContext(c).First(&user, uid).Error; err != nil {
		utils.Unauthorized(c, "Unauthorized")
		return
	}

	// validasi old password
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.OldPassword)) != nil {
		utils.BadRequest(c, "Old password salah")
		return
	}

	// hash new password
	hash, _ := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)

	// ⚠️ gunakan nama kolom sesuai di DB: passwordHash (bukan "PasswordHash")
	if err := config.DB.WithContext(c).
		Model(&models.User{}).
		Where(`"id" = ?`, uid).
		Updates(map[string]any{
			"passwordHash": string(hash),
		}).Error; err != nil {
		utils.ServerError(c, err.Error())
		return
	}

	utils.OK(c, gin.H{"changed": true})
}

// UpdateProfileReq payload untuk update username
type UpdateProfileReq struct {
	Username string `json:"username" binding:"required"`
}

// UpdateProfile godoc
// @Summary User: update profile (username)
// @Tags User
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param payload body UpdateProfileReq true "new username"
// @Success 200 {object} map[string]any
// @Failure 400 {object} map[string]any
// @Failure 401 {object} map[string]any
// @Router /user/profile [patch]
func UpdateProfile(c *gin.Context) {
	uid := c.GetUint("uid")

	var req UpdateProfileReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	username := strings.TrimSpace(req.Username)
	if username == "" {
		utils.BadRequest(c, "Username tidak boleh kosong")
		return
	}

	// ⚠️ gunakan nama kolom sesuai di DB: username (bukan "Username")
	if err := config.DB.WithContext(c).
		Model(&models.User{}).
		Where(`"id" = ?`, uid).
		Updates(map[string]any{
			"username": username,
		}).Error; err != nil {

		// kalau ada constraint unik di DB, balas lebih ramah
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23505" {
			utils.BadRequest(c, "Username sudah dipakai")
			return
		}

		utils.ServerError(c, err.Error())
		return
	}

	utils.OK(c, gin.H{"updated": true})
}
