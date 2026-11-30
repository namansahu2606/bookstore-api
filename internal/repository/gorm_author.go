package repository

import (
	"context"

	"github.com/namansahu2606/bookstore-api/internal/model"
	"gorm.io/gorm"
)

type GormAuthorRepository struct {
	db *gorm.DB
}

func NewGormAuthorRepository(db *gorm.DB) *GormAuthorRepository {
	return &GormAuthorRepository{db: db}
}

func (r *GormAuthorRepository) Create(ctx context.Context, a model.Author) (model.Author, error) {
	a.Model = gorm.Model{}
	a.Books = nil
	if err := r.db.WithContext(ctx).Create(&a).Error; err != nil {
		return model.Author{}, err
	}
	return a, nil
}

func (r *GormAuthorRepository) Get(ctx context.Context, id int) (model.Author, error) {
	var author model.Author
	err := r.db.WithContext(ctx).
		Preload("Books", func(db *gorm.DB) *gorm.DB { return db.Order("books.id") }).
		First(&author, id).Error
	if err != nil {
		return model.Author{}, mapError(err)
	}
	return author, nil
}
