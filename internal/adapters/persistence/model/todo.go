package model

import (
	"time"
	"github.com/google/uuid"
)

type Todo struct {
	ID          uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Title       string    `gorm:"not null"`
	Description string
	Completed   bool      `gorm:"default:false"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
