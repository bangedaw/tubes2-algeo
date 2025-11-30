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
	repo        *books.Repository
	lsaText     *pkgText.LSAModel
	lsaDoc      *pkgText.LSAModel
	pcaModel    *pkgImage.PCAModel
}

func NewSearchHandler(repo *books.Repository, lsaText *pkgText.LSAModel, lsaDoc *pkgText.LSAModel, pca *pkgImage.PCAModel) *SearchHandler {
	return &SearchHandler{
		repo:     repo,
		lsaText:  lsaText,
		lsaDoc:   lsaDoc,
		pcaModel: pca,
	}
}

func calculateTitleScore(query, title string) float64 {
	query = strings.ToLower(query)
	title = strings.ToLower(title)
	if query == title {
		return 100.0 
	}
	if strings.Contains(title, query) {
		return 50.0
	}
	return 0.0
}

// SearchText menggunakan lsaText (Title Boosted)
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

	similarIDs, scores, err := h.lsaText.SearchByQuery(req.Query, 100)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "LSA Search failed: " + err.Error()})
		return
	}

    
    finalScores := make(map[string]float64)
	booksMap := make(map[string]books.Book)

	for i, id := range similarIDs {
		if book, ok := h.repo.GetByID(id); ok {
			booksMap[id] = book
			finalScores[id] = (scores[i] * 100) * 0.5
		}
	}

	allBooks := h.repo.Page(1, h.repo.Total())
	for _, book := range allBooks {
		titleScore := calculateTitleScore(req.Query, book.Title)
		if titleScore > 0 {
			currentScore := finalScores[book.ID]
			finalScores[book.ID] = currentScore + (titleScore * 0.8)
			booksMap[book.ID] = book
		}
	}

	type resultItem struct {
		Book  books.Book
		Score float64
	}

	var sortedResults []resultItem
	for id, score := range finalScores {
		if score > 0 {
			sortedResults = append(sortedResults, resultItem{
				Book:  booksMap[id],
				Score: score,
			})
		}
	}

	sort.Slice(sortedResults, func(i, j int) bool {
		return sortedResults[i].Score > sortedResults[j].Score
	})

	limit := req.K
	if limit > len(sortedResults) {
		limit = len(sortedResults)
	}

	finalResponse := make([]gin.H, limit)
	for i := 0; i < limit; i++ {
		item := sortedResults[i]
		finalResponse[i] = gin.H{
			"book":       item.Book,
			"similarity": item.Score,
		}
	}

	c.JSON(http.StatusOK, gin.H{"data": finalResponse})
}

// SearchDocument menggunakan lsaDoc (Pure Content)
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

	similarIDs, scores, err := h.lsaDoc.SearchByQuery(queryContent, k)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "LSA Search failed: " + err.Error()})
		return
	}

	results := make([]gin.H, 0)
	for i, id := range similarIDs {
		book, ok := h.repo.GetByID(id)
		if ok {
			results = append(results, gin.H{
				"book":       book,
				"similarity": scores[i] * 100,
			})
		}
	}

	c.JSON(http.StatusOK, gin.H{"data": results})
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