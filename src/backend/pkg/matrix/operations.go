package matrix

import (
	"fmt"
	"math"
)

// Add performs element-wise addition: C = A + B
func Add(a, b *Matrix) *Matrix {
	if a.rows != b.rows || a.cols != b.cols {
		panic(fmt.Sprintf("matrix dimension mismatch for addition: (%d,%d) + (%d,%d)",
			a.rows, a.cols, b.rows, b.cols))
	}

	result := New(a.rows, a.cols)
	for i := 0; i < a.rows; i++ {
		for j := 0; j < a.cols; j++ {
			result.data[i][j] = a.data[i][j] + b.data[i][j]
		}
	}

	return result
}

// Sub performs element-wise subtraction: C = A - B
func Sub(a, b *Matrix) *Matrix {
	if a.rows != b.rows || a.cols != b.cols {
		panic(fmt.Sprintf("matrix dimension mismatch for subtraction: (%d,%d) - (%d,%d)",
			a.rows, a.cols, b.rows, b.cols))
	}

	result := New(a.rows, a.cols)
	for i := 0; i < a.rows; i++ {
		for j := 0; j < a.cols; j++ {
			result.data[i][j] = a.data[i][j] - b.data[i][j]
		}
	}

	return result
}

// Multiply performs matrix multiplication: C = A * B
// A is m×n, B is n×p, result is m×p
func Multiply(a, b *Matrix) *Matrix {
	if a.cols != b.rows {
		panic(fmt.Sprintf("matrix dimension mismatch for multiplication: (%d,%d) * (%d,%d)",
			a.rows, a.cols, b.rows, b.cols))
	}

	result := New(a.rows, b.cols)
	for i := 0; i < a.rows; i++ {
		for j := 0; j < b.cols; j++ {
			sum := 0.0
			for k := 0; k < a.cols; k++ {
				sum += a.data[i][k] * b.data[k][j]
			}
			result.data[i][j] = sum
		}
	}

	return result
}

// MultiplyVector performs matrix-vector multiplication: result = A * v
// A is m×n, v is n×1, result is m×1
func MultiplyVector(a *Matrix, v []float64) []float64 {
	if a.cols != len(v) {
		panic(fmt.Sprintf("dimension mismatch for matrix-vector multiplication: (%d,%d) * %d",
			a.rows, a.cols, len(v)))
	}

	result := make([]float64, a.rows)
	for i := 0; i < a.rows; i++ {
		sum := 0.0
		for j := 0; j < a.cols; j++ {
			sum += a.data[i][j] * v[j]
		}
		result[i] = sum
	}

	return result
}

// Scale multiplies all elements by a scalar: B = c * A
func Scale(a *Matrix, scalar float64) *Matrix {
	result := New(a.rows, a.cols)
	for i := 0; i < a.rows; i++ {
		for j := 0; j < a.cols; j++ {
			result.data[i][j] = scalar * a.data[i][j]
		}
	}
	return result
}

// ScaleInPlace multiplies all elements by a scalar in-place
func (m *Matrix) ScaleInPlace(scalar float64) {
	for i := 0; i < m.rows; i++ {
		for j := 0; j < m.cols; j++ {
			m.data[i][j] *= scalar
		}
	}
}

// Transpose returns the transpose of the matrix: B = A^T
func Transpose(a *Matrix) *Matrix {
	result := New(a.cols, a.rows)
	for i := 0; i < a.rows; i++ {
		for j := 0; j < a.cols; j++ {
			result.data[j][i] = a.data[i][j]
		}
	}
	return result
}

// Hadamard performs element-wise multiplication: C = A ∘ B
func Hadamard(a, b *Matrix) *Matrix {
	if a.rows != b.rows || a.cols != b.cols {
		panic(fmt.Sprintf("matrix dimension mismatch for Hadamard product: (%d,%d) ∘ (%d,%d)",
			a.rows, a.cols, b.rows, b.cols))
	}

	result := New(a.rows, a.cols)
	for i := 0; i < a.rows; i++ {
		for j := 0; j < a.cols; j++ {
			result.data[i][j] = a.data[i][j] * b.data[i][j]
		}
	}

	return result
}

// ElementwiseDivide performs element-wise division: C = A ./ B
func ElementwiseDivide(a, b *Matrix) *Matrix {
	if a.rows != b.rows || a.cols != b.cols {
		panic(fmt.Sprintf("matrix dimension mismatch for element-wise division: (%d,%d) ./ (%d,%d)",
			a.rows, a.cols, b.rows, b.cols))
	}

	result := New(a.rows, a.cols)
	for i := 0; i < a.rows; i++ {
		for j := 0; j < a.cols; j++ {
			if math.Abs(b.data[i][j]) < 1e-15 {
				panic(fmt.Sprintf("division by zero at position (%d, %d)", i, j))
			}
			result.data[i][j] = a.data[i][j] / b.data[i][j]
		}
	}

	return result
}

