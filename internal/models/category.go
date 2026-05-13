package models

import "time"

type Category struct {
	ID          uint
	Name        string
	Description string
	CreateAt    time.Time
	UpdatedAt   time.Time

	Posts []Post
}
