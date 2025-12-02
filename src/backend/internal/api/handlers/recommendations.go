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
	return &RecommendationHandler{
		repo:     repo,
		lsaModel: lsa,
	}
}

func (h *RecommendationHandler) GetRecommendations(c *gin.Context) {
	id := c.Param("id")
	
	kStr := c.DefaultQuery("k", "5")
	k, err := strconv.Atoi(kStr)
	if err != nil || k <= 0 {
		k = 5
	}

	if _, ok := h.repo.GetByID(id); !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "book not found"})
		return
	}

	// Gunakan LSA Model (Pure Content) untuk mencari kemiripan
	similarIDs, scores, err := h.lsaModel.FindSimilarDocuments(id, k)
	if err != nil {
		// Jika dokumen tidak ada di LSA index (misal data baru), return empty
		c.JSON(http.StatusOK, gin.H{"data": []gin.H{}})
		return
	}

	results := make([]gin.H, 0)
	for i, matchID := range similarIDs {
		if book, ok := h.repo.GetByID(matchID); ok {
			results = append(results, gin.H{
				"book":       book,
				"similarity": scores[i] * 100,
			})
		}
	}

	c.JSON(http.StatusOK, gin.H{"data": results})
}