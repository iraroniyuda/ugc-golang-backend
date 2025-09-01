package controllers

import (
	"errors"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"go-backend/config"
	"go-backend/models"
	"go-backend/utils"
)

// @Summary Me (user + balance)
// @Description Mengembalikan data user yang login sekaligus saldo SBP/TBP/RACE.
// @Tags User
// @Security BearerAuth
// @Produce json
// @Success 200 {object} map[string]any
// @Failure 401 {object} map[string]any
// @Router /user/me [get]
func GetMe(c *gin.Context) {
	uid, ok := getUID(c) // helper sudah ada di controllers/user_balance_controller.go
	if !ok || uid == 0 {
		utils.Unauthorized(c, "Unauthorized")
		return
	}

	// Ambil user
	var u models.User
	if err := config.DB.WithContext(c).First(&u, uid).Error; err != nil {
		utils.ServerError(c, err.Error())
		return
	}

	// Ambil balance (jika belum ada, kembalikan 0 semua)
	var bal models.UserBalance
	err := config.DB.WithContext(c).Where(`"userId" = ?`, uid).First(&bal).Error
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			utils.ServerError(c, err.Error())
			return
		}
		// record belum ada → tetap return 0
	}

	utils.OK(c, gin.H{
		"user": u,
		"balance": gin.H{
			"sbp":  bal.SBP,
			"tbp":  bal.TBP,
			"race": bal.RACE,
		},
	})
}
