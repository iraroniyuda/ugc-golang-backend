package models

import "time"

type User struct {
	ID              uint      `json:"id"               gorm:"primaryKey;column:id"`
	Email           string    `json:"email"            gorm:"column:email;uniqueIndex"`
	Username        string    `json:"username"         gorm:"column:username"`
	PasswordHash    string    `json:"-"                gorm:"column:passwordHash"`
	Role            string    `json:"role"             gorm:"column:role"`
	IsSuspended     bool      `json:"isSuspended"      gorm:"column:isSuspended"`
	IsEmailVerified bool      `json:"isEmailVerified"  gorm:"column:isEmailVerified"`
	CreatedAt       time.Time `json:"createdAt"        gorm:"column:createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"        gorm:"column:updatedAt"`
}

func (User) TableName() string { return "Users" }
