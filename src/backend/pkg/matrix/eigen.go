package matrix

import (
	"fmt"
	"math"
	"sort"
)

// EigenPair represents an eigenvalue with its corresponding eigenvector
type EigenPair struct {
	Value  float64
	Vector []float64
}

// EigenResult stores the complete eigendecomposition result
type EigenResult struct {
	Values  []float64   // Eigenvalues
	Vectors *Matrix     // Eigenvectors as columns
	Pairs   []EigenPair // Combined pairs for easier manipulation
}

// PowerIteration finds the dominant (largest magnitude) eigenvalue and eigenvector
// using the power iteration method
func PowerIteration(a *Matrix, maxIter int, tolerance float64) (float64, []float64, error) {
	if !a.IsSquare() {
		return 0, nil, fmt.Errorf("power iteration requires square matrix, got (%d,%d)", a.rows, a.cols)
	}

	n := a.rows

	// Initialize with random vector (normalized)
	v := make([]float64, n)
	for i := 0; i < n; i++ {
		v[i] = 1.0 / math.Sqrt(float64(n))
	}

	var eigenvalue float64

	for iter := 0; iter < maxIter; iter++ {
		// v_new = A * v
		vNew := MultiplyVector(a, v)

		// Normalize v_new
		norm := vectorNorm(vNew)
		if norm < 1e-15 {
			return 0, nil, fmt.Errorf("zero vector encountered in power iteration")
		}

		for i := 0; i < n; i++ {
			vNew[i] /= norm
		}

		// Calculate Rayleigh quotient: λ = (v^T * A * v) / (v^T * v)
		av := MultiplyVector(a, vNew)
		eigenvalue = dotProduct(vNew, av)

		// Check convergence
		diff := 0.0
		for i := 0; i < n; i++ {
			diff += (vNew[i] - v[i]) * (vNew[i] - v[i])
		}

		if math.Sqrt(diff) < tolerance {
			return eigenvalue, vNew, nil
		}

		v = vNew
	}

	return eigenvalue, v, fmt.Errorf("power iteration did not converge after %d iterations", maxIter)
}

// InversePowerIteration finds the smallest magnitude eigenvalue and eigenvector
func InversePowerIteration(a *Matrix, maxIter int, tolerance float64) (float64, []float64, error) {
	if !a.IsSquare() {
		return 0, nil, fmt.Errorf("inverse power iteration requires square matrix")
	}

	n := a.rows

	// Initialize with random vector
	v := make([]float64, n)
	for i := 0; i < n; i++ {
		v[i] = 1.0 / math.Sqrt(float64(n))
	}

	// LU decomposition for solving linear systems
	lu, perm, err := luDecomposition(a)
	if err != nil {
		return 0, nil, fmt.Errorf("LU decomposition failed: %v", err)
	}

	var eigenvalue float64

	for iter := 0; iter < maxIter; iter++ {
		// Solve A * v_new = v
		vNew, err := solveLU(lu, perm, v)
		if err != nil {
			return 0, nil, err
		}

		// Normalize
		norm := vectorNorm(vNew)
		if norm < 1e-15 {
			return 0, nil, fmt.Errorf("zero vector encountered")
		}

		for i := 0; i < n; i++ {
			vNew[i] /= norm
		}

		// Rayleigh quotient
		av := MultiplyVector(a, vNew)
		eigenvalue = dotProduct(vNew, av)

		// Check convergence
		diff := 0.0
		for i := 0; i < n; i++ {
			diff += (vNew[i] - v[i]) * (vNew[i] - v[i])
		}

		if math.Sqrt(diff) < tolerance {
			return eigenvalue, vNew, nil
		}

		v = vNew
	}

	return eigenvalue, v, nil
}

// ShiftedInversePowerIteration finds eigenvalue closest to a shift value
func ShiftedInversePowerIteration(a *Matrix, shift float64, maxIter int, tolerance float64) (float64, []float64, error) {
	if !a.IsSquare() {
		return 0, nil, fmt.Errorf("requires square matrix")
	}

	n := a.rows

	// Create (A - shift*I)
	aShifted := a.Copy()
	for i := 0; i < n; i++ {
		aShifted.data[i*aShifted.stride+i] -= shift
	}

	// Use inverse power iteration on shifted matrix
	lambda, v, err := InversePowerIteration(aShifted, maxIter, tolerance)
	if err != nil {
		return 0, nil, err
	}

	// The eigenvalue of A is lambda + shift
	return lambda + shift, v, nil
}

