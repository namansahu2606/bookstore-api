package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/namansahu2606/bookstore-api/internal/handler"
	"github.com/namansahu2606/bookstore-api/internal/repository"
	"github.com/namansahu2606/bookstore-api/internal/service"
)

func main() {
	repo := repository.NewMemoryBookRepository()
	svc := service.NewBookService(repo)
	books := handler.NewBookHandler(svc)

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
	}

	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
