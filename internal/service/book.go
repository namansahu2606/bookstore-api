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
	repo    BookRepository
	authors AuthorRepository
}

func NewBookService(repo BookRepository, authors AuthorRepository) *BookService {
	return &BookService{repo: repo, authors: authors}
}

func (s *BookService) List(ctx context.Context, author string) ([]model.Book, error) {
	return s.repo.List(ctx, author)
}

func (s *BookService) Get(ctx context.Context, id int) (model.Book, error) {
	if err := validateID(id); err != nil {
		return model.Book{}, err
	}
	b, err := s.repo.Get(ctx, id)
	return b, notFound("book", err)
}

func (s *BookService) Create(ctx context.Context, b model.Book) (model.Book, error) {
	if err := s.validateBook(ctx, b); err != nil {
		return model.Book{}, err
	}
	return s.repo.Create(ctx, b)
}

func (s *BookService) Update(ctx context.Context, id int, b model.Book) (model.Book, error) {
	if err := validateID(id); err != nil {
		return model.Book{}, err
	}
	if err := s.validateBook(ctx, b); err != nil {
		return model.Book{}, err
	}
	updated, err := s.repo.Update(ctx, id, b)
	return updated, notFound("book", err)
}

func (s *BookService) Delete(ctx context.Context, id int) error {
	if err := validateID(id); err != nil {
		return err
	}
	return notFound("book", s.repo.Delete(ctx, id))
}

func validateID(id int) error {
	if id < 1 {
		return ErrInvalidID
	}
	return nil
}

func (s *BookService) validateBook(ctx context.Context, b model.Book) error {
	var problems []error
	if b.Title == "" {
		problems = append(problems, fmt.Errorf("%w: title is required", ErrInvalidBook))
	}
	if b.AuthorID == 0 {
		problems = append(problems, fmt.Errorf("%w: author_id is required", ErrInvalidBook))
	}
	if len(problems) > 0 {
		return errors.Join(problems...)
	}

	if _, err := s.authors.Get(ctx, int(b.AuthorID)); err != nil {
		if errors.Is(err, ErrNotFound) {
			return fmt.Errorf("%w: author %d does not exist", ErrInvalidBook, b.AuthorID)
		}
		return err
	}
	return nil
}

func notFound(entity string, err error) error {
	if errors.Is(err, ErrNotFound) {
		return fmt.Errorf("%s %w", entity, ErrNotFound)
	}
	return err
}
