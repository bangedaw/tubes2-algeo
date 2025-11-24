package matrix

import (
	"fmt"
	"math"
	"runtime"
	"sync"
)

// Add performs element wise addition: C = A + B
func Add(a, b *Matrix) *Matrix {
	if a.rows != b.rows || a.cols != b.cols {
		panic(fmt.Sprintf("matrix dimension mismatch for addition: (%d,%d) + (%d,%d)",
			a.rows, a.cols, b.rows, b.cols))
	}

	result := New(a.rows, a.cols)
	for i := 0; i < a.rows; i++ {
		for j := 0; j < a.cols; j++ {
			result.data[i*result.stride+j] = a.data[i*a.stride+j] + b.data[i*b.stride+j]
		}
	}
	return result
}

// Sub performs element wise subtraction: C = A - B
func Sub(a, b *Matrix) *Matrix {
	if a.rows != b.rows || a.cols != b.cols {
		panic(fmt.Sprintf("matrix dimension mismatch for subtraction: (%d,%d) - (%d,%d)",
			a.rows, a.cols, b.rows, b.cols))
	}

	result := New(a.rows, a.cols)
	for i := 0; i < a.rows; i++ {
		for j := 0; j < a.cols; j++ {
			result.data[i*result.stride+j] = a.data[i*a.stride+j] - b.data[i*b.stride+j]
		}
	}
	return result
}

// Multiply performs matrix multiplication: C = A * B using PARALLELISM (Goroutines)
func Multiply(a, b *Matrix) *Matrix {
	if a.cols != b.rows {
		panic(fmt.Sprintf("matrix dimension mismatch for multiplication: (%d,%d) * (%d,%d)",
			a.rows, a.cols, b.rows, b.cols))
	}

	result := New(a.rows, b.cols)

	bt := Transpose(b)

	numWorkers := runtime.NumCPU()
	
	if a.rows < 64 || (a.rows*a.cols*b.cols) < 100000 {
		numWorkers = 1
	}

	var wg sync.WaitGroup
	rowsPerWorker := (a.rows + numWorkers - 1) / numWorkers

	for w := 0; w < numWorkers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			
			startRow := workerID * rowsPerWorker
			endRow := startRow + rowsPerWorker
			if endRow > a.rows {
				endRow = a.rows
			}

			for i := startRow; i < endRow; i++ {
				for j := 0; j < b.cols; j++ {
					sum := 0.0
					for k := 0; k < a.cols; k++ {
						sum += a.data[i*a.stride+k] * bt.data[j*bt.stride+k]
					}
					result.data[i*result.stride+j] = sum
				}
			}
		}(w)
	}

	wg.Wait()
	return result
}

func MultiplyVector(a *Matrix, v []float64) []float64 {
	if a.cols != len(v) {
		panic(fmt.Sprintf("dimension mismatch for matrix-vector multiplication: (%d,%d) * %d",
			a.rows, a.cols, len(v)))
	}

	result := make([]float64, a.rows)
	
	numWorkers := runtime.NumCPU()
	if a.rows < 1000 {
		numWorkers = 1
	}
	
	var wg sync.WaitGroup
	rowsPerWorker := (a.rows + numWorkers - 1) / numWorkers

	for w := 0; w < numWorkers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			start := workerID * rowsPerWorker
			end := start + rowsPerWorker
			if end > a.rows { end = a.rows }

			for i := start; i < end; i++ {
				sum := 0.0
				for j := 0; j < a.cols; j++ {
					sum += a.data[i*a.stride+j] * v[j]
				}
				result[i] = sum
			}
		}(w)
	}
	wg.Wait()
	
	return result
}

// Scale multiplies all elements by a scalar: B = c * A
func Scale(a *Matrix, scalar float64) *Matrix {
	result := New(a.rows, a.cols)
	for i := 0; i < a.rows; i++ {
		for j := 0; j < a.cols; j++ {
			result.data[i*result.stride+j] = a.data[i*a.stride+j] * scalar
		}
	}
	return result
}

// ScaleInPlace multiplies all elements by a scalar in-place
func (m *Matrix) ScaleInPlace(scalar float64) {
	for i := 0; i < m.rows; i++ {
		for j := 0; j < m.cols; j++ {
			m.data[i*m.stride+j] *= scalar
		}
	}
}

// Transpose returns the transpose of the matrix with Parallel optimization
func Transpose(a *Matrix) *Matrix {
	result := New(a.cols, a.rows)
	
	numWorkers := runtime.NumCPU()
	if a.rows*a.cols < 100000 {
		numWorkers = 1
	}

	var wg sync.WaitGroup
	rowsPerWorker := (a.rows + numWorkers - 1) / numWorkers

	for w := 0; w < numWorkers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			start := workerID * rowsPerWorker
			end := start + rowsPerWorker
			if end > a.rows { end = a.rows }

			for i := start; i < end; i++ {
				for j := 0; j < a.cols; j++ {
					result.data[j*result.stride+i] = a.data[i*a.stride+j]
				}
			}
		}(w)
	}
	wg.Wait()

	return result
}

// Trace returns the trace of a square matrix.
func Trace(a *Matrix) float64 {
	if !a.IsSquare() {
		panic(fmt.Sprintf("trace requires square matrix, got (%d,%d)", a.rows, a.cols))
	}
	trace := 0.0
	for i := 0; i < a.rows; i++ {
		trace += a.data[i*a.stride+i]
	}
	return trace
}

