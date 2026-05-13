package handlers

import (
	"net/http"
	"strings"

	"github.com/calebakeju/myapp/config"
	"github.com/calebakeju/myapp/internal/models"
	"github.com/gin-gonic/gin"
)

func createCategory(c *gin.Context) {
	var input struct {
		Name        string `json:"name" binding:"required,min:3,max:100"`
		Description string `json:"description" binding:"required,min:5,max:500"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	input.Name = strings.TrimSpace(input.Name)
	input.Description = strings.TrimSpace(input.Description)

	var existing models.Category

	if err := config.DB.Where("LOWER(name) = LOWER(?)", input.Name).First(&existing).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "category with this name already exists"})
		return
	}

	category := models.Category{
		Name:        input.Name,
		Description: input.Description,
	}

	if err := config.DB.Create(&category).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create category"})
		return
	}

	c.JSON(http.StatusCreated, category)
}
