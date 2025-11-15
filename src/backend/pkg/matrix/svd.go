package matrix

import (
	"fmt"
	"math"
	"sort"
)

// SVDResult stores the result of Singular Value Decomposition
// A = U * Σ * V^T
type SVDResult struct {
	U              *Matrix   // Left singular vectors (m x m) or (m x k) for reduced
	S              []float64 // Singular values (sorted descending)
	V              *Matrix   // Right singular vectors (n x n) or (n x k) for reduced
	SingularMatrix *Matrix   // Diagonal matrix Σ for convenience
}

// SVD performs full Singular Value Decomposition using eigendecomposition
// Returns A = U * Σ * V^T where:
// - U: m x m orthogonal matrix (left singular vectors)
// - Σ: m x n diagonal matrix (singular values on diagonal)
// - V: n x n orthogonal matrix (right singular vectors)
func SVD(a *Matrix, maxIter int, tolerance float64) (*SVDResult, error) {
	m := a.rows
	n := a.cols

	// Determine which approach is more efficient
	if m >= n {
		// Compute A^T * A (n x n) - smaller for tall matrices
		return svdViaATA(a, maxIter, tolerance, false)
	} else {
		// Compute A * A^T (m x m) - smaller for wide matrices
		return svdViaAAT(a, maxIter, tolerance, false)
	}
}

// TruncatedSVD computes truncated (reduced) SVD with k largest singular values
// This is CRITICAL for LSA and PCA to reduce dimensionality
func TruncatedSVD(a *Matrix, k int, maxIter int, tolerance float64) (*SVDResult, error) {
	if k <= 0 {
		return nil, fmt.Errorf("k must be positive, got %d", k)
	}

	m := a.rows
	n := a.cols

	if k > min(m, n) {
		k = min(m, n)
	}

	// First compute full or partial SVD
	var result *SVDResult
	var err error

	if m >= n {
		result, err = svdViaATA(a, maxIter, tolerance, false)
	} else {
		result, err = svdViaAAT(a, maxIter, tolerance, false)
	}

	if err != nil {
		return nil, err
	}

	// Truncate to k components
	result.U = result.U.SubMatrix(0, m, 0, k)
	result.S = result.S[:k]
	result.V = result.V.SubMatrix(0, n, 0, k)
	result.SingularMatrix = Diagonal(result.S)

	return result, nil
}

// svdViaATA computes SVD by eigendecomposition of A^T * A
// A^T * A = V * Σ² * V^T
// Then U = A * V * Σ^(-1)
func svdViaATA(a *Matrix, maxIter int, tolerance float64, reduced bool) (*SVDResult, error) {
	m := a.rows
	n := a.cols

	// Step 1: Compute A^T * A (n x n, symmetric positive semi-definite)
	ata := Multiply(Transpose(a), a)

	// Step 2: Eigendecomposition of A^T * A
	// Eigenvalues are σ², eigenvectors are columns of V
	eigenResult, err := EigenDecompositionSorted(ata, maxIter, tolerance)
	if err != nil {
		return nil, fmt.Errorf("eigendecomposition failed: %v", err)
	}

	// Step 3: Compute singular values (σ = sqrt(λ))
	singularValues := make([]float64, n)
	for i := 0; i < n; i++ {
		// Ensure non-negative (numerical errors might give small negative values)
		singularValues[i] = math.Sqrt(math.Max(0, eigenResult.Values[i]))
	}

	// V is directly from eigenvectors
	v := eigenResult.Vectors

	// Step 4: Compute U = A * V * Σ^(-1)
	u := New(m, n)
	for j := 0; j < n; j++ {
		if singularValues[j] > tolerance {
			// u_j = (A * v_j) / σ_j
			vj := v.GetCol(j)
			uj := MultiplyVector(a, vj)

			// Normalize by singular value
			for i := 0; i < m; i++ {
				uj[i] /= singularValues[j]
			}

			u.SetCol(j, uj)
		} else {
			// For zero singular values, set corresponding u column to zero
			// (or could use Gram-Schmidt to make it orthogonal)
			uj := make([]float64, m)
			u.SetCol(j, uj)
		}
	}

	// If full SVD requested and m > n, extend U to be m x m
	if !reduced && m > n {
		u = extendOrthogonalMatrix(u, m)
	}

	return &SVDResult{
		U:              u,
		S:              singularValues,
		V:              v,
		SingularMatrix: makeSigma(m, n, singularValues),
	}, nil
}

