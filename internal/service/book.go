package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/namansahu2606/bookstore-api/internal/model"
)

var (
	ErrNotFound    = model.ErrNotFound
	ErrInvalidID   = errors.New("id must be a positive integer")
	ErrInvalidBook = errors.New("invalid book")
)

type BookRepository interface {
	List(ctx context.Context, author string) ([]model.Book, error)
	Get(ctx context.Context, id int) (model.Book, error)
	Create(ctx context.Context, b model.Book) (model.Book, error)
	Update(ctx context.Context, id int, b model.Book) (model.Book, error)
	Delete(ctx context.Context, id int) error
}

type BookService struct {
	repo BookRepository
}

func NewBookService(repo BookRepository) *BookService {
	return &BookService{repo: repo}
}

func (s *BookService) List(ctx context.Context, author string) ([]model.Book, error) {
	return s.repo.List(ctx, author)
}

func (s *BookService) Get(ctx context.Context, id int) (model.Book, error) {
	if err := validateID(id); err != nil {
		return model.Book{}, err
	}
	return s.repo.Get(ctx, id)
}

func (s *BookService) Create(ctx context.Context, b model.Book) (model.Book, error) {
	if err := validateBook(b); err != nil {
		return model.Book{}, err
	}
	return s.repo.Create(ctx, b)
}

func (s *BookService) Update(ctx context.Context, id int, b model.Book) (model.Book, error) {
	if err := validateID(id); err != nil {
		return model.Book{}, err
	}
	if err := validateBook(b); err != nil {
		return model.Book{}, err
	}
	return s.repo.Update(ctx, id, b)
}

func (s *BookService) Delete(ctx context.Context, id int) error {
	if err := validateID(id); err != nil {
		return err
	}
	return s.repo.Delete(ctx, id)
}

func validateID(id int) error {
	if id < 1 {
		return ErrInvalidID
	}
	return nil
}

func validateBook(b model.Book) error {
	var missing []error
	if b.Title == "" {
		missing = append(missing, fmt.Errorf("%w: title is required", ErrInvalidBook))
	}
	if b.Author == "" {
		missing = append(missing, fmt.Errorf("%w: author is required", ErrInvalidBook))
	}
	return errors.Join(missing...)
}
