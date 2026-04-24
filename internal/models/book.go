package models

import "time"

type Book struct {
	ID          int64
	Title       string
	Description string
	AuthorID    *int64
	Author      *Author
	CreatedAt   time.Time
}
