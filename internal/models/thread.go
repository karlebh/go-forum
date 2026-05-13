package models

import "time"

type Thread struct {
	ID         uint
	Title      string
	Body       string
	UserID     uint
	CategoryID uint
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
