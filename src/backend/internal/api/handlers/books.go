package handlers

import (
	"math"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/IRK-23/algeo2-boelangoesonk/internal/books"
)

// BookHandler exposes HTTP handlers for book operations.
type BookHandler struct {
	repo *books.Repository
}

// NewBookHandler returns a new handler backed by the provided repository.
func NewBookHandler(repo *books.Repository) *BookHandler {
	return &BookHandler{repo: repo}
}

// ListBooks responds with a paginated list of books.
func (h *BookHandler) ListBooks(c *gin.Context) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid page parameter"})
		return
	}

	limit, err := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if err != nil || limit <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid limit parameter"})
		return
	}

	totalBooks := h.repo.Total()
	var totalPages int
	if totalBooks > 0 {
		totalPages = int(math.Ceil(float64(totalBooks) / float64(limit)))
	}

	data := h.repo.Page(page, limit)

	c.JSON(http.StatusOK, gin.H{
		"data":       data,
		"page":       page,
		"limit":      limit,
		"total":      totalBooks,
		"totalPages": totalPages,
	})
}

// GetBook responds with a single book by ID.
func (h *BookHandler) GetBook(c *gin.Context) {
	id := c.Param("id")
	book, ok := h.repo.GetByID(id)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "book not found"})
		return
	}

	c.JSON(http.StatusOK, book)
}
