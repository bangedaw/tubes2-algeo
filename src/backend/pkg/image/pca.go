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
	XCentered := matrix.New(rows, cols)
	for j := 0; j < cols; j++ {
		col := X.GetCol(j)
		centeredCol := matrix.VectorSub(col, meanVector)
		XCentered.SetCol(j, centeredCol)
	}

	// 3. Compute SVD on Centered Data
	svdResult, err := matrix.TruncatedSVD(XCentered, k, 30, 1e-5)
	if err != nil {
		return nil, fmt.Errorf("PCA training failed during SVD: %w", err)
	}

	Uk := svdResult.U

	return &PCAModel{MeanVector: meanVector, EigenFaces: Uk}, nil
}