// Trace returns the trace of a square matrix (sum of diagonal elements)
func Trace(a *Matrix) float64 {
	if !a.IsSquare() {
		panic(fmt.Sprintf("trace requires square matrix, got (%d,%d)", a.rows, a.cols))
	}

	trace := 0.0
	for i := 0; i < a.rows; i++ {
		trace += a.data[i][i]
	}

	return trace
}

// Determinant computes the determinant of a square matrix
// Uses LU decomposition for efficiency
func Determinant(a *Matrix) float64 {
	if !a.IsSquare() {
		panic(fmt.Sprintf("determinant requires square matrix, got (%d,%d)", a.rows, a.cols))
	}

	n := a.rows
	if n == 1 {
		return a.data[0][0]
	}
	if n == 2 {
		return a.data[0][0]*a.data[1][1] - a.data[0][1]*a.data[1][0]
	}

	// Use LU decomposition for larger matrices
	lu := a.Copy()
	permutations := 0

	// Gaussian elimination with partial pivoting
	for k := 0; k < n-1; k++ {
		// Find pivot
		pivotRow := k
		maxVal := math.Abs(lu.data[k][k])
		for i := k + 1; i < n; i++ {
			if math.Abs(lu.data[i][k]) > maxVal {
				maxVal = math.Abs(lu.data[i][k])
				pivotRow = i
			}
		}

		// Swap rows if needed
		if pivotRow != k {
			lu.SwapRows(k, pivotRow)
			permutations++
		}

		// Check for singular matrix
		if math.Abs(lu.data[k][k]) < 1e-15 {
			return 0
		}

		// Eliminate column
		for i := k + 1; i < n; i++ {
			factor := lu.data[i][k] / lu.data[k][k]
			for j := k + 1; j < n; j++ {
				lu.data[i][j] -= factor * lu.data[k][j]
			}
			lu.data[i][k] = 0
		}
	}

	// Calculate determinant as product of diagonal elements
	det := 1.0
	for i := 0; i < n; i++ {
		det *= lu.data[i][i]
	}

	// Adjust sign based on number of permutations
	if permutations%2 == 1 {
		det = -det
	}

	return det
}

// Power raises a square matrix to an integer power: B = A^n
func Power(a *Matrix, n int) *Matrix {
	if !a.IsSquare() {
		panic(fmt.Sprintf("matrix power requires square matrix, got (%d,%d)", a.rows, a.cols))
	}

	if n == 0 {
		return Identity(a.rows)
	}

	if n < 0 {
		// For negative powers, we'd need matrix inverse
		panic("negative matrix powers not implemented (requires inverse)")
	}

	result := Identity(a.rows)
	base := a.Copy()

	// Binary exponentiation
	for n > 0 {
		if n%2 == 1 {
			result = Multiply(result, base)
		}
		base = Multiply(base, base)
		n /= 2
	}

	return result
}

// OuterProduct computes the outer product of two vectors: A = u ⊗ v
// u is m×1, v is n×1, result is m×n
func OuterProduct(u, v []float64) *Matrix {
	m := len(u)
	n := len(v)

	result := New(m, n)
	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			result.data[i][j] = u[i] * v[j]
		}
	}

	return result
}

// Kronecker computes the Kronecker product: C = A ⊗ B
func Kronecker(a, b *Matrix) *Matrix {
	rows := a.rows * b.rows
	cols := a.cols * b.cols
	result := New(rows, cols)

	for i := 0; i < a.rows; i++ {
		for j := 0; j < a.cols; j++ {
			for k := 0; k < b.rows; k++ {
				for l := 0; l < b.cols; l++ {
					result.data[i*b.rows+k][j*b.cols+l] = a.data[i][j] * b.data[k][l]
				}
			}
		}
	}

	return result
}

// FrobeniusNorm computes the Frobenius norm of a matrix: ||A||_F = sqrt(sum(a_ij^2))
func FrobeniusNorm(a *Matrix) float64 {
	sum := 0.0
	for i := 0; i < a.rows; i++ {
		for j := 0; j < a.cols; j++ {
			sum += a.data[i][j] * a.data[i][j]
		}
	}
	return math.Sqrt(sum)
}