func makeSigma(m, n int, values []float64) *Matrix {
	sigma := New(m, n) // Buat matriks m x n
	k := len(values)
	for i := 0; i < k; i++ {
		if i < m && i < n { // Pastikan tidak out of bounds
			sigma.Set(i, i, values[i])
		}
	}
	return sigma
}

// svdViaAAT computes SVD by eigendecomposition of A * A^T
// A * A^T = U * Σ² * U^T
// Then V = A^T * U * Σ^(-1)
func svdViaAAT(a *Matrix, maxIter int, tolerance float64, reduced bool) (*SVDResult, error) {
	m := a.rows
	n := a.cols

	// Step 1: Compute A * A^T (m x m, symmetric positive semi-definite)
	aat := Multiply(a, Transpose(a))

	// Step 2: Eigendecomposition of A * A^T
	// Eigenvalues are σ², eigenvectors are columns of U
	eigenResult, err := EigenDecompositionSorted(aat, maxIter, tolerance)
	if err != nil {
		return nil, fmt.Errorf("eigendecomposition failed: %v", err)
	}

	// Step 3: Compute singular values (σ = sqrt(λ))
	singularValues := make([]float64, m)
	for i := 0; i < m; i++ {
		singularValues[i] = math.Sqrt(math.Max(0, eigenResult.Values[i]))
	}

	// U is directly from eigenvectors
	u := eigenResult.Vectors

	// Step 4: Compute V = A^T * U * Σ^(-1)
	v := New(n, m)
	for j := 0; j < m; j++ {
		if singularValues[j] > tolerance {
			// v_j = (A^T * u_j) / σ_j
			uj := u.GetCol(j)
			vj := MultiplyVector(Transpose(a), uj)

			// Normalize by singular value
			for i := 0; i < n; i++ {
				vj[i] /= singularValues[j]
			}

			v.SetCol(j, vj)
		} else {
			// For zero singular values, set corresponding v column to zero
			vj := make([]float64, n)
			v.SetCol(j, vj)
		}
	}

	// If full SVD requested and n > m, extend V to be n x n
	if !reduced && n > m {
		v = extendOrthogonalMatrix(v, n)
	}

	return &SVDResult{
		U:              u,
		S:              singularValues,
		V:              v,
		SingularMatrix: makeSigma(m, n, singularValues),
	}, nil
}

// extendOrthogonalMatrix extends a matrix with orthonormal columns to be square
// using Gram-Schmidt orthogonalization
func extendOrthogonalMatrix(q *Matrix, targetSize int) *Matrix {
	currentCols := q.cols
	if currentCols >= targetSize {
		return q
	}

	extended := New(targetSize, targetSize)

	// Copy existing columns
	for j := 0; j < currentCols; j++ {
		col := q.GetCol(j)
		extended.SetCol(j, col)
	}

	// Add orthonormal columns
	for j := currentCols; j < targetSize; j++ {
		// Start with standard basis vector
		col := make([]float64, targetSize)
		col[j] = 1.0

		// Orthogonalize against existing columns using Gram-Schmidt
		for i := 0; i < j; i++ {
			qi := extended.GetCol(i)
			proj := dotProduct(qi, col)
			for k := 0; k < targetSize; k++ {
				col[k] -= proj * qi[k]
			}
		}

		// Normalize
		norm := vectorNorm(col)
		if norm > 1e-15 {
			for k := 0; k < targetSize; k++ {
				col[k] /= norm
			}
		}

		extended.SetCol(j, col)
	}

	return extended
}

// Reconstruct recreates the original matrix from SVD: A ≈ U * Σ * V^T
func (svd *SVDResult) Reconstruct() *Matrix {
	// U * Σ * V^T = sum over k: σ_k * (u_k * v_k^T)
	m := svd.U.Rows()
	n := svd.V.Rows()
	result := New(m, n)

	for k := 0; k < len(svd.S); k++ {
		uk := svd.U.GetCol(k)
		vk := svd.V.GetCol(k)
		sigma := svd.S[k]

		for i := 0; i < m; i++ {
			for j := 0; j < n; j++ {
				result.data[i*result.stride+j] += sigma * uk[i] * vk[j]
			}
		}
	}
	return result
}

