package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/IRK-23/algeo2-boelangoesonk/internal/api/handlers"
	"github.com/IRK-23/algeo2-boelangoesonk/internal/books"
	pkgImage "github.com/IRK-23/algeo2-boelangoesonk/pkg/image"
	pkgText "github.com/IRK-23/algeo2-boelangoesonk/pkg/text"
)

// Updated: Menerima 2 model LSA
func RegisterRoutes(router *gin.Engine, repo *books.Repository, lsaText *pkgText.LSAModel, lsaDoc *pkgText.LSAModel, pca *pkgImage.PCAModel) {
	bookHandler := handlers.NewBookHandler(repo)
	
	// Handler Recommendation pakai lsaDoc (Pure) agar rekomendasi lebih relevan ke konten
	recHandler := handlers.NewRecommendationHandler(repo, lsaDoc) 
	
	// Handler Search pakai keduanya
	searchHandler := handlers.NewSearchHandler(repo, lsaText, lsaDoc, pca)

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
		searchGroup.POST("/document", searchHandler.SearchDocument)
	}

	router.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"error": "endpoint not found"})
	})
}