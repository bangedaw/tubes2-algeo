package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/IRK-23/algeo2-boelangoesonk/internal/api/handlers"
	"github.com/IRK-23/algeo2-boelangoesonk/internal/books"
)

// RegisterRoutes wires every API endpoint into the Gin router.
func RegisterRoutes(router *gin.Engine, repo *books.Repository) {
	bookHandler := handlers.NewBookHandler(repo)

	apiGroup := router.Group("/api")
	booksGroup := apiGroup.Group("/books")
	{
		booksGroup.GET("", bookHandler.ListBooks)
		booksGroup.GET("/:id", bookHandler.GetBook)
	}

	router.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "endpoint not found",
			"path":    c.Request.URL.Path,
			"message": "Ensure the frontend points to /api/books or /api/books/:id on the Go server.",
		})
	})
}