// MatrixNorm computes various matrix norms
func MatrixNorm(a *Matrix, normType string) float64 {
	switch normType {
	case "fro", "frobenius":
		return FrobeniusNorm(a)
	case "max", "inf":
		// Infinity norm: maximum absolute row sum
		maxSum := 0.0
		for i := 0; i < a.rows; i++ {
			rowSum := 0.0
			for j := 0; j < a.cols; j++ {
				rowSum += math.Abs(a.data[i][j])
			}
			if rowSum > maxSum {
				maxSum = rowSum
			}
		}
		return maxSum
	case "1":
		// 1-norm: maximum absolute column sum
		maxSum := 0.0
		for j := 0; j < a.cols; j++ {
			colSum := 0.0
			for i := 0; i < a.rows; i++ {
				colSum += math.Abs(a.data[i][j])
			}
			if colSum > maxSum {
				maxSum = colSum
			}
		}
		return maxSum
	default:
		panic(fmt.Sprintf("unknown norm type: %s", normType))
	}
}

// Rank computes the rank of a matrix using Gaussian elimination
func Rank(a *Matrix) int {
	const epsilon = 1e-10
	temp := a.Copy()
	rank := 0
	n := min(temp.rows, temp.cols)

	for col := 0; col < n; col++ {
		// Find pivot
		pivotRow := -1
		for row := rank; row < temp.rows; row++ {
			if math.Abs(temp.data[row][col]) > epsilon {
				pivotRow = row
				break
			}
		}

		if pivotRow == -1 {
			continue // No pivot in this column
		}

		// Swap rows
		if pivotRow != rank {
			temp.SwapRows(pivotRow, rank)
		}

		// Eliminate below
		for row := rank + 1; row < temp.rows; row++ {
			if math.Abs(temp.data[row][col]) > epsilon {
				factor := temp.data[row][col] / temp.data[rank][col]
				for c := col; c < temp.cols; c++ {
					temp.data[row][c] -= factor * temp.data[rank][c]
				}
			}
		}

		rank++
	}

	return rank
}

// SolveUpperTriangular solves Ux = b where U is upper triangular
func SolveUpperTriangular(u *Matrix, b []float64) []float64 {
	if !u.IsSquare() {
		panic("upper triangular solver requires square matrix")
	}
	if u.rows != len(b) {
		panic("dimension mismatch in triangular solver")
	}

	n := u.rows
	x := make([]float64, n)

	for i := n - 1; i >= 0; i-- {
		if math.Abs(u.data[i][i]) < 1e-15 {
			panic(fmt.Sprintf("singular matrix: zero diagonal at row %d", i))
		}

		sum := b[i]
		for j := i + 1; j < n; j++ {
			sum -= u.data[i][j] * x[j]
		}
		x[i] = sum / u.data[i][i]
	}

	return x
}

// SolveLowerTriangular solves Lx = b where L is lower triangular
func SolveLowerTriangular(l *Matrix, b []float64) []float64 {
	if !l.IsSquare() {
		panic("lower triangular solver requires square matrix")
	}
	if l.rows != len(b) {
		panic("dimension mismatch in triangular solver")
	}

	n := l.rows
	x := make([]float64, n)

	for i := 0; i < n; i++ {
		if math.Abs(l.data[i][i]) < 1e-15 {
			panic(fmt.Sprintf("singular matrix: zero diagonal at row %d", i))
		}

		sum := b[i]
		for j := 0; j < i; j++ {
			sum -= l.data[i][j] * x[j]
		}
		x[i] = sum / l.data[i][i]
	}

	return x
}

// Helper function for min
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Helper function for max
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// AppendColumns appends matrix B as columns to matrix A
func AppendColumns(a, b *Matrix) *Matrix {
	if a.rows != b.rows {
		panic(fmt.Sprintf("row dimension mismatch for column append: %d vs %d", a.rows, b.rows))
	}

	result := New(a.rows, a.cols+b.cols)
	for i := 0; i < a.rows; i++ {
		copy(result.data[i][:a.cols], a.data[i])
		copy(result.data[i][a.cols:], b.data[i])
	}

	return result
}

// AppendRows appends matrix B as rows to matrix A
func AppendRows(a, b *Matrix) *Matrix {
	if a.cols != b.cols {
		panic(fmt.Sprintf("column dimension mismatch for row append: %d vs %d", a.cols, b.cols))
	}

	result := New(a.rows+b.rows, a.cols)
	for i := 0; i < a.rows; i++ {
		copy(result.data[i], a.data[i])
	}
	for i := 0; i < b.rows; i++ {
		copy(result.data[a.rows+i], b.data[i])
	}

	return result
}