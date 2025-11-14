package matrix

import (
	"fmt"
	"math"
)

// Matrix represents a 2D matrix with float64 elements
type Matrix struct {
	rows int
	cols int
	data [][]float64
}

// New creates a new matrix with given dimensions, initialized with zeros
func New(rows, cols int) *Matrix {
	if rows <= 0 || cols <= 0 {
		return nil
	}
	
	data := make([][]float64, rows)
	for i := range data {
		data[i] = make([]float64, cols)
	}
	
	return &Matrix{
		rows: rows,
		cols: cols,
		data: data,
	}
}

// NewFromSlice creates a matrix from a 2D slice
func NewFromSlice(data [][]float64) *Matrix {
	if len(data) == 0 || len(data[0]) == 0 {
		return nil
	}
	
	rows := len(data)
	cols := len(data[0])
	
	// Validate that all rows have the same length
	for i := range data {
		if len(data[i]) != cols {
			return nil
		}
	}
	
	// Deep copy the data
	newData := make([][]float64, rows)
	for i := range data {
		newData[i] = make([]float64, cols)
		copy(newData[i], data[i])
	}
	
	return &Matrix{
		rows: rows,
		cols: cols,
		data: newData,
	}
}

// NewFromVector creates a column matrix from a 1D slice
func NewFromVector(vec []float64) *Matrix {
	if len(vec) == 0 {
		return nil
	}
	
	rows := len(vec)
	data := make([][]float64, rows)
	for i := range data {
		data[i] = []float64{vec[i]}
	}
	
	return &Matrix{
		rows: rows,
		cols: 1,
		data: data,
	}
}

// Identity creates an identity matrix of size n x n
func Identity(n int) *Matrix {
	if n <= 0 {
		return nil
	}
	
	m := New(n, n)
	for i := 0; i < n; i++ {
		m.data[i][i] = 1.0
	}
	
	return m
}

// Zeros creates a matrix filled with zeros
func Zeros(rows, cols int) *Matrix {
	return New(rows, cols)
}

// Ones creates a matrix filled with ones
func Ones(rows, cols int) *Matrix {
	if rows <= 0 || cols <= 0 {
		return nil
	}
	
	m := New(rows, cols)
	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			m.data[i][j] = 1.0
		}
	}
	
	return m
}

// Diagonal creates a diagonal matrix from a slice of values
func Diagonal(values []float64) *Matrix {
	n := len(values)
	if n == 0 {
		return nil
	}
	
	m := New(n, n)
	for i := 0; i < n; i++ {
		m.data[i][i] = values[i]
	}
	
	return m
}

// Rows returns the number of rows
func (m *Matrix) Rows() int {
	return m.rows
}

// Cols returns the number of columns
func (m *Matrix) Cols() int {
	return m.cols
}

// Shape returns the dimensions (rows, cols) of the matrix
func (m *Matrix) Shape() (int, int) {
	return m.rows, m.cols
}

// At returns the value at position (i, j)
func (m *Matrix) At(i, j int) float64 {
	if i < 0 || i >= m.rows || j < 0 || j >= m.cols {
		panic(fmt.Sprintf("index out of bounds: (%d, %d) for matrix of size (%d, %d)", i, j, m.rows, m.cols))
	}
	return m.data[i][j]
}

// Set sets the value at position (i, j)
func (m *Matrix) Set(i, j int, val float64) {
	if i < 0 || i >= m.rows || j < 0 || j >= m.cols {
		panic(fmt.Sprintf("index out of bounds: (%d, %d) for matrix of size (%d, %d)", i, j, m.rows, m.cols))
	}
	m.data[i][j] = val
}

// GetRow returns a copy of the i-th row as a slice
func (m *Matrix) GetRow(i int) []float64 {
	if i < 0 || i >= m.rows {
		panic(fmt.Sprintf("row index out of bounds: %d for matrix with %d rows", i, m.rows))
	}
	
	row := make([]float64, m.cols)
	copy(row, m.data[i])
	return row
}

// GetCol returns a copy of the j-th column as a slice
func (m *Matrix) GetCol(j int) []float64 {
	if j < 0 || j >= m.cols {
		panic(fmt.Sprintf("column index out of bounds: %d for matrix with %d columns", j, m.cols))
	}
	
	col := make([]float64, m.rows)
	for i := 0; i < m.rows; i++ {
		col[i] = m.data[i][j]
	}
	return col
}

// SetRow sets the i-th row from a slice
func (m *Matrix) SetRow(i int, row []float64) {
	if i < 0 || i >= m.rows {
		panic(fmt.Sprintf("row index out of bounds: %d for matrix with %d rows", i, m.rows))
	}
	if len(row) != m.cols {
		panic(fmt.Sprintf("row length mismatch: got %d, expected %d", len(row), m.cols))
	}
	
	copy(m.data[i], row)
}

// SetCol sets the j-th column from a slice
func (m *Matrix) SetCol(j int, col []float64) {
	if j < 0 || j >= m.cols {
		panic(fmt.Sprintf("column index out of bounds: %d for matrix with %d columns", j, m.cols))
	}
	if len(col) != m.rows {
		panic(fmt.Sprintf("column length mismatch: got %d, expected %d", len(col), m.rows))
	}
	
	for i := 0; i < m.rows; i++ {
		m.data[i][j] = col[i]
	}
}

// Copy creates a deep copy of the matrix
func (m *Matrix) Copy() *Matrix {
	newData := make([][]float64, m.rows)
	for i := range m.data {
		newData[i] = make([]float64, m.cols)
		copy(newData[i], m.data[i])
	}
	
	return &Matrix{
		rows: m.rows,
		cols: m.cols,
		data: newData,
	}
}

