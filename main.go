package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})

	books := &BookHandler{store: NewStore()}

	v1 := r.Group("/api/v1")
	v1.Use(RequestTimer())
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
