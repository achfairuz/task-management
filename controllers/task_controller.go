package controllers

import (
	"net/http"
	"task-management/config"
	"task-management/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func CreateTask(c *gin.Context) {
	var req struct {
		Title       string `json:"title" binding:"required"`
		Description string `json:"description"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid request"})
		return
	}

	uid, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized"})
		return
	}

	userID, err := uuid.Parse(uid.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "invalid user id"})
		return
	}

	task := models.Task{
		Title:       req.Title,
		Description: req.Description,
		UserID:      userID,
	}

	if res := config.DB.Create(&task); res.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to create task"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "task created", "task": task})
}

func GetTasks(c *gin.Context) {
	uid, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized"})
		return
	}
	userID, err := uuid.Parse(uid.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "invalid user id"})
		return
	}

	var tasks []models.Task
	if res := config.DB.Where("user_id = ?", userID).Find(&tasks); res.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to fetch tasks"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"tasks": tasks})
}

func GetTask(c *gin.Context) {
	idParam := c.Param("id")
	tid, err := uuid.Parse(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid task id"})
		return
	}

	uid, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized"})
		return
	}
	userID, err := uuid.Parse(uid.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "invalid user id"})
		return
	}

	var task models.Task
	if res := config.DB.Where("id = ? AND user_id = ?", tid, userID).First(&task); res.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "task not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"task": task})
}

func UpdateTask(c *gin.Context) {
	idParam := c.Param("id")
	tid, err := uuid.Parse(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid task id"})
		return
	}

	uid, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized"})
		return
	}
	userID, err := uuid.Parse(uid.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "invalid user id"})
		return
	}

	var req struct {
		Title       *string `json:"title"`
		Description *string `json:"description"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid request"})
		return
	}

	var task models.Task
	if res := config.DB.Where("id = ? AND user_id = ?", tid, userID).First(&task); res.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "task not found"})
		return
	}

	if req.Title != nil {
		task.Title = *req.Title
	}
	if req.Description != nil {
		task.Description = *req.Description
	}

	if res := config.DB.Save(&task); res.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to update task"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "task updated", "task": task})
}

func DeleteTask(c *gin.Context) {
	idParam := c.Param("id")
	tid, err := uuid.Parse(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid task id"})
		return
	}

	uid, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized"})
		return
	}
	userID, err := uuid.Parse(uid.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "invalid user id"})
		return
	}

	if res := config.DB.Where("id = ? AND user_id = ?", tid, userID).Delete(&models.Task{}); res.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to delete task"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "task deleted"})
}
