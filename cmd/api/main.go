package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/namansahu2606/bookstore-api/internal/database"
	"github.com/namansahu2606/bookstore-api/internal/handler"
	"github.com/namansahu2606/bookstore-api/internal/model"
	"github.com/namansahu2606/bookstore-api/internal/repository"
	"github.com/namansahu2606/bookstore-api/internal/service"
)

func main() {
	db, err := database.Connect(database.DSNFromEnv())
	if err != nil {
		log.Fatal(err)
	}
	log.Println("connected to database")

	if err := db.AutoMigrate(&model.Author{}, &model.Book{}); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	log.Println("migrated authors and books tables")

	bookRepo := repository.NewGormBookRepository(db)
	authorRepo := repository.NewGormAuthorRepository(db)

	bookSvc := service.NewBookService(bookRepo, authorRepo)
	authorSvc := service.NewAuthorService(authorRepo)

	books := handler.NewBookHandler(bookSvc)
	authors := handler.NewAuthorHandler(authorSvc)

	r := gin.Default()

	r.GET("/ping", handler.Ping)

	v1 := r.Group("/api/v1")
	v1.Use(handler.RequestTimer())
	{
		v1.GET("/books", books.List)
		v1.GET("/books/:id", books.Get)
		v1.POST("/books", books.Create)
		v1.PUT("/books/:id", books.Update)
		v1.DELETE("/books/:id", books.Delete)

		v1.POST("/authors", authors.Create)
		v1.GET("/authors/:id", authors.Get)
	}

	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
