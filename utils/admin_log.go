package utils

import (
	"encoding/json"

	"github.com/gin-gonic/gin"

	"go-backend/config"
	"go-backend/models"
)

// AdminLog menyimpan log aksi admin.
// Kembalikan error supaya bisa kelihatan kalau insert gagal.
func AdminLog(c *gin.Context, action string, targetID uint, meta any) error {
	b, _ := json.Marshal(meta)
	return config.DB.WithContext(c).Create(&models.AdminActionLog{
		AdminID:  c.GetUint("uid"),
		Action:   action,
		TargetID: targetID,
		Meta:     string(b),
	}).Error
}