// Determinant computes the determinant of a square matrix.
func Determinant(a *Matrix) float64 {
	if !a.IsSquare() {
		panic(fmt.Sprintf("determinant requires square matrix, got (%d,%d)", a.rows, a.cols))
	}

	n := a.rows
	if n == 1 {
		return a.data[0*a.stride+0]
	}
	if n == 2 {
		return a.data[0*a.stride+0]*a.data[1*a.stride+1] - a.data[0*a.stride+1]*a.data[1*a.stride+0]
	}

	lu := a.Copy()
	permutations := 0

	for k := 0; k < n-1; k++ {
		pivotRow := k
		maxVal := math.Abs(lu.data[k*n+k])
		for i := k + 1; i < n; i++ {
			val := math.Abs(lu.data[i*n+k])
			if val > maxVal {
				maxVal = val
				pivotRow = i
			}
		}

		if pivotRow != k {
			lu.SwapRows(k, pivotRow)
			permutations++
		}

		if math.Abs(lu.data[k*n+k]) < 1e-15 {
			return 0
		}

		for i := k + 1; i < n; i++ {
			factor := lu.data[i*n+k] / lu.data[k*n+k]
			for j := k + 1; j < n; j++ {
				lu.data[i*n+j] -= factor * lu.data[k*n+j]
			}
			lu.data[i*n+k] = 0
		}
	}

	det := 1.0
	for i := 0; i < n; i++ {
		det *= lu.data[i*n+i]
	}

	if permutations%2 == 1 {
		det = -det
	}
	return det
}

// Power raises a square matrix to an integer power.
func Power(a *Matrix, n int) *Matrix {
	if !a.IsSquare() {
		panic(fmt.Sprintf("matrix power requires square matrix, got (%d,%d)", a.rows, a.cols))
	}
	if n == 0 {
		return Identity(a.rows)
	}
	if n < 0 {
		panic("negative matrix powers not implemented (requires inverse)")
	}

	result := Identity(a.rows)
	base := a.Copy()

	for n > 0 {
		if n%2 == 1 {
			result = Multiply(result, base)
		}
		base = Multiply(base, base)
		n /= 2
	}
	return result
}

// FrobeniusNorm computes the Frobenius norm
func FrobeniusNorm(a *Matrix) float64 {
	sum := 0.0
	for i := 0; i < a.rows; i++ {
		row := a.data[i*a.stride : i*a.stride+a.cols]
		for _, v := range row {
			sum += v * v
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
		maxSum := 0.0
		for i := 0; i < a.rows; i++ {
			rowSum := 0.0
			for j := 0; j < a.cols; j++ {
				rowSum += math.Abs(a.data[i*a.stride+j])
			}
			if rowSum > maxSum {
				maxSum = rowSum
			}
		}
		return maxSum
	case "1":
		maxSum := 0.0
		for j := 0; j < a.cols; j++ {
			colSum := 0.0
			for i := 0; i < a.rows; i++ {
				colSum += math.Abs(a.data[i*a.stride+j])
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
	cols := temp.cols

	for col := 0; col < min(temp.rows, temp.cols); col++ {
		pivotRow := -1
		for row := rank; row < temp.rows; row++ {
			if math.Abs(temp.data[row*cols+col]) > epsilon {
				pivotRow = row
				break
			}
		}

		if pivotRow == -1 {
			continue
		}

		if pivotRow != rank {
			temp.SwapRows(pivotRow, rank)
		}

		for row := rank + 1; row < temp.rows; row++ {
			if math.Abs(temp.data[row*cols+col]) > epsilon {
				factor := temp.data[row*cols+col] / temp.data[rank*cols+col]
				for c := col; c < temp.cols; c++ {
					temp.data[row*cols+c] -= factor * temp.data[rank*cols+c]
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
		diag := u.data[i*u.stride+i]
		if math.Abs(diag) < 1e-15 {
			panic(fmt.Sprintf("singular matrix: zero diagonal at row %d", i))
		}

		sum := b[i]
		for j := i + 1; j < n; j++ {
			sum -= u.data[i*u.stride+j] * x[j]
		}
		x[i] = sum / diag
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
		diag := l.data[i*l.stride+i]
		if math.Abs(diag) < 1e-15 {
			panic(fmt.Sprintf("singular matrix: zero diagonal at row %d", i))
		}

		sum := b[i]
		for j := 0; j < i; j++ {
			sum -= l.data[i*l.stride+j] * x[j]
		}
		x[i] = sum / diag
	}
	return x
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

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
	colsA := a.cols
	colsB := b.cols

	for i := 0; i < a.rows; i++ {
		srcA := a.data[i*a.stride : i*a.stride+colsA]
		dstA := result.data[i*result.stride : i*result.stride+colsA]
		copy(dstA, srcA)

		srcB := b.data[i*b.stride : i*b.stride+colsB]
		dstB := result.data[i*result.stride+colsA : i*result.stride+colsA+colsB]
		copy(dstB, srcB)
	}
	return result
}

// AppendRows appends matrix B as rows to matrix A
func AppendRows(a, b *Matrix) *Matrix {
	if a.cols != b.cols {
		panic(fmt.Sprintf("column dimension mismatch for row append: %d vs %d", a.cols, b.cols))
	}

	result := New(a.rows+b.rows, a.cols)
	cols := a.cols
	rowsA := a.rows

	for i := 0; i < a.rows; i++ {
		src := a.data[i*a.stride : i*a.stride+cols]
		dst := result.data[i*result.stride : i*result.stride+cols]
		copy(dst, src)
	}

	for i := 0; i < b.rows; i++ {
		src := b.data[i*b.stride : i*b.stride+cols]
		dst := result.data[(rowsA+i)*result.stride : (rowsA+i)*result.stride+cols]
		copy(dst, src)
	}
	return result
}