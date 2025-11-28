package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/IRK-23/algeo2-boelangoesonk/internal/api/handlers"
	"github.com/IRK-23/algeo2-boelangoesonk/internal/books"
	pkgImage "github.com/IRK-23/algeo2-boelangoesonk/pkg/image"
	pkgText "github.com/IRK-23/algeo2-boelangoesonk/pkg/text"
)

// RegisterRoutes sekarang menerima model juga
func RegisterRoutes(router *gin.Engine, repo *books.Repository, lsa *pkgText.LSAModel, pca *pkgImage.PCAModel) {
	bookHandler := handlers.NewBookHandler(repo)
	searchHandler := handlers.NewSearchHandler(repo, lsa, pca)
	recHandler := handlers.NewRecommendationHandler(repo, lsa)

	apiGroup := router.Group("/api")
	
	// Books
	booksGroup := apiGroup.Group("/books")
	{
		booksGroup.GET("", bookHandler.ListBooks)
		booksGroup.GET("/:id", bookHandler.GetBook)
		booksGroup.GET("/:id/recommendations", recHandler.GetRecommendations)
	}

	// Search
	searchGroup := apiGroup.Group("/search")
	{
		searchGroup.POST("/text", searchHandler.SearchText)
		searchGroup.POST("/image", searchHandler.SearchImage)
	}

	router.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"error": "endpoint not found"})
	})
}