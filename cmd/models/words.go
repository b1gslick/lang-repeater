package models

import (
	"time"

	"github.com/google/uuid"
)

type Profile struct {
	ChatID int64 `gorm:"primaryKey;autoIncrement:false"`
	Lang   string
	Offset int
	Hours  int
	Next   *time.Time `gorm:"index"`
}

type Lesson struct {
	ChatID   int64  `gorm:"primaryKey;autoIncrement:false"`
	Lang     string `gorm:"primaryKey"`
	Day      string
	Cards    []Message `gorm:"serializer:json"`
	Examples string
}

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
