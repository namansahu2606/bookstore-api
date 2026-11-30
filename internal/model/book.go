package model

import "errors"

var ErrNotFound = errors.New("book not found")

type Book struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author"`
	Year   int    `json:"year"`
}
