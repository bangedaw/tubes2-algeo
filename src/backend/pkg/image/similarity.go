package image

import (
	"math"
	"sort"

	"github.com/IRK-23/algeo2-boelangoesonk/pkg/matrix"
)

// SearchResult represents a single match result.
type SearchResult struct {
	Filename   string  `json:"filename"`
	Distance   float64 `json:"distance"`
	Similarity float64 `json:"similarity"`
}

// FindSimilarImages finds the top N most similar images to the query vector.
// Uses Euclidean distance between coefficient vectors
func (model *PCAModel) FindSimilarImages(queryCoeffs []float64, topN int) []SearchResult {
	numImages := model.ProjectedData.Cols()
	results := make([]SearchResult, numImages)

	for i := 0; i < numImages; i++ {
		dbCoeffs := model.ProjectedData.GetCol(i)

		dist := matrix.EuclideanDistance(queryCoeffs, dbCoeffs)

		scaleFactor := 50000.0
		similarityScore := math.Exp(-dist/scaleFactor) * 100.0

		if similarityScore < 0 {
			similarityScore = 0
		}

		filename := ""
		if i < len(model.Filenames) {
			filename = model.Filenames[i]
		}

		results[i] = SearchResult{
			Filename:   filename,
			Distance:   dist,
			Similarity: similarityScore,
		}
	}
	// Sort by Distance Ascending
	sort.Slice(results, func(i, j int) bool {
		return results[i].Similarity > results[j].Similarity
	})

	if topN > len(results) {
		topN = len(results)
	}

	return results[:topN]
}
