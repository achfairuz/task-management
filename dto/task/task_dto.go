package task

import (
	"time"

	"github.com/google/uuid"
)

type CreateTaskRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
}

type UpdateTaskRequest struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
}

type TaskResponse struct {
	ID          uuid.UUID `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	UserID      uuid.UUID `json:"user_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateTaskResponse struct {
	Message string       `json:"message"`
	Task    TaskResponse `json:"task"`
}

type GetTasksResponse struct {
	Tasks []TaskResponse `json:"tasks"`
}

type GetTaskResponse struct {
	Task TaskResponse `json:"task"`
}

type UpdateTaskResponse struct {
	Message string       `json:"message"`
	Task    TaskResponse `json:"task"`
}