// QRAlgorithm computes all eigenvalues of a symmetric matrix using QR iteration
func QRAlgorithm(a *Matrix, maxIter int, tolerance float64) ([]float64, error) {
	if !a.IsSquare() {
		return nil, fmt.Errorf("QR algorithm requires square matrix")
	}

	if !a.IsSymmetric() {
		return nil, fmt.Errorf("QR algorithm for non-symmetric matrices not implemented")
	}

	n := a.rows
	ak := a.Copy()

	for iter := 0; iter < maxIter; iter++ {
		// QR decomposition
		q, r, err := QRDecomposition(ak)
		if err != nil {
			return nil, err
		}

		// A_{k+1} = R * Q
		ak = Multiply(r, q)

		// Check for convergence (off-diagonal elements should be near zero)
		offDiagNorm := 0.0
		for i := 0; i < n; i++ {
			for j := 0; j < n; j++ {
				if i != j {
					val := ak.data[i*ak.stride+j]
					offDiagNorm += val * val
				}
			}
		}
		offDiagNorm = math.Sqrt(offDiagNorm)

		if offDiagNorm < tolerance {
			break
		}
	}

	// Extract eigenvalues from diagonal
	eigenvalues := make([]float64, n)
	for i := 0; i < n; i++ {
		eigenvalues[i] = ak.data[i*ak.stride+i]
	}

	return eigenvalues, nil
}

// EigenDecomposition computes eigenvalues and eigenvectors for a symmetric matrix
// This is the main function for PCA and SVD computations
func EigenDecomposition(a *Matrix, maxIter int, tolerance float64) (*EigenResult, error) {
	if !a.IsSquare() {
		return nil, fmt.Errorf("eigen decomposition requires square matrix")
	}

	if !a.IsSymmetric() {
		return nil, fmt.Errorf("only symmetric matrices supported (required for PCA/LSA)")
	}

	n := a.rows

	// For symmetric matrices, use QR algorithm with eigenvector tracking
	eigenvalues, eigenvectors, err := symmetricEigenQR(a, maxIter, tolerance)
	if err != nil {
		return nil, err
	}

	// Create EigenPairs
	pairs := make([]EigenPair, n)
	for i := 0; i < n; i++ {
		pairs[i] = EigenPair{
			Value:  eigenvalues[i],
			Vector: eigenvectors.GetCol(i),
		}
	}

	return &EigenResult{
		Values:  eigenvalues,
		Vectors: eigenvectors,
		Pairs:   pairs,
	}, nil
}

// EigenDecompositionSorted returns eigendecomposition sorted by eigenvalue magnitude (descending)
// CRITICAL for PCA: largest eigenvalues correspond to principal components
func EigenDecompositionSorted(a *Matrix, maxIter int, tolerance float64) (*EigenResult, error) {
	result, err := EigenDecomposition(a, maxIter, tolerance)
	if err != nil {
		return nil, err
	}

	// Sort by absolute value of eigenvalues (descending)
	sort.Slice(result.Pairs, func(i, j int) bool {
		return math.Abs(result.Pairs[i].Value) > math.Abs(result.Pairs[j].Value)
	})

	// Reconstruct sorted arrays
	n := len(result.Pairs)
	result.Values = make([]float64, n)
	result.Vectors = New(n, n)

	for i := 0; i < n; i++ {
		result.Values[i] = result.Pairs[i].Value
		result.Vectors.SetCol(i, result.Pairs[i].Vector)
	}

	return result, nil
}

