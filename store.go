package main

import (
	"errors"
	"slices"
	"strings"
	"sync"
)

var ErrBookNotFound = errors.New("book not found")

type Book struct {
	ID     int    `json:"id"`
	Title  string `json:"title" binding:"required"`
	Author string `json:"author" binding:"required"`
	Year   int    `json:"year"`
}

type Store struct {
	mu     sync.RWMutex
	books  map[int]Book
	nextID int
}

func NewStore() *Store {
	return &Store{books: make(map[int]Book), nextID: 1}
}

func (s *Store) List(author string) []Book {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := []Book{}
	for _, b := range s.books {
		if author == "" || strings.EqualFold(b.Author, author) {
			result = append(result, b)
		}
	}
	slices.SortFunc(result, func(a, b Book) int { return a.ID - b.ID })
	return result
}

func (s *Store) Get(id int) (Book, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	b, ok := s.books[id]
	if !ok {
		return Book{}, ErrBookNotFound
	}
	return b, nil
}

func (s *Store) Create(b Book) Book {
	s.mu.Lock()
	defer s.mu.Unlock()

	b.ID = s.nextID
	s.nextID++
	s.books[b.ID] = b
	return b
}

func (s *Store) Update(id int, b Book) (Book, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.books[id]; !ok {
		return Book{}, ErrBookNotFound
	}
	b.ID = id
	s.books[id] = b
	return b, nil
}

func (s *Store) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.books[id]; !ok {
		return ErrBookNotFound
	}
	delete(s.books, id)
	return nil
}
