package main

import (
	"log"

	"github.com/calebakeju/myapp/config"
	"github.com/calebakeju/myapp/internal/handlers"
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

	router.POST("/categories", handlers.CreateCategory)
	router.PUT("/categories/:id", handlers.UpdateCategory)
	router.GET("/categories/:id", handlers.ShowSingleCategory)
	router.GET("/categories", handlers.ShowAllCategories)
	router.DELETE("/categories/:id", handlers.DeleteCategory)

	router.Run(":9000")
}
