package matrix

import (
	"fmt"
	"math"
)

// QRDecomposition performs QR decomposition using Modified Gram-Schmidt
// Returns Q (orthogonal) and R (upper triangular) such that A = Q * R
// This is the main function used by eigen decomposition algorithms
func QRDecomposition(a *Matrix) (*Matrix, *Matrix, error) {
	if a.rows < a.cols {
		return nil, nil, fmt.Errorf("QR decomposition requires rows >= cols, got (%d,%d)", a.rows, a.cols)
	} 
	
	if a.rows > 100 || a.cols > 100 {
		return HouseholderQR(a)
	}
	
	return modifiedGramSchmidt(a)
}

// modifiedGramSchmidt performs Modified Gram-Schmidt QR decomposition
// More numerically stable than classical Gram-Schmidt
func modifiedGramSchmidt(a *Matrix) (*Matrix, *Matrix, error) {
	m := a.rows
	n := a.cols

	// Q will be m x n (orthonormal columns)
	q := a.Copy()
	// R will be n x n (upper triangular)
	r := New(n, n)

	for j := 0; j < n; j++ {
		// Get column j of Q
		col := q.GetCol(j)

		// Compute R[j][j] = ||q_j||
		norm := vectorNorm(col)
		if norm < 1e-15 {
			return nil, nil, fmt.Errorf("matrix is rank deficient at column %d", j)
		}
		r.data[j*r.stride+j] = norm

		// Normalize column j: q_j = q_j / ||q_j||
		for i := 0; i < m; i++ {
			q.data[i*q.stride+j] /= norm
		}

		// Orthogonalize subsequent columns against q_j
		for k := j + 1; k < n; k++ {
			// R[j][k] = q_j^T * q_k
			dot := 0.0
			for i := 0; i < m; i++ {
				dot += q.data[i*q.stride+j] * q.data[i*q.stride+k]
			}
			r.data[j*r.stride+k] = dot

			// q_k = q_k - R[j][k] * q_j
			for i := 0; i < m; i++ {
				q.data[i*q.stride+k] -= dot * q.data[i*q.stride+j]
			}
		}
	}

	return q, r, nil
}

// classicalGramSchmidt performs Classical Gram-Schmidt QR decomposition
// Less stable but simpler to understand - kept for reference
func classicalGramSchmidt(a *Matrix) (*Matrix, *Matrix, error) {
	m := a.rows
	n := a.cols

	q := New(m, n)
	r := New(n, n)

	for j := 0; j < n; j++ {
		// Start with column j of A
		col := a.GetCol(j)
		qj := make([]float64, m)
		copy(qj, col)

		// Subtract projections onto previous q vectors
		for i := 0; i < j; i++ {
			qi := q.GetCol(i)

			// R[i][j] = q_i^T * a_j
			rij := dotProduct(qi, col)
			r.data[i*r.stride+j] = rij

			// qj = qj - R[i][j] * q_i
			for k := 0; k < m; k++ {
				qj[k] -= rij * qi[k]
			}
		}

		// R[j][j] = ||qj||
		norm := vectorNorm(qj)
		if norm < 1e-15 {
			return nil, nil, fmt.Errorf("matrix is rank deficient at column %d", j)
		}
		r.data[j*r.stride+j] = norm

		// Normalize: q_j = qj / ||qj||
		for k := 0; k < m; k++ {
			qj[k] /= norm
		}

		q.SetCol(j, qj)
	}

	return q, r, nil
}

