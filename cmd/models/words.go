package models

import (
	"time"

	"github.com/google/uuid"
)

type Message struct {
	Username  string    `gorm:"username"`
	ID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();"`
	Lang      string    `gorm:"lang"`
	Word      string    `gorm:"word"`
	Translate string    `gorm:"translate"`
	CreatedAt time.Time `gorm:"created_at"`
}

type Languages struct {
	Username  string    `gorm:"username"`
	Lang      string    `gorm:"lang"`
	CreatedAt time.Time `gorm:"created_at"`
}