// symmetricEigenQR performs QR iteration with eigenvector accumulation
// This is the core algorithm for finding all eigenvalues and eigenvectors
func symmetricEigenQR(a *Matrix, maxIter int, tolerance float64) ([]float64, *Matrix, error) {
	n := a.rows
	ak := a.Copy()
	vk := Identity(n) // Accumulate eigenvectors

	for iter := 0; iter < maxIter; iter++ {
		// QR decomposition
		q, r, err := QRDecomposition(ak)
		if err != nil {
			return nil, nil, err
		}

		// A_{k+1} = R * Q
		ak = Multiply(r, q)

		// V_{k+1} = V_k * Q (accumulate eigenvectors)
		vk = Multiply(vk, q)

		// Check convergence: off-diagonal elements should approach zero
		offDiagNorm := 0.0
		for i := 0; i < n; i++ {
			for j := 0; j < n; j++ {
				if i != j {
					val := ak.data[i*ak.stride+j]
					offDiagNorm += val * val
				}
			}
		}
		offDiagNorm = math.Sqrt(offDiagNorm)

		if offDiagNorm < tolerance {
			break
		}
	}

	// Extract eigenvalues from diagonal
	eigenvalues := make([]float64, n)
	for i := 0; i < n; i++ {
		eigenvalues[i] = ak.data[i*ak.stride+i]
	}

	// Normalize eigenvectors to unit length
	for j := 0; j < n; j++ {
		col := vk.GetCol(j)
		norm := vectorNorm(col)
		if norm > 1e-15 {
			for i := 0; i < n; i++ {
				col[i] /= norm
			}
			vk.SetCol(j, col)
		}
	}

	return eigenvalues, vk, nil
}

// FindEigenPair finds a single eigenvalue-eigenvector pair using power iteration
func FindEigenPair(a *Matrix, maxIter int, tolerance float64) (*EigenPair, error) {
	eigenvalue, eigenvector, err := PowerIteration(a, maxIter, tolerance)
	if err != nil {
		return nil, err
	}

	return &EigenPair{
		Value:  eigenvalue,
		Vector: eigenvector,
	}, nil
}

// DeflateMatrix removes the influence of an eigenvalue-eigenvector pair
// Returns A' = A - λ * v * v^T (Hotelling deflation)
func DeflateMatrix(a *Matrix, eigenvalue float64, eigenvector []float64) *Matrix {
	n := a.rows

	// Create v * v^T (outer product)
	vvT := New(n, n)
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			vvT.data[i*vvT.stride+j] = eigenvector[i] * eigenvector[j]
		}
	}

	// A' = A - λ * v * v^T
	deflated := a.Copy()
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			deflated.data[i*deflated.stride+j] -= eigenvalue * vvT.data[i*vvT.stride+j]
		}
	}

	return deflated
}

// FindTopKEigenPairs finds k largest eigenvalue-eigenvector pairs using deflation
// Useful for PCA when only top k components are needed
func FindTopKEigenPairs(a *Matrix, k int, maxIter int, tolerance float64) ([]EigenPair, error) {
	if !a.IsSquare() {
		return nil, fmt.Errorf("requires square matrix")
	}

	if k > a.rows {
		k = a.rows
	}

	pairs := make([]EigenPair, 0, k)
	current := a.Copy()

	for i := 0; i < k; i++ {
		// Find dominant eigenvalue and eigenvector
		eigenvalue, eigenvector, err := PowerIteration(current, maxIter, tolerance)
		if err != nil {
			// If convergence fails, return what we have so far
			break
		}

		pairs = append(pairs, EigenPair{
			Value:  eigenvalue,
			Vector: eigenvector,
		})

		// Deflate matrix for next iteration
		if i < k-1 {
			current = DeflateMatrix(current, eigenvalue, eigenvector)
		}
	}

	return pairs, nil
}

// RayleighQuotient computes the Rayleigh quotient: λ = (v^T * A * v) / (v^T * v)
// Used for estimating eigenvalue given an approximate eigenvector
func RayleighQuotient(a *Matrix, v []float64) float64 {
	av := MultiplyVector(a, v)
	numerator := dotProduct(v, av)
	denominator := dotProduct(v, v)

	if math.Abs(denominator) < 1e-15 {
		return 0
	}

	return numerator / denominator
}

// VerifyEigenPair checks if (λ, v) is an eigenvalue-eigenvector pair of A
// Returns the residual norm ||A*v - λ*v||
// Residual should be close to zero for valid eigen-pairs
func VerifyEigenPair(a *Matrix, eigenvalue float64, eigenvector []float64) float64 {
	// Compute A*v
	av := MultiplyVector(a, eigenvector)

	// Compute λ*v
	lv := make([]float64, len(eigenvector))
	for i := 0; i < len(eigenvector); i++ {
		lv[i] = eigenvalue * eigenvector[i]
	}

	// Compute residual: ||A*v - λ*v||
	residual := 0.0
	for i := 0; i < len(av); i++ {
		diff := av[i] - lv[i]
		residual += diff * diff
	}

	return math.Sqrt(residual)
}

