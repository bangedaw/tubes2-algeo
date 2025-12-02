package handlers

import (
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/IRK-23/algeo2-boelangoesonk/internal/books"
	pkgImage "github.com/IRK-23/algeo2-boelangoesonk/pkg/image"
	pkgText "github.com/IRK-23/algeo2-boelangoesonk/pkg/text"
)

type SearchHandler struct {
	repo	 *books.Repository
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

// SearchText handles simple title substring matching
func (h *SearchHandler) SearchText(c *gin.Context) {
	var req struct {
		Query string `json:"query"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	query := strings.ToLower(req.Query)
	var results []gin.H

	// Iterasi semua buku di repository
	allBooks := h.repo.Page(1, h.repo.Total())
	
	for _, book := range allBooks {
		titleLower := strings.ToLower(book.Title)
		
		// Cek Substring
		if strings.Contains(titleLower, query) {
			results = append(results, gin.H{
				"book":       book,
				"similarity": 100.0,
			})
		}
	}

	// Jika tidak ada hasil
	if len(results) == 0 {
		results = []gin.H{} // Empty array, not null
	}

	c.JSON(http.StatusOK, gin.H{"data": results})
}

// SearchDocument menggunakan LSA (Pure Content)
func (h *SearchHandler) SearchDocument(c *gin.Context) {
	fileHeader, err := c.FormFile("document")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Document file is required"})
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to open file"})
		return
	}
	defer file.Close()

	contentBytes, err := io.ReadAll(file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read file content"})
		return
	}
	queryContent := string(contentBytes)

	kStr := c.DefaultPostForm("k", "10")
	k, _ := strconv.Atoi(kStr)
	if k <= 0 { k = 10 }

	// Gunakan LSA Model (Pure)
	similarIDs, scores, err := h.lsaModel.SearchByQuery(queryContent, k)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "LSA Search failed: " + err.Error()})
		return
	}

	// Mapping hasil
	type resultItem struct {
		Book  books.Book
		Score float64
	}
	var candidates []resultItem

	for i, id := range similarIDs {
		book, ok := h.repo.GetByID(id)
		if ok {
			candidates = append(candidates, resultItem{
				Book:  book,
				Score: scores[i] * 100,
			})
		}
	}

	sort.Slice(candidates, func(i, j int) bool {
		diff := candidates[i].Score - candidates[j].Score
		if diff > 0.00001 {
			return true
		}
		if diff < -0.00001 {
			return false
		}
		return candidates[i].Book.Title < candidates[j].Book.Title
	})

	finalResponse := make([]gin.H, len(candidates))
	for i, item := range candidates {
		finalResponse[i] = gin.H{
			"book":       item.Book,
			"similarity": item.Score,
		}
	}

	c.JSON(http.StatusOK, gin.H{"data": finalResponse})
}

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