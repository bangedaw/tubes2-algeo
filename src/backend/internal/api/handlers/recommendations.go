package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/IRK-23/algeo2-boelangoesonk/internal/books"
	pkgText "github.com/IRK-23/algeo2-boelangoesonk/pkg/text"
)

type RecommendationHandler struct {
	repo     *books.Repository
	lsaModel *pkgText.LSAModel
}

func NewRecommendationHandler(repo *books.Repository, lsa *pkgText.LSAModel) *RecommendationHandler {
	return &RecommendationHandler{repo: repo, lsaModel: lsa}
}

func (h *RecommendationHandler) GetRecommendations(c *gin.Context) {
	id := c.Param("id")
	
	// Validasi ID buku ada di repo
	if _, ok := h.repo.GetByID(id); !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
		return
	}

	kStr := c.DefaultQuery("k", "5")
	k, _ := strconv.Atoi(kStr)

	// Cari dokumen mirip menggunakan LSA (Item-to-Item Collaborative Filtering based on Content)
	similarIDs, scores, err := h.lsaModel.FindSimilarDocuments(id, k)
	if err != nil {
		// Fallback jika ID tidak ada di LSA model (misal data baru)
		c.JSON(http.StatusOK, gin.H{"data": []interface{}{}}) 
		return
	}

	var results []gin.H
	for i, simID := range similarIDs {
		if book, ok := h.repo.GetByID(simID); ok {
			results = append(results, gin.H{
				"book":       book,
				"similarity": scores[i] * 100,
			})
		}
	}

	c.JSON(http.StatusOK, gin.H{"data": results})
}