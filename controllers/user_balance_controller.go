package controllers

import (
	"errors"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"go-backend/config"
	"go-backend/models"
	"go-backend/utils"
)

// getUID mengekstrak uid dari context (di-set oleh middleware Auth).
// Mengembalikan (uid, true) jika valid; selain itu (0, false).
func getUID(c *gin.Context) (uint, bool) {
	v, ok := c.Get("uid")
	if !ok {
		return 0, false
	}
	switch x := v.(type) {
	case uint:
		return x, true
	case int:
		return uint(x), true
	case int64:
		return uint(x), true
	case float64:
		return uint(x), true
	default:
		return 0, false
	}
}

// GetMyBalance godoc
// @Summary Get my balance
// @Description Mengembalikan saldo SBP/TBP/RACE milik user yang sedang login. Jika row belum ada, dikembalikan 0 semua tanpa membuat row baru.
// @Tags User
// @Security BearerAuth
// @Produce json
// @Success 200 {object} map[string]any
// @Failure 401 {object} map[string]any
// @Router /user/balance [get]
func GetMyBalance(c *gin.Context) {
	uid, ok := getUID(c)
	if !ok || uid == 0 {
		utils.Unauthorized(c, "Unauthorized")
		return
	}

	var bal models.UserBalance
	err := config.DB.WithContext(c).
		Where(`"userId" = ?`, uid).
		First(&bal).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// belum ada row → kembalikan 0 semua
			utils.OK(c, gin.H{"sbp": 0, "tbp": 0, "race": 0})
			return
		}
		utils.ServerError(c, err.Error())
		return
	}

	utils.OK(c, gin.H{
		"sbp":  bal.SBP,
		"tbp":  bal.TBP,
		"race": bal.RACE,
	})
}