// ReconstructWithK recreates approximation using only first k singular values
// A_k = U_k * Σ_k * V_k^T (Low-rank approximation)
func (svd *SVDResult) ReconstructWithK(k int) *Matrix {
	if k > len(svd.S) {
		k = len(svd.S)
	}

	// Extract first k columns of U and V
	uk := svd.U.SubMatrix(0, svd.U.Rows(), 0, k)
	vk := svd.V.SubMatrix(0, svd.V.Rows(), 0, k)
	sigmak := Diagonal(svd.S[:k])

	// U_k * Σ_k * V_k^T
	sigmaVT := Multiply(sigmak, Transpose(vk))
	return Multiply(uk, sigmaVT)
}

// Rank returns the numerical rank (number of singular values > tolerance)
func (svd *SVDResult) Rank(tolerance float64) int {
	rank := 0
	for _, s := range svd.S {
		if s > tolerance {
			rank++
		}
	}
	return rank
}

// ConditionNumber returns the condition number (ratio of largest to smallest singular value)
func (svd *SVDResult) ConditionNumber() float64 {
	if len(svd.S) == 0 {
		return math.Inf(1)
	}

	smallest := svd.S[len(svd.S)-1]
	if smallest < 1e-15 {
		return math.Inf(1)
	}

	return svd.S[0] / smallest
}

// FrobeniusNormError computes ||A - A_k||_F for rank-k approximation
func (svd *SVDResult) FrobeniusNormError(k int) float64 {
	if k >= len(svd.S) {
		return 0
	}

	sumSquares := 0.0
	for i := k; i < len(svd.S); i++ {
		sumSquares += svd.S[i] * svd.S[i]
	}

	return math.Sqrt(sumSquares)
}

// VarianceExplained returns the proportion of variance explained by first k components
// Used in PCA to determine how many components to keep
func (svd *SVDResult) VarianceExplained(k int) float64 {
	if k > len(svd.S) {
		k = len(svd.S)
	}

	totalVar := 0.0
	for _, s := range svd.S {
		totalVar += s * s
	}

	if totalVar < 1e-15 {
		return 0
	}

	kVar := 0.0
	for i := 0; i < k; i++ {
		kVar += svd.S[i] * svd.S[i]
	}

	return kVar / totalVar
}

// CumulativeVarianceExplained returns array of cumulative variance explained
func (svd *SVDResult) CumulativeVarianceExplained() []float64 {
	n := len(svd.S)
	cumulative := make([]float64, n)

	totalVar := 0.0
	for _, s := range svd.S {
		totalVar += s * s
	}

	if totalVar < 1e-15 {
		return cumulative
	}

	sum := 0.0
	for i := 0; i < n; i++ {
		sum += svd.S[i] * svd.S[i]
		cumulative[i] = sum / totalVar
	}

	return cumulative
}

// VerifySVD verifies that U*Σ*V^T ≈ A and that U, V are orthogonal
func VerifySVD(a *Matrix, svd *SVDResult, tolerance float64) error {
	// Check reconstruction error
	reconstructed := svd.Reconstruct()
	errorNorm := FrobeniusNorm(Sub(a, reconstructed))

	if errorNorm > tolerance {
		return fmt.Errorf("reconstruction error too large: %.2e > %.2e", errorNorm, tolerance)
	}

	// Check U orthogonality: U^T * U ≈ I
	utu := Multiply(Transpose(svd.U), svd.U)
	identity := Identity(svd.U.Cols())
	uError := FrobeniusNorm(Sub(utu, identity))

	if uError > tolerance {
		return fmt.Errorf("matrix U not orthogonal, error: %.2e", uError)
	}

	// Check V orthogonality: V^T * V ≈ I
	vtv := Multiply(Transpose(svd.V), svd.V)
	identity = Identity(svd.V.Cols())
	vError := FrobeniusNorm(Sub(vtv, identity))

	if vError > tolerance {
		return fmt.Errorf("matrix V not orthogonal, error: %.2e", vError)
	}

	return nil
}

// CompactSVD returns the compact SVD (only non-zero singular values)
func CompactSVD(a *Matrix, maxIter int, tolerance float64) (*SVDResult, error) {
	// First compute full SVD
	result, err := SVD(a, maxIter, tolerance)
	if err != nil {
		return nil, err
	}

	// Find number of non-zero singular values
	k := 0
	for _, s := range result.S {
		if s > tolerance {
			k++
		} else {
			break // Singular values are sorted descending
		}
	}

	if k == 0 {
		return nil, fmt.Errorf("matrix has no non-zero singular values")
	}

	// Truncate to k
	result.U = result.U.SubMatrix(0, result.U.Rows(), 0, k)
	result.S = result.S[:k]
	result.V = result.V.SubMatrix(0, result.V.Rows(), 0, k)
	result.SingularMatrix = Diagonal(result.S)

	return result, nil
}

