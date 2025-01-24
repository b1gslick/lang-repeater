package data

import "time"

// UserImage is the type for user profile images.
type Word struct {
	ID        int       `json:"id"`
	Word      string    `json:"user_id"`
	Translate string    `json:"file_name"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`
}