// ToSlice returns a 2D slice copy of the matrix data
func (m *Matrix) ToSlice() [][]float64 {
	data := make([][]float64, m.rows)
	for i := range m.data {
		data[i] = make([]float64, m.cols)
		copy(data[i], m.data[i])
	}
	return data
}

// ToVector converts a column or row matrix to a 1D slice
func (m *Matrix) ToVector() []float64 {
	if m.cols == 1 {
		// Column vector
		vec := make([]float64, m.rows)
		for i := 0; i < m.rows; i++ {
			vec[i] = m.data[i][0]
		}
		return vec
	} else if m.rows == 1 {
		// Row vector
		vec := make([]float64, m.cols)
		copy(vec, m.data[0])
		return vec
	}
	
	panic("matrix is not a vector (neither single row nor single column)")
}

// IsSquare checks if the matrix is square
func (m *Matrix) IsSquare() bool {
	return m.rows == m.cols
}

// IsVector checks if the matrix is a vector (single row or column)
func (m *Matrix) IsVector() bool {
	return m.rows == 1 || m.cols == 1
}

// IsSymmetric checks if the matrix is symmetric (A = A^T)
func (m *Matrix) IsSymmetric() bool {
	if !m.IsSquare() {
		return false
	}
	
	const epsilon = 1e-10
	for i := 0; i < m.rows; i++ {
		for j := i + 1; j < m.cols; j++ {
			if math.Abs(m.data[i][j]-m.data[j][i]) > epsilon {
				return false
			}
		}
	}
	
	return true
}

// Equals checks if two matrices are equal within a tolerance
func (m *Matrix) Equals(other *Matrix, tolerance float64) bool {
	if m.rows != other.rows || m.cols != other.cols {
		return false
	}
	
	for i := 0; i < m.rows; i++ {
		for j := 0; j < m.cols; j++ {
			if math.Abs(m.data[i][j]-other.data[i][j]) > tolerance {
				return false
			}
		}
	}
	
	return true
}

// Fill sets all elements to the given value
func (m *Matrix) Fill(val float64) {
	for i := 0; i < m.rows; i++ {
		for j := 0; j < m.cols; j++ {
			m.data[i][j] = val
		}
	}
}

// Apply applies a function to each element of the matrix
func (m *Matrix) Apply(f func(float64) float64) {
	for i := 0; i < m.rows; i++ {
		for j := 0; j < m.cols; j++ {
			m.data[i][j] = f(m.data[i][j])
		}
	}
}

// String returns a string representation of the matrix
func (m *Matrix) String() string {
	result := fmt.Sprintf("Matrix[%dx%d]:\n", m.rows, m.cols)
	for i := 0; i < m.rows; i++ {
		result += "["
		for j := 0; j < m.cols; j++ {
			if j > 0 {
				result += " "
			}
			result += fmt.Sprintf("%.6f", m.data[i][j])
		}
		result += "]\n"
	}
	return result
}

// SubMatrix extracts a submatrix from rows [r1:r2) and cols [c1:c2)
func (m *Matrix) SubMatrix(r1, r2, c1, c2 int) *Matrix {
	if r1 < 0 || r2 > m.rows || c1 < 0 || c2 > m.cols || r1 >= r2 || c1 >= c2 {
		panic(fmt.Sprintf("invalid submatrix bounds: rows [%d:%d) cols [%d:%d) for matrix %dx%d",
			r1, r2, c1, c2, m.rows, m.cols))
	}
	
	rows := r2 - r1
	cols := c2 - c1
	sub := New(rows, cols)
	
	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			sub.data[i][j] = m.data[r1+i][c1+j]
		}
	}
	
	return sub
}

// SwapRows swaps two rows in the matrix
func (m *Matrix) SwapRows(i, j int) {
	if i < 0 || i >= m.rows || j < 0 || j >= m.rows {
		panic(fmt.Sprintf("row indices out of bounds: %d, %d for matrix with %d rows", i, j, m.rows))
	}
	
	m.data[i], m.data[j] = m.data[j], m.data[i]
}

// SwapCols swaps two columns in the matrix
func (m *Matrix) SwapCols(i, j int) {
	if i < 0 || i >= m.cols || j < 0 || j >= m.cols {
		panic(fmt.Sprintf("column indices out of bounds: %d, %d for matrix with %d columns", i, j, m.cols))
	}
	
	for r := 0; r < m.rows; r++ {
		m.data[r][i], m.data[r][j] = m.data[r][j], m.data[r][i]
	}
}

// Max returns the maximum value in the matrix
func (m *Matrix) Max() float64 {
	if m.rows == 0 || m.cols == 0 {
		return 0
	}
	
	max := m.data[0][0]
	for i := 0; i < m.rows; i++ {
		for j := 0; j < m.cols; j++ {
			if m.data[i][j] > max {
				max = m.data[i][j]
			}
		}
	}
	return max
}

// Min returns the minimum value in the matrix
func (m *Matrix) Min() float64 {
	if m.rows == 0 || m.cols == 0 {
		return 0
	}
	
	min := m.data[0][0]
	for i := 0; i < m.rows; i++ {
		for j := 0; j < m.cols; j++ {
			if m.data[i][j] < min {
				min = m.data[i][j]
			}
		}
	}
	return min
}

// Sum returns the sum of all elements
func (m *Matrix) Sum() float64 {
	sum := 0.0
	for i := 0; i < m.rows; i++ {
		for j := 0; j < m.cols; j++ {
			sum += m.data[i][j]
		}
	}
	return sum
}

// Mean returns the mean of all elements
func (m *Matrix) Mean() float64 {
	if m.rows == 0 || m.cols == 0 {
		return 0
	}
	return m.Sum() / float64(m.rows*m.cols)
}