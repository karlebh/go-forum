package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/calebakeju/myapp/config"
	"github.com/calebakeju/myapp/internal/models"
	"github.com/gin-gonic/gin"
)

func ShowAllCategories(c *gin.Context) {
	var categories []models.Category

	if err := config.DB.Find(&categories).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Could not fetch all categories"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"categories": categories})

}

func CreateCategory(c *gin.Context) {
	var input struct {
		Name        string `json:"name" binding:"required,min=3,max=100"`
		Description string `json:"description" binding:"required,min=5,max=500"`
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

func ShowSingleCategory(c *gin.Context) {
	categoryId := c.Param("id")
	id, err := strconv.ParseUint(categoryId, 10, 64)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid category id"})
		return
	}

	var category models.Category
	err = config.DB.First(&category, id).Error

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Could not find caegory"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"category": category})
}

type UpdateCategoryInput struct {
	Name        *string `json:"name" binding:"omitempty,min=3,max=100"`
	Description *string `json:"description" binding:"omitempty,min=5,max=500"`
}

func UpdateCategory(c *gin.Context) {
	var input UpdateCategoryInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	categoryId := c.Param("id")
	id, err := strconv.ParseUint(categoryId, 10, 64)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid categor Id"})
		return
	}

	var category models.Category

	if err := config.DB.First(&category, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Could not fetch category"})
		return
	}

	if input.Name != nil {
		category.Name = *input.Name
	}

	if input.Description != nil {
		category.Description = *input.Description
	}

	if err := config.DB.Save(&category).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not save category"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Category updated successfully",
		"category": category,
	})

}

func DeleteCategory(c *gin.Context) {
	categoryId := c.Param("id")
	id, err := strconv.ParseUint(categoryId, 10, 64)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid category id"})
		return
	}

	var category models.Category

	if err := config.DB.First(&category, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Category not found",
		})
		return
	}

	err = config.DB.Delete(&category, id).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not delete caegory"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "category deleted successfully"})
}
