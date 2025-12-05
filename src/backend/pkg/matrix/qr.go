package matrix

import (
	"fmt"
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

	return HouseholderQR(a)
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
