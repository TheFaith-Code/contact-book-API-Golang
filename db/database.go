package db

import (
	"log"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"contact-book-API-Golang/models"
)

var DB *gorm.DB

func InitDB() {
	var err error
	DB, err = gorm.Open(sqlite.Open("contacts.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect database:", err)
	}
	err = DB.AutoMigrate(&models.Contact{})
	if err != nil {
		log.Fatal("Failed to migrate databases:", err)
	}
	log.Println("Database connected and migrated successfully!")
}
