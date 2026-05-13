package config

import (
	"log"
	"os"

	"github.com/calebakeju/myapp/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	dsn := os.Getenv("DB_URL")

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		log.Fatal("Failed to connect to db")
	}

	DB = db

	log.Print("Databse connected")

	err = DB.AutoMigrate(
		&models.User{},
		&models.Category{},
		&models.Thread{},
		&models.Post{},
	)

	if err != nil {
		log.Fatal("Migration unsuccessful")
	}

	log.Print("Migeration successful")

}
