package database

import (
	"fmt"
	"log"
	"time"

	"gorm.io/gorm"
	"gorm.io/driver/mysql"

	"ambassador/src/models"
)

var DB *gorm.DB

func Connect() {
	var err error

	// Recommended DSN format
	dsn := "root:root@tcp(db:3306)/ambassador?charset=utf8mb4&parseTime=True&loc=Local"

	// Try connecting multiple times (Docker needs time to start MySQL)
	for i := 0; i < 10; i++ {
		DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
		if err == nil {
			fmt.Println("✅ Connected to MySQL")
			return
		}

		fmt.Println("⏳ Waiting for MySQL to be ready... retry:", i+1)
		time.Sleep(3 * time.Second)
	}

	log.Fatal("❌ Could not connect with the database:", err)
}

func AutoMigrate() {
	err := DB.AutoMigrate(
		&models.User{},
		&models.Product{},
		&models.Link{},
		&models.Order{},
		&models.OrderItem{},
	)

	if err != nil {
		log.Fatal("❌ AutoMigrate failed:", err)
	}

	fmt.Println("✅ AutoMigration complete")
}
