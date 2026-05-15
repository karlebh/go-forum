package main

import (
	"log"
	"time"

	ratelimit "github.com/JGLTechnologies/gin-rate-limit"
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

	store := ratelimit.InMemoryStore(&ratelimit.InMemoryOptions{
		Rate:  time.Minute,
		Limit: 60,
	})

	middleware := ratelimit.RateLimiter(store, &ratelimit.Options{
		KeyFunc: func(c *gin.Context) string {
			return c.ClientIP()
		},
		ErrorHandler: func(c *gin.Context, info ratelimit.Info) {
			c.JSON(429, gin.H{
				"error":       "Too many requests",
				"message":     "Rate limit exceeded. Please try again later.",
				"retry_after": time.Until(info.ResetTime).Seconds(),
			})
		},
	})

	router := gin.Default()
	router.Use(middleware)

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Go forum running"})
	})

	router.POST("/categories", handlers.CreateCategory)
	router.PUT("/categories/:id", handlers.UpdateCategory)
	router.GET("/categories/:id", handlers.ShowSingleCategory)
	router.GET("/categories", handlers.ShowAllCategories)
	router.DELETE("/categories/:id", handlers.DeleteCategory)

	router.Run(":9000")

	// func registerEventListeners(eventBus *events.EventBus, mailQueue *services.MailQueue) {
	// // Listen for user.created event and queue welcome email
	// eventBus.Subscribe(events.EventUserCreated, func(event events.EventData) error {
	// 	data := event.Data.(*events.UserCreatedData)
	// 	return mailQueue.QueueWelcomeEmail(data.User)
	// })
	

	// You can add more listeners here:
	// eventBus.Subscribe(events.EventUserCreated, func(event events.EventData) error {
	    // Log user creation to analytics
	    // Send webhook notification
	    // Update caches, etc.
	})
}
