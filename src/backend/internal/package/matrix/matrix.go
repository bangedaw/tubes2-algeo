package matrix

import (
	"fmt"
	"math"
	"strings"
)

// Matrix represents a 2D matrix with float64 elements.
// Data is stored in a 1D slice in row-major order.
type Matrix struct {
	rows   int
	cols   int
	stride int
	data   []float64
}

// New creates a new matrix with given dimensions, initialized with zeros.
func New(rows, cols int) *Matrix {
	if rows <= 0 || cols <= 0 {
		return nil
	}
	// Data for a new matrix is always contiguous.
	data := make([]float64, rows*cols)
	return &Matrix{
		rows:   rows,
		cols:   cols,
		stride: cols, // Stride equals cols for contiguous data
		data:   data,
	}
}

// NewFromSlice creates a new matrix from a 2D slice.
func NewFromSlice(data [][]float64) *Matrix {
	if len(data) == 0 || len(data[0]) == 0 {
		return nil
	}

	rows := len(data)
	cols := len(data[0])
	m := New(rows, cols)

	for i := 0; i < rows; i++ {
		if len(data[i]) != cols {
			// Jagged slices are invalid
			return nil
		}
		// Copy row data into the 1D slice
		copy(m.data[i*m.stride:i*m.stride+cols], data[i])
	}

	return m
}

// NewFromVector creates a column matrix (n x 1) from a 1D slice.
func NewFromVector(vec []float64) *Matrix {
	if len(vec) == 0 {
		return nil
	}

	rows := len(vec)
	cols := 1
	m := New(rows, cols) // Stride will be 1
	copy(m.data, vec)

	return m
}

// NewFromRowVector creates a row matrix (1 x n) from a 1D slice.
func NewFromRowVector(vec []float64) *Matrix {
	if len(vec) == 0 {
		return nil
	}

	rows := 1
	cols := len(vec)
	m := New(rows, cols) // Stride will be cols
	copy(m.data, vec)

	return m
}

// Identity creates an identity matrix of size n x n.
func Identity(n int) *Matrix {
	if n <= 0 {
		return nil
	}
	m := New(n, n)
	for i := 0; i < n; i++ {
		m.data[i*m.stride+i] = 1.0 // Diagonal index (i, i)
	}
	return m
}

// Zeros creates a matrix filled with zeros.
func Zeros(rows, cols int) *Matrix {
	return New(rows, cols)
}

// Ones creates a matrix filled with ones.
func Ones(rows, cols int) *Matrix {
	m := New(rows, cols)
	if m == nil {
		return nil
	}
	for i := 0; i < m.rows; i++ {
		// Must fill row-by-row to respect stride
		row := m.data[i*m.stride : i*m.stride+m.cols]
		for j := range row {
			row[j] = 1.0
		}
	}
	return m
}

// Diagonal creates a diagonal matrix from a slice of values.
func Diagonal(values []float64) *Matrix {
	n := len(values)
	if n == 0 {
		return nil
	}
	m := New(n, n)
	for i := 0; i < n; i++ {
		m.data[i*m.stride+i] = values[i] // Diagonal index (i, i)
	}
	return m
}

// Rows returns the number of rows.
func (m *Matrix) Rows() int {
	return m.rows
}

// Cols returns the number of columns.
func (m *Matrix) Cols() int {
	return m.cols
}

// Stride returns the stride (row-to-row distance) of the matrix.
func (m *Matrix) Stride() int {
	return m.stride
}

// Shape returns the dimensions (rows, cols).
func (m *Matrix) Shape() (int, int) {
	return m.rows, m.cols
}

// Data returns the underlying 1D data slice.
func (m *Matrix) Data() []float64 {
	return m.data
}

// At returns the value at position (i, j).
func (m *Matrix) At(i, j int) float64 {
	if i < 0 || i >= m.rows || j < 0 || j >= m.cols {
		panic(fmt.Sprintf("index out of bounds: (%d, %d) for matrix of size (%d, %d)", i, j, m.rows, m.cols))
	}
	return m.data[i*m.stride+j]
}

// Set sets the value at position (i, j).
func (m *Matrix) Set(i, j int, val float64) {
	if i < 0 || i >= m.rows || j < 0 || j >= m.cols {
		panic(fmt.Sprintf("index out of bounds: (%d, %d) for matrix of size (%d, %d)", i, j, m.rows, m.cols))
	}
	m.data[i*m.stride+j] = val
}

