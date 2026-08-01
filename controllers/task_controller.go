package controllers

import (
	"net/http"
	"task-management/config"
	"task-management/dto/task"
	"task-management/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// CreateTask godoc
// @Summary Buat task baru
// @Description Membuat task baru untuk user yang sedang login
// @Tags Tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body task.CreateTaskRequest true "Data task baru"
// @Success 201 {object} task.CreateTaskResponse
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /tasks/ [post]
func CreateTask(c *gin.Context) {
	var req task.CreateTaskRequest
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

// GetTasks godoc
// @Summary Daftar task
// @Description Mengambil semua task milik user yang sedang login
// @Tags Tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} task.GetTasksResponse
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /tasks/ [get]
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

// GetTask godoc
// @Summary Detail task
// @Description Mengambil satu task berdasarkan ID milik user yang sedang login
// @Tags Tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "ID task (UUID)"
// @Success 200 {object} task.GetTaskResponse
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /tasks/{id} [get]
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

// UpdateTask godoc
// @Summary Update task
// @Description Memperbarui task berdasarkan ID milik user yang sedang login
// @Tags Tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "ID task (UUID)"
// @Param request body task.UpdateTaskRequest true "Data task yang ingin diperbarui"
// @Success 200 {object} task.UpdateTaskResponse
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /tasks/{id} [put]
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

	var req task.UpdateTaskRequest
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

// DeleteTask godoc
// @Summary Hapus task
// @Description Menghapus task berdasarkan ID milik user yang sedang login
// @Tags Tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "ID task (UUID)"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /tasks/{id} [delete]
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
