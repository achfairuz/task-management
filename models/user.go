package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`

	Name string `gorm:"type:varchar(100);not null" json:"name"`

	Email string `gorm:"type:varchar(100);unique;not null" json:"email"`

	Password string `gorm:"type:varchar(100);not null" json:"password"`

	CreatedAt time.Time `json:"created_at"`

	UpdatedAt time.Time `json:"updated_at"`
}
