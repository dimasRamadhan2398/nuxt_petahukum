package database

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"petahukum-backend/models"
)

var DB *gorm.DB

func ConnectDB() {
	host := os.Getenv("DB_HOST")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")
	port := os.Getenv("DB_PORT")

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
		host, user, password, dbname, port)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database. \n", err)
	}

	log.Println("Database connected successfully")

	db.AutoMigrate(
		&models.User{},
		&models.LegalRegulation{},
		&models.LegalVerdict{},
		&models.LegalExpert{},
		&models.LegalCategory{},
		&models.LegalTag{},
		&models.LegalArticle{},
		&models.SubscriptionPlan{},
		&models.UserSubscription{},
	)
	log.Println("Database migrated successfully")

	DB = db
}
