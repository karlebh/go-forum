package main

import (
	"log"

	"github.com/calebakeju/myapp/config"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("error loading .env")
	}

	config.ConnectDB()

	// database.RunMigrations(os.Getenv("DB_URL"))

	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Go forum running"})
	})
	router.Run(":9000")
}