// PseudoInverse computes the Moore-Penrose pseudoinverse using SVD
// A^+ = V * Σ^+ * U^T where Σ^+ has 1/σ for non-zero σ
func PseudoInverse(a *Matrix, maxIter int, tolerance float64) (*Matrix, error) {
	svd, err := SVD(a, maxIter, tolerance)
	if err != nil {
		return nil, err
	}

	// Create Σ^+ (inverse of singular values)
	sigmaInv := make([]float64, len(svd.S))
	for i, s := range svd.S {
		if s > tolerance {
			sigmaInv[i] = 1.0 / s
		} else {
			sigmaInv[i] = 0.0
		}
	}

	// Build diagonal matrix
	m := svd.U.Rows()
	n := svd.V.Rows()
	sigmaPlusMatrix := New(n, m) // Note: transposed dimensions

	for i := 0; i < min(n, m); i++ {
		if i < len(sigmaInv) {
			sigmaPlusMatrix.data[i*sigmaPlusMatrix.stride+i] = sigmaInv[i]
		}
	}

	// A^+ = V * Σ^+ * U^T
	temp := Multiply(svd.V, sigmaPlusMatrix)
	return Multiply(temp, Transpose(svd.U)), nil
}

// LowRankApproximation creates rank-k approximation of matrix
// Useful for dimensionality reduction
func LowRankApproximation(a *Matrix, k int, maxIter int, tolerance float64) (*Matrix, error) {
	svd, err := TruncatedSVD(a, k, maxIter, tolerance)
	if err != nil {
		return nil, err
	}

	return svd.Reconstruct(), nil
}

// SVDSolve solves Ax = b using SVD (least squares solution if overdetermined)
func SVDSolve(a *Matrix, b []float64, maxIter int, tolerance float64) ([]float64, error) {
	if a.rows != len(b) {
		return nil, fmt.Errorf("dimension mismatch: A has %d rows, b has %d elements", a.rows, len(b))
	}

	// Compute pseudoinverse
	aPinv, err := PseudoInverse(a, maxIter, tolerance)
	if err != nil {
		return nil, err
	}

	// x = A^+ * b
	return MultiplyVector(aPinv, b), nil
}

// SingularValuePair represents a singular value with its left and right vectors
type SingularValuePair struct {
	SingularValue float64
	LeftVector    []float64
	RightVector   []float64
}

// GetTopKSingularPairs returns the top k singular value triplets
func (svd *SVDResult) GetTopKSingularPairs(k int) []SingularValuePair {
	if k > len(svd.S) {
		k = len(svd.S)
	}

	pairs := make([]SingularValuePair, k)
	for i := 0; i < k; i++ {
		pairs[i] = SingularValuePair{
			SingularValue: svd.S[i],
			LeftVector:    svd.U.GetCol(i),
			RightVector:   svd.V.GetCol(i),
		}
	}

	return pairs
}

// SortSingularValues sorts singular values and corresponding vectors in descending order
func (svd *SVDResult) SortSingularValues() {
	n := len(svd.S)

	// Create index array
	indices := make([]int, n)
	for i := 0; i < n; i++ {
		indices[i] = i
	}

	// Sort indices by singular value (descending)
	sort.Slice(indices, func(i, j int) bool {
		return svd.S[indices[i]] > svd.S[indices[j]]
	})

	// Reorder singular values
	sortedS := make([]float64, n)
	for i, idx := range indices {
		sortedS[i] = svd.S[idx]
	}
	svd.S = sortedS

	// Reorder U columns
	sortedU := New(svd.U.Rows(), svd.U.Cols())
	for i, idx := range indices {
		col := svd.U.GetCol(idx)
		sortedU.SetCol(i, col)
	}
	svd.U = sortedU

	// Reorder V columns
	sortedV := New(svd.V.Rows(), svd.V.Cols())
	for i, idx := range indices {
		col := svd.V.GetCol(idx)
		sortedV.SetCol(i, col)
	}
	svd.V = sortedV

	// Update singular matrix
	svd.SingularMatrix = Diagonal(svd.S)
}

// TotalVariance returns the total variance (sum of squared singular values)
func (svd *SVDResult) TotalVariance() float64 {
	total := 0.0
	for _, s := range svd.S {
		total += s * s
	}
	return total
}
