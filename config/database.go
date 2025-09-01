package config

import (
	"fmt"
	"log"
	"os"

	"go-backend/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=%s",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASS"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_SSLMODE"),
		getTZ(),
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		log.Fatalf("❌ DB connect fail: %v", err)
	}
	DB = db

	// ✅ Migrasi semua tabel yang kita pakai
	if err := DB.AutoMigrate(
		&models.User{},
		&models.UserBalance{},
		&models.AdminActionLog{},
	); err != nil {
		log.Fatalf("❌ automigrate error: %v", err)
	}
}

func getTZ() string {
	if tz := os.Getenv("TIMEZONE"); tz != "" {
		return tz
	}
	return "Asia/Jakarta"
}