// GetRow returns a copy of the row as a slice.
func (m *Matrix) GetRow(i int) []float64 {
	if i < 0 || i >= m.rows {
		panic(fmt.Sprintf("row index out of bounds: %d for matrix with %d rows", i, m.rows))
	}
	row := make([]float64, m.cols)
	copy(row, m.data[i*m.stride:i*m.stride+m.cols])
	return row
}

// GetCol returns a copy of the j column as a slice.
func (m *Matrix) GetCol(j int) []float64 {
	if j < 0 || j >= m.cols {
		panic(fmt.Sprintf("column index out of bounds: %d for matrix with %d columns", j, m.cols))
	}
	col := make([]float64, m.rows)
	for i := 0; i < m.rows; i++ {
		col[i] = m.data[i*m.stride+j]
	}
	return col
}

// SetRow sets the i row from a slice.
func (m *Matrix) SetRow(i int, row []float64) {
	if i < 0 || i >= m.rows {
		panic(fmt.Sprintf("row index out of bounds: %d for matrix with %d rows", i, m.rows))
	}
	if len(row) != m.cols {
		panic(fmt.Sprintf("row length mismatch: got %d, expected %d", len(row), m.cols))
	}
	copy(m.data[i*m.stride:i*m.stride+m.cols], row)
}

// SetCol sets the j column from a slice.
func (m *Matrix) SetCol(j int, col []float64) {
	if j < 0 || j >= m.cols {
		panic(fmt.Sprintf("column index out of bounds: %d for matrix with %d columns", j, m.cols))
	}
	if len(col) != m.rows {
		panic(fmt.Sprintf("column length mismatch: got %d, expected %d", len(col), m.rows))
	}
	for i := 0; i < m.rows; i++ {
		m.data[i*m.stride+j] = col[i]
	}
}

// Copy creates a new, contiguous deep copy of the matrix data.
func (m *Matrix) Copy() *Matrix {
	c := New(m.rows, m.cols)
	for i := 0; i < m.rows; i++ {
		src := m.data[i*m.stride : i*m.stride+m.cols]
		dst := c.data[i*c.stride : i*c.stride+m.cols]
		copy(dst, src)
	}
	return c
}

// View returns a new Matrix header that shares the same underlying data.
func (m *Matrix) View(r1, r2, c1, c2 int) *Matrix {
	if r1 < 0 || r2 > m.rows || c1 < 0 || c2 > m.cols || r1 >= r2 || c1 >= c2 {
		panic(fmt.Sprintf("invalid view bounds: rows [%d:%d) cols [%d:%d) for matrix %dx%d",
			r1, r2, c1, c2, m.rows, m.cols))
	}

	// Calculate the new data starting point
	dataStart := r1*m.stride + c1

	return &Matrix{
		rows:   r2 - r1,
		cols:   c2 - c1,
		stride: m.stride, // Stride is inherited from the parent
		data:   m.data[dataStart:],
	}
}

// ToSlice returns a 2D slice representation of the matrix data.
func (m *Matrix) ToSlice() [][]float64 {
	data := make([][]float64, m.rows)
	for i := 0; i < m.rows; i++ {
		data[i] = make([]float64, m.cols)
		copy(data[i], m.data[i*m.stride:i*m.stride+m.cols])
	}
	return data
}

// ToVector converts a column or row matrix to a 1D slice.
func (m *Matrix) ToVector() []float64 {
	if m.cols == 1 {
		return m.GetCol(0)
	} else if m.rows == 1 {
		return m.GetRow(0)
	}
	panic("matrix is not a vector (neither single row nor single column)")
}

// IsSquare checks if the matrix is square.
func (m *Matrix) IsSquare() bool {
	return m.rows == m.cols
}

// IsVector checks if the matrix is a vector.
func (m *Matrix) IsVector() bool {
	return m.rows == 1 || m.cols == 1
}

// IsSymmetric checks if the matrix is symmetric.
func (m *Matrix) IsSymmetric() bool {
	if !m.IsSquare() {
		return false
	}
	const epsilon = 1e-10
	for i := 0; i < m.rows; i++ {
		for j := i + 1; j < m.cols; j++ {
			// (i, j) vs (j, i)
			if math.Abs(m.data[i*m.stride+j]-m.data[j*m.stride+i]) > epsilon {
				return false
			}
		}
	}
	return true
}

// Equals checks if two matrices are equal within a tolerance.
func (m *Matrix) Equals(other *Matrix, tolerance float64) bool {
	if m.rows != other.rows || m.cols != other.cols {
		return false
	}
	for i := 0; i < m.rows; i++ {
		for j := 0; j < m.cols; j++ {
			val1 := m.data[i*m.stride+j]
			val2 := other.data[i*other.stride+j]
			if math.Abs(val1-val2) > tolerance {
				return false
			}
		}
	}
	return true
}

