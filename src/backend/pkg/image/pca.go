package image

import (
	"fmt"

	"github.com/IRK-23/algeo2-boelangoesonk/pkg/matrix"
)

// PCAModel stores the state required for projecting new images and retrieval.
type PCAModel struct {
	MeanVector    []float64      // Average image vector (μ)
	EigenFaces    *matrix.Matrix // Top k eigenvectors (Uk)
	ProjectedData *matrix.Matrix // Dataset projected into eigenspace (Weights)
	Filenames     []string
}

// TrainPCA computes the PCA components from the data matrix X.
// X is d x N (features x samples).
// k is the number of principal components to keep.
func TrainPCA(X *matrix.Matrix, k int) (*PCAModel, error) {
	rows, cols := X.Shape() // d, N

	// 1. Calculate Mean Vector (μ)
	meanVector := matrix.ComputeRowMeans(X)

	// 2. Normalize Data: Center the data (X' = X - μ)
	for j := 0; j < cols; j++ {
		for i := 0; i < rows; i++ {
			val := X.At(i, j) - meanVector[i]
			X.Set(i, j, val)
		}
	}

	// 3. Compute SVD on Centered Data
	svdResult, err := matrix.TruncatedSVD(X, k, 30, 1e-5)
	if err != nil {
		return nil, fmt.Errorf("PCA training failed during SVD: %w", err)
	}

	Uk := svdResult.U
	UkT := matrix.Transpose(Uk)
	projectedData := matrix.Multiply(UkT, X)

	return &PCAModel{MeanVector: meanVector, EigenFaces: Uk, ProjectedData: projectedData}, nil
}
