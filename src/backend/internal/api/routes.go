package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/IRK-23/algeo2-boelangoesonk/internal/api/handlers"
	"github.com/IRK-23/algeo2-boelangoesonk/internal/books"
	pkgImage "github.com/IRK-23/algeo2-boelangoesonk/pkg/image"
	pkgText "github.com/IRK-23/algeo2-boelangoesonk/pkg/text"
)

func RegisterRoutes(router *gin.Engine, repo *books.Repository, lsa *pkgText.LSAModel, pca *pkgImage.PCAModel) {
	bookHandler := handlers.NewBookHandler(repo)
	
	// Handler Recommendation pakai model LSA yang ada (Pure)
	recHandler := handlers.NewRecommendationHandler(repo, lsa) 
	
	// Handler Search pakai model LSA yang ada (Pure)
	searchHandler := handlers.NewSearchHandler(repo, lsa, pca)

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
		searchGroup.POST("/text", searchHandler.SearchText) // Logic baru: Substring Match
		searchGroup.POST("/image", searchHandler.SearchImage)
		searchGroup.POST("/document", searchHandler.SearchDocument)
	}

	router.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"error": "endpoint not found"})
	})
}