// HouseholderQR performs QR decomposition using Householder reflections
// More efficient for large matrices and numerically stable
func HouseholderQR(a *Matrix) (*Matrix, *Matrix, error) {
	m := a.rows
	n := a.cols

	if m < n {
		return nil, nil, fmt.Errorf("householder QR requires rows >= cols, got (%d,%d)", m, n)
	}

	// Work with a copy
	r := a.Copy()
	
	// Q will be accumulated as product of Householder reflectors
	q := Identity(m)

	for k := 0; k < n; k++ {
		// Extract column k from row k onwards
		x := make([]float64, m-k)
		for i := k; i < m; i++ {
			x[i-k] = r.data[i*r.stride+k]
		}

		// Compute Householder vector
		v, beta := householderVector(x)

		// Apply Householder reflection to R
		// R(k:m, k:n) = R(k:m, k:n) - beta * v * (v^T * R(k:m, k:n))
		for j := k; j < n; j++ {
			// Compute v^T * R(k:m, j)
			dot := 0.0
			for i := 0; i < len(v); i++ {
				dot += v[i] * r.data[(k+i)*r.stride+j]
			}

			// R(k:m, j) = R(k:m, j) - beta * v * dot
			for i := 0; i < len(v); i++ {
				r.data[(k+i)*r.stride+j] -= beta * v[i] * dot
			}
		}

		// Accumulate Householder reflector into Q
		// Q = Q * H_k where H_k = I - beta * v * v^T
		for j := 0; j < m; j++ {
			// Compute v^T * Q(k:m, j)
			dot := 0.0
			for i := 0; i < len(v); i++ {
				dot += v[i] * q.data[(k+i)*q.stride+j]
			}

			// Q(k:m, j) = Q(k:m, j) - beta * v * dot
			for i := 0; i < len(v); i++ {
				q.data[(k+i)*q.stride+j] -= beta * v[i] * dot
			}
		}
	}

	// Transpose Q because we accumulated reflectors in column form
	q = Transpose(q)

	// Extract the relevant parts
	qFinal := q.SubMatrix(0, m, 0, n)
	rFinal := r.SubMatrix(0, n, 0, n)

	return qFinal, rFinal, nil
}

// householderVector computes the Householder vector for reflecting x onto e1
// Returns v and beta such that H = I - beta * v * v^T reflects x
func householderVector(x []float64) ([]float64, float64) {
	n := len(x)
	if n == 0 {
		return nil, 0
	}

	// Compute norm
	norm := vectorNorm(x)
	if norm < 1e-15 {
		return x, 0
	}

	// Choose sign to avoid cancellation
	sign := 1.0
	if x[0] < 0 {
		sign = -1.0
	}

	// v = x + sign(x[0]) * ||x|| * e1
	v := make([]float64, n)
	copy(v, x)
	v[0] += sign * norm

	// Normalize v
	vNorm := vectorNorm(v)
	if vNorm < 1e-15 {
		// x is already aligned with e1
		v[0] = 1.0
		return v, 0
	}

	for i := 0; i < n; i++ {
		v[i] /= vNorm
	}

	// beta = 2 for normalized v
	beta := 2.0

	return v, beta
}

// GivensRotation represents a Givens rotation matrix
type GivensRotation struct {
	i, j int     // Indices of rotation
	c, s float64 // Cosine and sine
}

// NewGivensRotation creates a Givens rotation that zeros out element (j, i)
func NewGivensRotation(a, b float64) *GivensRotation {
	if math.Abs(b) < 1e-15 {
		return &GivensRotation{c: 1.0, s: 0.0}
	}

	if math.Abs(b) > math.Abs(a) {
		tau := -a / b
		s := 1.0 / math.Sqrt(1.0+tau*tau)
		c := s * tau
		return &GivensRotation{c: c, s: s}
	}

	tau := -b / a
	c := 1.0 / math.Sqrt(1.0+tau*tau)
	s := c * tau
	return &GivensRotation{c: c, s: s}
}

// ApplyLeft applies Givens rotation to matrix from the left: A = G * A
func (g *GivensRotation) ApplyLeft(a *Matrix, i, j int) {
	if i < 0 || i >= a.rows || j < 0 || j >= a.rows {
		panic("Givens rotation indices out of bounds")
	}

	for k := 0; k < a.cols; k++ {
		aik := a.data[i*a.stride+k]
		ajk := a.data[j*a.stride+k]

		a.data[i*a.stride+k] = g.c*aik - g.s*ajk
		a.data[j*a.stride+k] = g.s*aik + g.c*ajk
	}
}

