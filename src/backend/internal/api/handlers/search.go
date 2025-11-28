package handlers

import (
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
		req.K = 10 // Default K
	}

	// 1. Get Similar Document IDs from LSA
	// Note: LSA model returns filenames/IDs
	similarIDs, scores, err := h.lsaModel.SearchByQuery(req.Query, req.K)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "LSA Search failed: " + err.Error()})
		return
	}

	// 2. Map IDs to Book Objects
	var results []gin.H
	for i, id := range similarIDs {
		// Clean ID if necessary (e.g. remove .txt extension if repo uses filenames)
		// Assuming repo uses exact filename from mapper.json
		book, ok := h.repo.GetByID(id) 
		if ok {
			results = append(results, gin.H{
				"book":       book,
				"similarity": scores[i] * 100, // Convert 0-1 to percent
			})
		}
	}

	c.JSON(http.StatusOK, gin.H{"data": results})
}

// SearchImage handles search by uploaded image using PCA
func (h *SearchHandler) SearchImage(c *gin.Context) {
	// 1. Read Uploaded File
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

	// 2. Project & Search using PCA
	queryCoeffs := h.pcaModel.ProjectQuery(img)
	matches := h.pcaModel.FindSimilarImages(queryCoeffs, k)

	// 3. Map to Books
	var results []gin.H
	for _, match := range matches {
		// Match.Filename biasanya nama file gambar (cover_xyz.jpg)
		// Kita perlu cari buku yang punya cover tersebut.
		// Karena repo.GetByID melookup berdasarkan ID (keys di mapper.json), 
		// kita perlu strategi lookup. 
		// ASUMSI: ID di mapper.json sama dengan nama file txt atau key unik.
		// Jika Repository belum punya method FindByCover, kita iterasi manual atau tambah method.
		// Untuk efisiensi, kita asumsikan ID buku bisa dilacak, atau kita cari manual di repo:
		
		// Fallback: Iterasi repo (lambat untuk dataset besar, tapi oke untuk 500 buku)
		// Idealnya Repository punya map[CoverFilename]Book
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