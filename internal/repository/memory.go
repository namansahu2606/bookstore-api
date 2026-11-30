package repository

import (
	"context"
	"slices"
	"strings"
	"sync"

	"github.com/namansahu2606/bookstore-api/internal/model"
)

type MemoryBookRepository struct {
	mu     sync.RWMutex
	books  map[int]model.Book
	nextID int
}

func NewMemoryBookRepository() *MemoryBookRepository {
	return &MemoryBookRepository{books: make(map[int]model.Book), nextID: 1}
}

func (r *MemoryBookRepository) List(ctx context.Context, author string) ([]model.Book, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := []model.Book{}
	for _, b := range r.books {
		if author == "" || strings.EqualFold(b.Author, author) {
			result = append(result, b)
		}
	}
	slices.SortFunc(result, func(a, b model.Book) int { return a.ID - b.ID })
	return result, nil
}

func (r *MemoryBookRepository) Get(ctx context.Context, id int) (model.Book, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	b, ok := r.books[id]
	if !ok {
		return model.Book{}, model.ErrNotFound
	}
	return b, nil
}

func (r *MemoryBookRepository) Create(ctx context.Context, b model.Book) (model.Book, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	b.ID = r.nextID
	r.nextID++
	r.books[b.ID] = b
	return b, nil
}

func (r *MemoryBookRepository) Update(ctx context.Context, id int, b model.Book) (model.Book, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.books[id]; !ok {
		return model.Book{}, model.ErrNotFound
	}
	b.ID = id
	r.books[id] = b
	return b, nil
}

func (r *MemoryBookRepository) Delete(ctx context.Context, id int) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.books[id]; !ok {
		return model.ErrNotFound
	}
	delete(r.books, id)
	return nil
}
