package handlers

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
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

func calculateTitleScore(query, title string) float64 {
	query = strings.ToLower(query)
	title = strings.ToLower(title)
	if query == title {
		return 100.0 
		// sama persis
	}
	if strings.Contains(title, query) {
		return 50.0
		// separuh sama
	}
	return 0.0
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
	// Ambil kandidat lebih banyak (misal 100) untuk di-filter ulang dengan title score
	similarIDs, scores, err := h.lsaModel.SearchByQuery(req.Query, 100)
	if err != nil {
		// Log error tapi jangan langsung fail jika LSA gagal total,
		// kita masih bisa coba title search (opsional, di sini kita return error dulu)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "LSA Search failed: " + err.Error()})
		return
	}

	// 2. Gabungkan Skor (Hybrid)
	finalScores := make(map[string]float64)
	booksMap := make(map[string]books.Book)

	// A. Masukkan skor dari LSA
	for i, id := range similarIDs {
		if book, ok := h.repo.GetByID(id); ok {
			booksMap[id] = book
			// Skor LSA 0-1, kita kali 100. Beri bobot misal 50% (0.5)
			finalScores[id] = (scores[i] * 100) * 0.5
		} else {
			fmt.Printf("[WARN] ID %s from LSA result not found in Repository\n", id)
		}
	}

	// B. Tambahkan Skor Judul (Iterasi manual karena repo kecil, <1000 buku)
	// Repository harus mengekspos data buku.
	// ASUMSI: Kita bisa akses semua buku. Jika repo tidak punya method GetAllBooks,
	// kita bisa implementasikan atau (untuk saat ini) kita gunakan hack akses internal/public field.
	// IDEALNYA: Tambahkan method GetAll() di repository.go.
	// DI SINI: Saya gunakan repo.Page(1, Total()) untuk mendapatkan semua buku.
	allBooks := h.repo.Page(1, h.repo.Total())

	for _, book := range allBooks {
		titleScore := calculateTitleScore(req.Query, book.Title)
		if titleScore > 0 {
			currentScore := finalScores[book.ID]
			// Boost title match (misal bobot 0.8)
			finalScores[book.ID] = currentScore + (titleScore * 0.8)
			booksMap[book.ID] = book
		}
	}

	// 3. Convert Map to Slice & Sort
	type resultItem struct {
		Book  books.Book
		Score float64
	}

	var sortedResults []resultItem
	for id, score := range finalScores {
		if score > 0 { // Hanya ambil yang punya skor
			sortedResults = append(sortedResults, resultItem{
				Book:  booksMap[id],
				Score: score,
			})
		}
	}

	// Sort Descending berdasarkan Score
	sort.Slice(sortedResults, func(i, j int) bool {
		return sortedResults[i].Score > sortedResults[j].Score
	})

	// 4. Limit to K results and Format Response
	limit := req.K
	if limit > len(sortedResults) {
		limit = len(sortedResults)
	}

	finalResponse := make([]gin.H, limit)
	for i := 0; i < limit; i++ {
		item := sortedResults[i]
		finalResponse[i] = gin.H{
			"book":       item.Book,
			"similarity": item.Score, // Skor gabungan
		}
	}

	c.JSON(http.StatusOK, gin.H{"data": finalResponse})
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