// Fill sets all elements to the given value.
func (m *Matrix) Fill(val float64) {
	for i := 0; i < m.rows; i++ {
		row := m.data[i*m.stride : i*m.stride+m.cols]
		for j := range row {
			row[j] = val
		}
	}
}

// Apply applies a function to each element of the matrix.
func (m *Matrix) Apply(f func(float64) float64) {
	for i := 0; i < m.rows; i++ {
		row := m.data[i*m.stride : i*m.stride+m.cols]
		for j := range row {
			row[j] = f(row[j])
		}
	}
}

// String returns a string representation of the matrix.
func (m *Matrix) String() string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Matrix[%dx%d]:\n", m.rows, m.cols))
	for i := 0; i < m.rows; i++ {
		sb.WriteString("[")
		for j := 0; j < m.cols; j++ {
			if j > 0 {
				sb.WriteString(" ")
			}
			sb.WriteString(fmt.Sprintf("%.6f", m.data[i*m.stride+j]))
		}
		sb.WriteString("]\n")
	}
	return sb.String()
}

// SubMatrix extracts a copy of the submatrix from rows r1:r2 and cols c1:c2.
func (m *Matrix) SubMatrix(r1, r2, c1, c2 int) *Matrix {
	if r1 < 0 || r2 > m.rows || c1 < 0 || c2 > m.cols || r1 >= r2 || c1 >= c2 {
		panic(fmt.Sprintf("invalid submatrix bounds: rows [%d:%d) cols [%d:%d) for matrix %dx%d",
			r1, r2, c1, c2, m.rows, m.cols))
	}

	rows := r2 - r1
	cols := c2 - c1
	sub := New(rows, cols)

	for i := 0; i < rows; i++ {
		// Copy the row segment
		src := m.data[(r1+i)*m.stride+c1 : (r1+i)*m.stride+c2]
		dst := sub.data[i*sub.stride : i*sub.stride+cols]
		copy(dst, src)
	}
	return sub
}

// SwapRows swaps two rows i and j inplace.
func (m *Matrix) SwapRows(i, j int) {
	if i < 0 || i >= m.rows || j < 0 || j >= m.rows {
		panic(fmt.Sprintf("row indices out of bounds: %d, %d for matrix with %d rows", i, j, m.rows))
	}
	if i == j {
		return
	}

	rowI := m.data[i*m.stride : i*m.stride+m.cols]
	rowJ := m.data[j*m.stride : j*m.stride+m.cols]

	// Swap element by element
	for k := 0; k < m.cols; k++ {
		rowI[k], rowJ[k] = rowJ[k], rowI[k]
	}
}

// SwapCols swaps two columns i and j in place.
func (m *Matrix) SwapCols(i, j int) {
	if i < 0 || i >= m.cols || j < 0 || j >= m.cols {
		panic(fmt.Sprintf("column indices out of bounds: %d, %d for matrix with %d columns", i, j, m.cols))
	}
	if i == j {
		return
	}

	for r := 0; r < m.rows; r++ {
		idxI := r*m.stride + i
		idxJ := r*m.stride + j
		m.data[idxI], m.data[idxJ] = m.data[idxJ], m.data[idxI]
	}
}

// Max returns the maximum value in the matrix.
func (m *Matrix) Max() float64 {
	if m.rows == 0 || m.cols == 0 {
		return 0
	}
	max := m.data[0*m.stride+0]
	for i := 0; i < m.rows; i++ {
		row := m.data[i*m.stride : i*m.stride+m.cols]
		for _, v := range row {
			if v > max {
				max = v
			}
		}
	}
	return max
}

// Min returns the minimum value in the matrix.
func (m *Matrix) Min() float64 {
	if m.rows == 0 || m.cols == 0 {
		return 0
	}
	min := m.data[0*m.stride+0]
	for i := 0; i < m.rows; i++ {
		row := m.data[i*m.stride : i*m.stride+m.cols]
		for _, v := range row {
			if v < min {
				min = v
			}
		}
	}
	return min
}

// Sum returns the sum of all elements.
func (m *Matrix) Sum() float64 {
	sum := 0.0
	for i := 0; i < m.rows; i++ {
		row := m.data[i*m.stride : i*m.stride+m.cols]
		for _, v := range row {
			sum += v
		}
	}
	return sum
}

// Mean returns the mean of all elements.
func (m *Matrix) Mean() float64 {
	if m.rows == 0 || m.cols == 0 {
		return 0
	}
	return m.Sum() / float64(m.rows*m.cols)
}
