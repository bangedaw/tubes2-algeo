package handlers

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/IRK-23/algeo2-boelangoesonk/internal/books"
	pkgImage "github.com/IRK-23/algeo2-boelangoesonk/pkg/image"
	pkgText "github.com/IRK-23/algeo2-boelangoesonk/pkg/text"
)

type SearchHandler struct {
	repo     *books.Repository
	lsaModel *pkgText.LSAModel
	pcaModel *pkgImage.PCAModel
}

func NewSearchHandler(repo *books.Repository, lsa *pkgText.LSAModel, pca *pkgImage.PCAModel) *SearchHandler {
	return &SearchHandler{
		repo:     repo,
		lsaModel: lsa,
		pcaModel: pca,
	}
}

// SearchText handles search by query string using LSA
func (h *SearchHandler) SearchText(c *gin.Context) {
	var req struct {
		Query string `json:"query"`
		K     int    `json:"k"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.K <= 0 {
		req.K = 10 
	}

	// 1. Get Similar Document IDs from LSA
	similarIDs, scores, err := h.lsaModel.SearchByQuery(req.Query, req.K)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "LSA Search failed: " + err.Error()})
		return
	}

	// 2. Map IDs to Book Objects
	results := make([]gin.H, 0)
	
	for i, id := range similarIDs {
		// Debug log untuk memastikan ID ditemukan di Repo
		book, ok := h.repo.GetByID(id) 
		if ok {
			results = append(results, gin.H{
				"book":       book,
				"similarity": scores[i] * 100, 
			})
		} else {
			// Jika ID dari LSA tidak ada di Repo, print error di server logs
			fmt.Printf("[WARN] ID %s from LSA result not found in Repository\n", id)
		}
	}

	c.JSON(http.StatusOK, gin.H{"data": results})
}

// SearchImage handles search by uploaded image using PCA
func (h *SearchHandler) SearchImage(c *gin.Context) {
	file, _, err := c.Request.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Image file is required"})
		return
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid image format"})
		return
	}

	kStr := c.DefaultPostForm("k", "10")
	k, _ := strconv.Atoi(kStr)
	if k <= 0 { k = 10 }

	queryCoeffs := h.pcaModel.ProjectQuery(img)
	matches := h.pcaModel.FindSimilarImages(queryCoeffs, k)

	results := make([]gin.H, 0)
	
	for _, match := range matches {
		bookFound := h.repo.FindByCover(match.Filename)
		
		if bookFound != nil {
			results = append(results, gin.H{
				"book":       bookFound,
				"similarity": match.Similarity,
				"distance":   match.Distance,
			})
		}
	}

	c.JSON(http.StatusOK, gin.H{"data": results})
}