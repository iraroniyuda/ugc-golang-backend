package models

import "time"

type UserBalance struct {
	ID        uint      `json:"id"     gorm:"primaryKey;column:id"`
	UserID    uint      `json:"userId" gorm:"column:userId;index"`
	SBP       int64     `json:"sbp"    gorm:"column:sbp"`
	TBP       int64     `json:"tbp"    gorm:"column:tbp"`
	RACE      int64     `json:"race"   gorm:"column:race"`
	CreatedAt time.Time `json:"createdAt" gorm:"column:createdAt"`
	UpdatedAt time.Time `json:"updatedAt" gorm:"column:updatedAt"`
}

func (UserBalance) TableName() string { return "UserBalances" }
