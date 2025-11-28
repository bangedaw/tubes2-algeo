package books

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// Book represents a single book metadata entry sourced from mapper.json.
type Book struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	TextFile  string `json:"text_file"`
	CoverFile string `json:"cover_file"`
}

// Repository keeps all books in-memory for fast pagination and lookups.
type Repository struct {
	books []Book
	byID  map[string]Book
}

// NewRepository loads mapper.json from the provided datasetPath directory.
func NewRepository(datasetPath string) (*Repository, error) {
	resolvedPath, err := resolveDatasetPath(datasetPath)
	if err != nil {
		return nil, err
	}

	mapperPath := filepath.Join(resolvedPath, "mapper.json")
	content, err := os.ReadFile(mapperPath)
	if err != nil {
		return nil, fmt.Errorf("read mapper file: %w", err)
	}

	type rawBook struct {
		Title string `json:"title"`
		Cover string `json:"cover"`
		Text  string `json:"txt"`
	}

	rawEntries := map[string]rawBook{}
	if err := json.Unmarshal(content, &rawEntries); err != nil {
		return nil, fmt.Errorf("unmarshal mapper.json: %w", err)
	}

	items := make([]Book, 0, len(rawEntries))
	for id, entry := range rawEntries {
		items = append(items, Book{
			ID:        id,
			Title:     entry.Title,
			TextFile:  entry.Text,
			CoverFile: entry.Cover,
		})
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].Title == items[j].Title {
			return items[i].ID < items[j].ID
		}
		return items[i].Title < items[j].Title
	})

	repo := &Repository{
		books: items,
		byID:  make(map[string]Book, len(items)),
	}

	for _, item := range items {
		repo.byID[item.ID] = item
	}

	return repo, nil
}

func resolveDatasetPath(datasetPath string) (string, error) {
	candidates := []string{}
	if datasetPath != "" {
		candidates = append(candidates, datasetPath)
	} else {
		candidates = append(candidates,
			"data",
			filepath.Join("..", "data"),
			filepath.Join("..", "..", "data"),
		)
	}

	for _, candidate := range candidates {
		if candidate == "" {
			continue
		}
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate, nil
		}
	}

	return "", fmt.Errorf("unable to locate dataset directory. Checked paths: %v", candidates)
}

// Total returns the total number of books loaded into memory.
func (r *Repository) Total() int {
	return len(r.books)
}

// Page returns a slice of books for the requested page & limit.
func (r *Repository) Page(page, limit int) []Book {
	if page < 1 || limit <= 0 {
		return []Book{}
	}

	start := (page - 1) * limit
	if start >= len(r.books) {
		return []Book{}
	}

	end := start + limit
	if end > len(r.books) {
		end = len(r.books)
	}

	result := make([]Book, end-start)
	copy(result, r.books[start:end])
	return result
}

// GetByID retrieves a book by its identifier.
func (r *Repository) GetByID(id string) (Book, bool) {
	book, ok := r.byID[id]
	return book, ok
}

func (r *Repository) FindByCover(coverFilename string) *Book {
	// Karena kita belum setup map byCover di kode sebelumnya, kita scan manual saja (cukup cepat untuk 542 items)
	// Jika ingin performa O(1), tambahkan map byCover di struct Repository
	for _, b := range r.books {
		if filepath.Base(b.CoverFile) == coverFilename {
			return &b
		}
	}
	return nil
}