// ApplyRight applies Givens rotation to matrix from the right: A = A * G^T
func (g *GivensRotation) ApplyRight(a *Matrix, i, j int) {
	if i < 0 || i >= a.cols || j < 0 || j >= a.cols {
		panic("Givens rotation indices out of bounds")
	}

	for k := 0; k < a.rows; k++ {
		aki := a.data[k*a.stride+i]
		akj := a.data[k*a.stride+j]

		a.data[k*a.stride+i] = g.c*aki - g.s*akj
		a.data[k*a.stride+j] = g.s*aki + g.c*akj
	}
}

// GivensQR performs QR decomposition using Givens rotations
// Useful for updating QR decompositions when matrix changes slightly
func GivensQR(a *Matrix) (*Matrix, *Matrix, error) {
	m := a.rows
	n := a.cols

	if m < n {
		return nil, nil, fmt.Errorf("givens QR requires rows >= cols, got (%d,%d)", m, n)
	}

	r := a.Copy()
	q := Identity(m)

	// Zero out below diagonal using Givens rotations
	for j := 0; j < n; j++ {
		for i := m - 1; i > j; i-- {
			// Create rotation to zero out r[i][j]
			a := r.data[(i-1)*r.stride+j]
			b := r.data[i*r.stride+j]

			if math.Abs(b) < 1e-15 {
				continue
			}

			g := NewGivensRotation(a, b)
			g.ApplyLeft(r, i-1, i)
			g.ApplyRight(q, i-1, i)
		}
	}

	// Transpose Q
	q = Transpose(q)

	// Extract relevant parts
	qFinal := q.SubMatrix(0, m, 0, n)
	rFinal := r.SubMatrix(0, n, 0, n)

	return qFinal, rFinal, nil
}

// VerifyQR verifies that Q*R ≈ A and Q^T*Q ≈ I
// Returns the maximum error found
func VerifyQR(a, q, r *Matrix) (float64, error) {
	// Check Q*R = A
	qr := Multiply(q, r)
	errorQR := FrobeniusNorm(Sub(a, qr))

	// Check Q^T*Q = I
	qtq := Multiply(Transpose(q), q)
	identity := Identity(q.cols)
	errorOrth := FrobeniusNorm(Sub(qtq, identity))

	maxError := math.Max(errorQR, errorOrth)
	
	if maxError > 1e-8 {
		return maxError, fmt.Errorf("QR verification failed with error %.2e", maxError)
	}

	return maxError, nil
}

// IsUpperTriangular checks if a matrix is upper triangular
func IsUpperTriangular(a *Matrix, tolerance float64) bool {
	if !a.IsSquare() {
		return false
	}

	for i := 1; i < a.rows; i++ {
		for j := 0; j < i; j++ {
			if math.Abs(a.data[i*a.stride+j]) > tolerance {
				return false
			}
		}
	}
	return true
}

// IsOrthogonal checks if Q^T * Q ≈ I
func IsOrthogonal(q *Matrix, tolerance float64) bool {
	qtq := Multiply(Transpose(q), q)
	
	for i := 0; i < qtq.rows; i++ {
		for j := 0; j < qtq.cols; j++ {
			expected := 0.0
			if i == j {
				expected = 1.0
			}
			
			actual := qtq.data[i*qtq.stride+j]
			if math.Abs(actual-expected) > tolerance {
				return false
			}
		}
	}
	return true
}

// ReducedQR returns the reduced (economy-size) QR decomposition
// For m x n matrix with m >= n: Q is m x n, R is n x n
func ReducedQR(a *Matrix) (*Matrix, *Matrix, error) {
	// Modified Gram-Schmidt already returns reduced form
	return modifiedGramSchmidt(a)
}

