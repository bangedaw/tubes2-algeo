package matrix

import (
	"fmt"
	"math"
	"math/rand"
	"time"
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
func SVD(a *Matrix, maxIter int, tolerance float64) (*SVDResult, error) {
	m := a.rows
	n := a.cols

	if m >= n {
		return svdViaATA(a, n, maxIter, tolerance, false)
	} else {
		return svdViaAAT(a, m, maxIter, tolerance, false)
	}
}

// TruncatedSVD computes truncated (reduced) SVD with k largest singular values
// OPTIMIZED: Smart switching between Randomized SVD and Covariance Method
func TruncatedSVD(a *Matrix, k int, maxIter int, tolerance float64) (*SVDResult, error) {
	if k <= 0 {
		return nil, fmt.Errorf("k must be positive, got %d", k)
	}

	m := a.rows
	n := a.cols

	if k > min(m, n) {
		k = min(m, n)
	}

	isSkinny := float64(m) > 5.0*float64(n)
	isFat := float64(n) > 5.0*float64(m)

	useRSVD := !isSkinny && !isFat && (m*n > 500000) && (k < min(m, n)/2)

	if useRSVD {
		return RandomizedSVD(a, k, 5)
	}

	if m >= n {
		return svdViaATA(a, k, maxIter, tolerance, true)
	} else {
		return svdViaAAT(a, k, maxIter, tolerance, true)
	}
}

// RandomizedSVD implements the probabilistic algorithm for low-rank matrix approximation.
// Steps:
// 1. Random Projection: Y = A * Omega
// 2. QR Decomposition: Q, R = QR(Y) -> Q is orthonormal basis for range(A)
// 3. Projection to small matrix: B = Q^T * A
// 4. SVD on small matrix: B = U_hat * Sigma * V^T
// 5. Recover U: U = Q * U_hat
func RandomizedSVD(a *Matrix, k int, oversampling int) (*SVDResult, error) {
	m := a.rows
	n := a.cols
	targetRank := k + oversampling
	if targetRank > min(m, n) {
		targetRank = min(m, n)
	}

	// Step 1: Create random Gaussian matrix Omega (n x targetRank)
	omega := newGaussianMatrix(n, targetRank)

	// Step 2: Sample the range of A (Y = A * Omega)
	// Y is (m x targetRank) - much smaller width than A
	Y := Multiply(a, omega)

	// Step 3: Construct orthonormal basis Q for Y using QR Decomposition
	// Q is (m x targetRank)
	Q, _, err := QRDecomposition(Y)
	if err != nil {
		return nil, fmt.Errorf("QR decomposition in RSVD failed: %v", err)
	}

	// Step 4: Form the small matrix B = Q^T * A
	// B is (targetRank x n) - drastic reduction in size!
	QT := Transpose(Q)
	B := Multiply(QT, a)

	// Step 5: Compute SVD of the small matrix B
	// Since B is small (targetRank is small), this is extremely fast.
	// Note: We use svdViaAAT/ATA here because B is small enough.
	// B = U_hat * Sigma * V^T
	// Using 'false' for reduced because we want full decomposition of this tiny matrix
	smallSVD, err := SVD(B, 100, 1e-7)
	if err != nil {
		return nil, fmt.Errorf("SVD on small matrix failed: %v", err)
	}

	// Step 6: Recover approximation of original U
	// U = Q * U_hat
	// Dimensions: (m x targetRank) * (targetRank x targetRank) = (m x targetRank)
	U := Multiply(Q, smallSVD.U)

	// Step 7: Truncate to exactly k components (remove oversampling buffer)
	// The singular values from small SVD are already the correct singular values for A
	finalU := U.SubMatrix(0, m, 0, k)
	finalS := smallSVD.S[:k]
	finalV := smallSVD.V.SubMatrix(0, n, 0, k)

	return &SVDResult{
		U:              finalU,
		S:              finalS,
		V:              finalV,
		SingularMatrix: Diagonal(finalS),
	}, nil
}

// newGaussianMatrix creates a matrix filled with random values from Normal Distribution
func newGaussianMatrix(rows, cols int) *Matrix {
	m := New(rows, cols)
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	for i := 0; i < rows*cols; i++ {
		// rand.NormFloat64 returns a number from N(0, 1)
		m.data[i] = r.NormFloat64()
	}
	return m
}

// svdViaATA computes SVD by eigendecomposition of A^T * A
func svdViaATA(a *Matrix, k int, maxIter int, tolerance float64, reduced bool) (*SVDResult, error) {
	m := a.rows
	n := a.cols

	// A^T * A (n x n)
	ata := Multiply(Transpose(a), a)

	var eigenvalues []float64
	var eigenvectors *Matrix

	if reduced {
		if k > n {
			k = n
		}
		pairs, err := FindTopKEigenPairs(ata, k, maxIter, tolerance)
		if err != nil {
			return nil, fmt.Errorf("partial eigendecomposition failed: %v", err)
		}
		numFound := len(pairs)
		eigenvalues = make([]float64, numFound)
		eigenvectors = New(n, numFound)
		for i, p := range pairs {
			eigenvalues[i] = p.Value
			eigenvectors.SetCol(i, p.Vector)
		}
	} else {
		eigenResult, err := EigenDecompositionSorted(ata, maxIter, tolerance)
		if err != nil {
			return nil, fmt.Errorf("eigendecomposition failed: %v", err)
		}
		eigenvalues = eigenResult.Values
		eigenvectors = eigenResult.Vectors
	}

	v := eigenvectors
	numComponents := len(eigenvalues)
	singularValues := make([]float64, numComponents)

	for i := 0; i < numComponents; i++ {
		val := eigenvalues[i]
		if val < 0 {
			val = 0
		}
		singularValues[i] = math.Sqrt(val)
	}

	u := New(m, numComponents)
	for j := 0; j < numComponents; j++ {
		sigma := singularValues[j]
		if sigma > 1e-15 {
			vj := v.GetCol(j)
			uj := MultiplyVector(a, vj)
			for i := 0; i < m; i++ {
				uj[i] /= sigma
			}
			u.SetCol(j, uj)
		}
	}

	if !reduced && m > n {
		u = extendOrthogonalMatrix(u, m)
	}

	return &SVDResult{
		U:              u,
		S:              singularValues,
		V:              v,
		SingularMatrix: Diagonal(singularValues),
	}, nil
}

// svdViaAAT computes SVD by eigendecomposition of A * A^T
func svdViaAAT(a *Matrix, k int, maxIter int, tolerance float64, reduced bool) (*SVDResult, error) {
	m := a.rows
	n := a.cols

	// A * A^T (m x m)
	aat := Multiply(a, Transpose(a))

	var eigenvalues []float64
	var u *Matrix

	if reduced {
		if k > m {
			k = m
		}
		pairs, err := FindTopKEigenPairs(aat, k, maxIter, tolerance)
		if err != nil {
			return nil, fmt.Errorf("partial eigendecomposition failed: %v", err)
		}
		numFound := len(pairs)
		eigenvalues = make([]float64, numFound)
		u = New(m, numFound)
		for i, p := range pairs {
			eigenvalues[i] = p.Value
			u.SetCol(i, p.Vector)
		}
	} else {
		eigenResult, err := EigenDecompositionSorted(aat, maxIter, tolerance)
		if err != nil {
			return nil, fmt.Errorf("eigendecomposition failed: %v", err)
		}
		eigenvalues = eigenResult.Values
		u = eigenResult.Vectors
	}

	numComponents := len(eigenvalues)
	singularValues := make([]float64, numComponents)
	for i := 0; i < numComponents; i++ {
		val := eigenvalues[i]
		if val < 0 {
			val = 0
		}
		singularValues[i] = math.Sqrt(val)
	}

	v := New(n, numComponents)
	for j := 0; j < numComponents; j++ {
		sigma := singularValues[j]
		if sigma > 1e-15 {
			uj := u.GetCol(j)
			vj := MultiplyVector(Transpose(a), uj)
			for i := 0; i < n; i++ {
				vj[i] /= sigma
			}
			v.SetCol(j, vj)
		}
	}

	if !reduced && n > m {
		v = extendOrthogonalMatrix(v, n)
	}

	return &SVDResult{
		U:              u,
		S:              singularValues,
		V:              v,
		SingularMatrix: Diagonal(singularValues),
	}, nil
}

// extendOrthogonalMatrix completes an orthogonal basis
func extendOrthogonalMatrix(q *Matrix, targetSize int) *Matrix {
	currentCols := q.cols
	if currentCols >= targetSize {
		return q
	}
	extended := New(targetSize, targetSize)
	for j := 0; j < currentCols; j++ {
		col := q.GetCol(j)
		extended.SetCol(j, col)
	}
	for j := currentCols; j < targetSize; j++ {
		col := make([]float64, targetSize)
		col[j] = 1.0
		for i := 0; i < j; i++ {
			qi := extended.GetCol(i)
			proj := dotProduct(qi, col)
			for k := 0; k < targetSize; k++ {
				col[k] -= proj * qi[k]
			}
		}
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
func (svd *SVDResult) ReconstructWithK(k int) *Matrix {
	if k > len(svd.S) {
		k = len(svd.S)
	}
	uk := svd.U.SubMatrix(0, svd.U.Rows(), 0, k)
	vk := svd.V.SubMatrix(0, svd.V.Rows(), 0, k)
	sigmak := Diagonal(svd.S[:k])
	sigmaVT := Multiply(sigmak, Transpose(vk))
	return Multiply(uk, sigmaVT)
}

// Rank returns the numerical rank
func (svd *SVDResult) Rank(tolerance float64) int {
	rank := 0
	for _, s := range svd.S {
		if s > tolerance {
			rank++
		}
	}
	return rank
}

// VarianceExplained returns the proportion of variance explained by first k components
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
