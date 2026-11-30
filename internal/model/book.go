package model

import (
	"errors"

	"gorm.io/gorm"
)

var ErrNotFound = errors.New("not found")

type Author struct {
	gorm.Model
	Name  string `json:"name"`
	Books []Book `json:"books,omitempty"`
}

type Book struct {
	gorm.Model
	Title    string  `json:"title"`
	Year     int     `json:"year"`
	AuthorID uint    `json:"author_id"`
	Author   *Author `json:"author,omitempty"`
}