// FullQR returns the full QR decomposition
// For m x n matrix: Q is m x m (orthogonal), R is m x n (upper trapezoidal)
func FullQR(a *Matrix) (*Matrix, *Matrix, error) {
	m := a.rows
	n := a.cols

	if m < n {
		return nil, nil, fmt.Errorf("full QR requires rows >= cols, got (%d,%d)", m, n)
	}

	// First get reduced QR
	qReduced, rReduced, err := ReducedQR(a)
	if err != nil {
		return nil, nil, err
	}

	// Extend Q to be square by adding orthonormal columns
	qFull := New(m, m)
	
	// Copy reduced Q
	for j := 0; j < n; j++ {
		col := qReduced.GetCol(j)
		qFull.SetCol(j, col)
	}

	// Add orthonormal columns using Gram-Schmidt
	for j := n; j < m; j++ {
		// Start with standard basis vector
		col := make([]float64, m)
		col[j] = 1.0

		// Orthogonalize against existing columns
		for i := 0; i < j; i++ {
			qi := qFull.GetCol(i)
			proj := dotProduct(qi, col)
			for k := 0; k < m; k++ {
				col[k] -= proj * qi[k]
			}
		}

		// Normalize
		norm := vectorNorm(col)
		if norm > 1e-15 {
			for k := 0; k < m; k++ {
				col[k] /= norm
			}
		}

		qFull.SetCol(j, col)
	}

	// Extend R to be m x n
	rFull := New(m, n)
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			rFull.data[i*rFull.stride+j] = rReduced.data[i*rReduced.stride+j]
		}
	}

	return qFull, rFull, nil
}

// QRWithColumnPivoting performs QR with column pivoting for rank-revealing
// Returns Q, R, and permutation array P such that A*P = Q*R
func QRWithColumnPivoting(a *Matrix) (*Matrix, *Matrix, []int, error) {
	m := a.rows
	n := a.cols

	if m < n {
		return nil, nil, nil, fmt.Errorf("QR with pivoting requires rows >= cols")
	}

	r := a.Copy()
	q := Identity(m)
	perm := make([]int, n)
	for i := 0; i < n; i++ {
		perm[i] = i
	}

	// Compute column norms
	colNorms := make([]float64, n)
	for j := 0; j < n; j++ {
		col := r.GetCol(j)
		colNorms[j] = vectorNorm(col)
	}

	for k := 0; k < n; k++ {
		// Find column with largest norm
		maxIdx := k
		maxNorm := colNorms[k]
		for j := k + 1; j < n; j++ {
			if colNorms[j] > maxNorm {
				maxNorm = colNorms[j]
				maxIdx = j
			}
		}

		// Swap columns if needed
		if maxIdx != k {
			r.SwapCols(k, maxIdx)
			perm[k], perm[maxIdx] = perm[maxIdx], perm[k]
			colNorms[k], colNorms[maxIdx] = colNorms[maxIdx], colNorms[k]
		}

		// Extract column and compute Householder
		x := make([]float64, m-k)
		for i := k; i < m; i++ {
			x[i-k] = r.data[i*r.stride+k]
		}

		v, beta := householderVector(x)

		// Apply to R
		for j := k; j < n; j++ {
			dot := 0.0
			for i := 0; i < len(v); i++ {
				dot += v[i] * r.data[(k+i)*r.stride+j]
			}
			for i := 0; i < len(v); i++ {
				r.data[(k+i)*r.stride+j] -= beta * v[i] * dot
			}

			// Update column norms efficiently
			if j > k {
				colNorms[j] = 0.0
				for i := k + 1; i < m; i++ {
					val := r.data[i*r.stride+j]
					colNorms[j] += val * val
				}
				colNorms[j] = math.Sqrt(colNorms[j])
			}
		}

		// Accumulate into Q
		for j := 0; j < m; j++ {
			dot := 0.0
			for i := 0; i < len(v); i++ {
				dot += v[i] * q.data[(k+i)*q.stride+j]
			}
			for i := 0; i < len(v); i++ {
				q.data[(k+i)*q.stride+j] -= beta * v[i] * dot
			}
		}
	}

	q = Transpose(q)
	qFinal := q.SubMatrix(0, m, 0, n)
	rFinal := r.SubMatrix(0, n, 0, n)

	return qFinal, rFinal, perm, nil
}