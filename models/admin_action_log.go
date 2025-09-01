package models

import "time"

type AdminActionLog struct {
	ID        uint      `gorm:"primaryKey;column:id"`
	AdminID   uint      `gorm:"column:adminId;index"`
	Action    string    `gorm:"column:action"`   // e.g. "suspend_user"
	TargetID  uint      `gorm:"column:targetId"` // e.g. user id
	Meta      string    `gorm:"column:meta"`     // JSON string
	CreatedAt time.Time `gorm:"column:createdAt"`
}

func (AdminActionLog) TableName() string { return "AdminActionLogs" }
