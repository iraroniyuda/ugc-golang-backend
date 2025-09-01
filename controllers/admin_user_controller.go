package controllers

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"go-backend/config"
	"go-backend/models"
	"go-backend/utils"
)

// AdminListUsers godoc
// @Summary Admin: list users
// @Tags Admin
// @Security BearerAuth
// @Param q query string false "search email/username (contains)"
// @Param role query string false "filter by role"
// @Param suspended query bool false "true / false"
// @Param page query int false "default 1"
// @Param limit query int false "default 20 (max 200)"
// @Success 200 {object} map[string]any
// @Router /admin/users [get]
func AdminListUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 200 {
		limit = 20
	}

	q := strings.TrimSpace(c.Query("q"))
	role := strings.TrimSpace(c.Query("role"))
	suspended := c.Query("suspended") // "true" / "false"

	db := config.DB.WithContext(c).Model(&models.User{})

	if q != "" {
		like := "%" + strings.ToLower(q) + "%"
		db = db.Where(`LOWER("email") LIKE ? OR LOWER("username") LIKE ?`, like, like)
	}
	if role != "" {
		db = db.Where(`"role" = ?`, role)
	}
	if suspended == "true" || suspended == "false" {
		db = db.Where(`"isSuspended" = ?`, suspended == "true")
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		utils.ServerError(c, err.Error())
		return
	}

	var users []models.User
	offset := (page - 1) * limit
	if err := db.Order(`"id" DESC`).Limit(limit).Offset(offset).Find(&users).Error; err != nil {
		utils.ServerError(c, err.Error())
		return
	}

	utils.OK(c, gin.H{
		"items": users,
		"meta": gin.H{
			"total": total,
			"page":  page,
			"limit": limit,
		},
	})
}

// AdminSetSuspend godoc
// @Summary Admin: suspend/unsuspend user
// @Tags Admin
// @Security BearerAuth
// @Param id path int true "user id"
// @Param suspend query bool true "true = suspend, false = unsuspend"
// @Success 200 {object} map[string]any
// @Failure 400 {object} map[string]any
// @Failure 401 {object} map[string]any
// @Failure 403 {object} map[string]any
// @Router /admin/users/{id}/suspend [patch]
func AdminSetSuspend(c *gin.Context) {
	adminID := c.GetUint("uid")

	// parse target id
	targetStr := c.Param("id")
	targetU64, err := strconv.ParseUint(targetStr, 10, 64)
	if err != nil || targetU64 == 0 {
		utils.BadRequest(c, "Invalid user id")
		return
	}
	targetID := uint(targetU64)

	// param suspend
	s := strings.ToLower(c.Query("suspend"))
	if s != "true" && s != "false" {
		utils.BadRequest(c, `Param "suspend" harus "true" atau "false"`)
		return
	}
	val := s == "true"

	// larang suspend diri sendiri → log attempt
	if targetID == adminID {
		_ = utils.AdminLog(c, "attempt_suspend_self", targetID, map[string]any{"suspend": val})
		utils.BadRequest(c, "Tidak bisa suspend diri sendiri")
		return
	}

	// update status
	res := config.DB.WithContext(c).
		Model(&models.User{}).
		Where(`"id" = ?`, targetID).
		Update(`"isSuspended"`, val)

	if res.Error != nil {
		utils.ServerError(c, res.Error.Error())
		return
	}
	if res.RowsAffected == 0 {
		utils.BadRequest(c, "User tidak ditemukan")
		return
	}

	// ✅ log aksi berhasil (tak bikin request gagal kalau log error)
	_ = utils.AdminLog(c, "suspend_user", targetID, map[string]any{"suspend": val})

	utils.OK(c, gin.H{
		"updated":   true,
		"userId":    targetID,
		"suspended": val,
	})
}
