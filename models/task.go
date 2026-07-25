package models

import (
	"time"

	"github.com/google/uuid"
)

type Task struct {
	ID uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`

	Title string `gorm:"type:varchar(100);not null" json:"title"`

	Description string `gorm:"type:text" json:"description"`

	UserID uuid.UUID `gorm:"not null" json:"user_id"`

	CreatedAt time.Time `json:"created_at"`

	UpdatedAt time.Time `json:"updated_at"`
}
