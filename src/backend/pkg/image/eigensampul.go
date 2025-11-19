package image

import (
	"image"

	"github.com/IRK-23/algeo2-boelangoesonk/pkg/matrix"
)

// ProjectDataset projects the entire training dataset into the eigenspace.
// Calculates coefficients C = Uk^T * X_centered
func (model *PCAModel) ProjectDataset(X *matrix.Matrix) {
	rows, cols := X.Shape()
	XCentered := matrix.New(rows, cols)

	for j := 0; j < cols; j++ {
		col := X.GetCol(j)
		centeredCol := matrix.VectorSub(col, model.MeanVector)
		XCentered.SetCol(j, centeredCol)
	}

	UkT := matrix.Transpose(model.EigenFaces)
	weights := matrix.Multiply(UkT, XCentered)

	model.ProjectedData = weights
}

// ProjectQuery projects a single new image (raw query) into the eigenspace.
// Returns the coefficient vector c_q

func (model *PCAModel) ProjectQuery(img image.Image) []float64 {
	// 1. Preprocess (Resize 200x300 & Grayscale)
	processed := ResizeAndGrayscale(img)
	// 2. Vectorize
	vec := ImageToVector(processed)
	// 3. Normalize: x' = x - μ
	vecCentered := matrix.VectorSub(vec, model.MeanVector)
	// 4. Project: c = Uk^T * x'
	UkT := matrix.Transpose(model.EigenFaces)
	coeffs := matrix.MultiplyVector(UkT, vecCentered)

	return coeffs
}
