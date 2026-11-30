package repository

import (
	"context"
	"errors"

	"github.com/namansahu2606/bookstore-api/internal/model"
	"github.com/namansahu2606/bookstore-api/internal/service"
	"gorm.io/gorm"
)

type GormBookRepository struct {
	db *gorm.DB
}

func NewGormBookRepository(db *gorm.DB) *GormBookRepository {
	return &GormBookRepository{db: db}
}

func (r *GormBookRepository) List(ctx context.Context, author string) ([]model.Book, error) {
	books := []model.Book{}
	q := r.db.WithContext(ctx).Joins("Author").Order("books.id")
	if author != "" {
		q = q.Where(`LOWER("Author"."name") = LOWER(?)`, author)
	}
	if err := q.Find(&books).Error; err != nil {
		return nil, err
	}
	return books, nil
}

func (r *GormBookRepository) Get(ctx context.Context, id int) (model.Book, error) {
	var book model.Book
	err := r.db.WithContext(ctx).Preload("Author").First(&book, id).Error
	if err != nil {
		return model.Book{}, mapError(err)
	}
	return book, nil
}

func (r *GormBookRepository) Create(ctx context.Context, b model.Book) (model.Book, error) {
	b.Model = gorm.Model{}
	b.Author = nil
	if err := r.db.WithContext(ctx).Create(&b).Error; err != nil {
		return model.Book{}, err
	}
	return r.Get(ctx, int(b.ID))
}

func (r *GormBookRepository) Update(ctx context.Context, id int, b model.Book) (model.Book, error) {
	var existing model.Book
	if err := r.db.WithContext(ctx).First(&existing, id).Error; err != nil {
		return model.Book{}, mapError(err)
	}

	err := r.db.WithContext(ctx).Model(&existing).
		Select("Title", "Year", "AuthorID").
		Updates(model.Book{Title: b.Title, Year: b.Year, AuthorID: b.AuthorID}).Error
	if err != nil {
		return model.Book{}, err
	}
	return r.Get(ctx, id)
}

func (r *GormBookRepository) Delete(ctx context.Context, id int) error {
	res := r.db.WithContext(ctx).Delete(&model.Book{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return service.ErrNotFound
	}
	return nil
}

func mapError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return service.ErrNotFound
	}
	return err
}