// ============================================================================
// Helper Functions for LU Decomposition and Solving Linear Systems
// ============================================================================

// luDecomposition performs LU decomposition with partial pivoting
// Returns LU matrix (L and U combined) and permutation array
func luDecomposition(a *Matrix) (*Matrix, []int, error) {
	if !a.IsSquare() {
		return nil, nil, fmt.Errorf("LU decomposition requires square matrix")
	}

	n := a.rows
	lu := a.Copy() // Contiguous copy
	perm := make([]int, n)
	for i := 0; i < n; i++ {
		perm[i] = i
	}

	for k := 0; k < n-1; k++ {
		// Find pivot (partial pivoting for numerical stability)
		pivotRow := k
		maxVal := math.Abs(lu.data[k*lu.stride+k])
		for i := k + 1; i < n; i++ {
			val := math.Abs(lu.data[i*lu.stride+k])
			if val > maxVal {
				maxVal = val
				pivotRow = i
			}
		}

		// Swap rows if needed
		if pivotRow != k {
			lu.SwapRows(k, pivotRow)
			perm[k], perm[pivotRow] = perm[pivotRow], perm[k]
		}

		// Check for singular matrix
		if math.Abs(lu.data[k*lu.stride+k]) < 1e-15 {
			return nil, nil, fmt.Errorf("singular matrix detected at row %d", k)
		}

		// Gaussian elimination
		for i := k + 1; i < n; i++ {
			// Store multiplier in lower triangular part
			lu.data[i*lu.stride+k] /= lu.data[k*lu.stride+k]
			
			// Update remaining submatrix
			for j := k + 1; j < n; j++ {
				lu.data[i*lu.stride+j] -= lu.data[i*lu.stride+k] * lu.data[k*lu.stride+j]
			}
		}
	}

	return lu, perm, nil
}

// solveLU solves LU * x = b using forward and back substitution
func solveLU(lu *Matrix, perm []int, b []float64) ([]float64, error) {
	n := lu.rows

	// Apply permutation to b
	pb := make([]float64, n)
	for i := 0; i < n; i++ {
		pb[i] = b[perm[i]]
	}

	// Forward substitution for L*y = pb (L has unit diagonal)
	y := make([]float64, n)
	for i := 0; i < n; i++ {
		sum := pb[i]
		for j := 0; j < i; j++ {
			sum -= lu.data[i*lu.stride+j] * y[j]
		}
		y[i] = sum
	}

	// Back substitution for U*x = y
	x := make([]float64, n)
	for i := n - 1; i >= 0; i-- {
		diag := lu.data[i*lu.stride+i]
		if math.Abs(diag) < 1e-15 {
			return nil, fmt.Errorf("singular matrix: zero diagonal at row %d", i)
		}
		
		sum := y[i]
		for j := i + 1; j < n; j++ {
			sum -= lu.data[i*lu.stride+j] * x[j]
		}
		x[i] = sum / diag
	}

	return x, nil
}

// ============================================================================
// Vector Utility Functions
// ============================================================================

// dotProduct computes the dot product of two vectors
func dotProduct(a, b []float64) float64 {
	if len(a) != len(b) {
		panic(fmt.Sprintf("vector length mismatch in dot product: %d vs %d", len(a), len(b)))
	}
	sum := 0.0
	for i := 0; i < len(a); i++ {
		sum += a[i] * b[i]
	}
	return sum
}

// vectorNorm computes the Euclidean (L2) norm of a vector
func vectorNorm(v []float64) float64 {
	sum := 0.0
	for i := 0; i < len(v); i++ {
		sum += v[i] * v[i]
	}
	return math.Sqrt(sum)
}

// normalizeVector normalizes a vector to unit length
func normalizeVector(v []float64) []float64 {
	norm := vectorNorm(v)
	if norm < 1e-15 {
		return v
	}
	
	result := make([]float64, len(v))
	for i := 0; i < len(v); i++ {
		result[i] = v[i] / norm
	}
	return result
}