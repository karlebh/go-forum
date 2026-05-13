package models

import "time"

type Post struct {
	ID        string
	Body      string
	ThreadID  uint
	UserID    uint
	CreatedAt time.Time
	UpdatedAt time.Time
}
