package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/namansahu2606/bookstore-api/internal/model"
)

var ErrInvalidAuthor = errors.New("invalid author")

type AuthorRepository interface {
	Create(ctx context.Context, a model.Author) (model.Author, error)
	Get(ctx context.Context, id int) (model.Author, error)
}

type AuthorService struct {
	repo AuthorRepository
}

func NewAuthorService(repo AuthorRepository) *AuthorService {
	return &AuthorService{repo: repo}
}

func (s *AuthorService) Create(ctx context.Context, a model.Author) (model.Author, error) {
	if a.Name == "" {
		return model.Author{}, fmt.Errorf("%w: name is required", ErrInvalidAuthor)
	}
	return s.repo.Create(ctx, a)
}

func (s *AuthorService) Get(ctx context.Context, id int) (model.Author, error) {
	if err := validateID(id); err != nil {
		return model.Author{}, err
	}
	a, err := s.repo.Get(ctx, id)
	return a, notFound("author", err)
}
