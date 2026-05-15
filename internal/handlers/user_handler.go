package handlers

import (
	"net/http"

	"github.com/calebakeju/myapp/config"
	"github.com/calebakeju/myapp/internal/models"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type CreateUserInput struct {
	Username string `json:"username" binding:"required,alphanum,min=4,max=20"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8,regexp=^(?=.*[a-z])(?=.*[A-Z])(?=.*\\d)(?=.*[@$!%*?&]).+$"`
}

func CreateUser(c *gin.Context) {
	var input CreateUserInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var existing models.User

	err := config.DB.Where("LOWER(username) = LOWER(?)", input.Username).First(&existing).Error

	if err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Error creating user"})
		return
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
		return
	}

	user := models.User{
		Username: input.Username,
		Email:    input.Email,
		Password: string(passwordHash),
	}

	err = config.DB.Create(&user).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create password"})
		return
	}

	// eventBus.Publish(events.EventData{
	// 	Type: events.EventUserCreated,
	// 	Data: &events.UserCreatedData{
	// 		User: &user,
	// 	},
	// })

	c.JSON(http.StatusOK, gin.H{"message": "new user created successfully"})
}

func UpdateUser(c *gin.Context) {}
func ShowUser(c *gin.Context)   {}
func ShowUsers(c *gin.Context)  {}
func DeleteUser(c *gin.Context) {}
