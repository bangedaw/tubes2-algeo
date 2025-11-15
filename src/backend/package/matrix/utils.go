package matrix

import (
	"fmt"
	"math"
)

// ============================================================================
// Vector Operations
// ============================================================================

// DotProduct computes the dot product of two vectors: a · b
func DotProduct(a, b []float64) float64 {
	if len(a) != len(b) {
		panic(fmt.Sprintf("vector length mismatch in dot product: %d vs %d", len(a), len(b)))
	}
	sum := 0.0
	for i := 0; i < len(a); i++ {
		sum += a[i] * b[i]
	}
	return sum
}

// VectorNorm computes the Euclidean (L2) norm of a vector: ||v||₂
func VectorNorm(v []float64) float64 {
	sum := 0.0
	for i := 0; i < len(v); i++ {
		sum += v[i] * v[i]
	}
	return math.Sqrt(sum)
}

// VectorNormP computes the p-norm of a vector: ||v||_p
func VectorNormP(v []float64, p float64) float64 {
	if p < 1.0 {
		panic("p-norm requires p >= 1")
	}

	if p == 2.0 {
		return VectorNorm(v)
	}

	if math.IsInf(p, 1) {
		// Infinity norm: max(|v_i|)
		maxAbs := 0.0
		for _, val := range v {
			if abs := math.Abs(val); abs > maxAbs {
				maxAbs = abs
			}
		}
		return maxAbs
	}

	sum := 0.0
	for _, val := range v {
		sum += math.Pow(math.Abs(val), p)
	}
	return math.Pow(sum, 1.0/p)
}

// NormalizeVector normalizes a vector to unit length: v / ||v||
func NormalizeVector(v []float64) []float64 {
	norm := VectorNorm(v)
	if norm < 1e-15 {
		return v
	}

	result := make([]float64, len(v))
	for i := 0; i < len(v); i++ {
		result[i] = v[i] / norm
	}
	return result
}

// NormalizeVectorInPlace normalizes a vector in-place
func NormalizeVectorInPlace(v []float64) {
	norm := VectorNorm(v)
	if norm < 1e-15 {
		return
	}

	for i := 0; i < len(v); i++ {
		v[i] /= norm
	}
}

// VectorAdd performs element-wise addition: c = a + b
func VectorAdd(a, b []float64) []float64 {
	if len(a) != len(b) {
		panic(fmt.Sprintf("vector length mismatch: %d vs %d", len(a), len(b)))
	}

	result := make([]float64, len(a))
	for i := 0; i < len(a); i++ {
		result[i] = a[i] + b[i]
	}
	return result
}

// VectorSub performs element-wise subtraction: c = a - b
func VectorSub(a, b []float64) []float64 {
	if len(a) != len(b) {
		panic(fmt.Sprintf("vector length mismatch: %d vs %d", len(a), len(b)))
	}

	result := make([]float64, len(a))
	for i := 0; i < len(a); i++ {
		result[i] = a[i] - b[i]
	}
	return result
}

// VectorScale multiplies vector by scalar: c = α * v
func VectorScale(v []float64, scalar float64) []float64 {
	result := make([]float64, len(v))
	for i := 0; i < len(v); i++ {
		result[i] = v[i] * scalar
	}
	return result
}

// VectorScaleInPlace multiplies vector by scalar in-place
func VectorScaleInPlace(v []float64, scalar float64) {
	for i := 0; i < len(v); i++ {
		v[i] *= scalar
	}
}

// VectorMean computes the mean of vector elements
func VectorMean(v []float64) float64 {
	if len(v) == 0 {
		return 0
	}
	sum := 0.0
	for _, val := range v {
		sum += val
	}
	return sum / float64(len(v))
}

// VectorStd computes the standard deviation of vector elements
func VectorStd(v []float64) float64 {
	if len(v) == 0 {
		return 0
	}

	mean := VectorMean(v)
	sumSqDiff := 0.0
	for _, val := range v {
		diff := val - mean
		sumSqDiff += diff * diff
	}
	return math.Sqrt(sumSqDiff / float64(len(v)))
}

// ============================================================================
// Distance Metrics (for PCA Image Search)
// ============================================================================

// EuclideanDistance computes the Euclidean distance between two vectors
// Used for image similarity in PCA coefficient space
func EuclideanDistance(a, b []float64) float64 {
	if len(a) != len(b) {
		panic(fmt.Sprintf("vector length mismatch: %d vs %d", len(a), len(b)))
	}

	sum := 0.0
	for i := 0; i < len(a); i++ {
		diff := a[i] - b[i]
		sum += diff * diff
	}
	return math.Sqrt(sum)
}

// ManhattanDistance computes the Manhattan (L1) distance
func ManhattanDistance(a, b []float64) float64 {
	if len(a) != len(b) {
		panic(fmt.Sprintf("vector length mismatch: %d vs %d", len(a), len(b)))
	}

	sum := 0.0
	for i := 0; i < len(a); i++ {
		sum += math.Abs(a[i] - b[i])
	}
	return sum
}

// ChebyshevDistance computes the Chebyshev (L∞) distance
func ChebyshevDistance(a, b []float64) float64 {
	if len(a) != len(b) {
		panic(fmt.Sprintf("vector length mismatch: %d vs %d", len(a), len(b)))
	}

	maxDiff := 0.0
	for i := 0; i < len(a); i++ {
		diff := math.Abs(a[i] - b[i])
		if diff > maxDiff {
			maxDiff = diff
		}
	}
	return maxDiff
}

// MinkowskiDistance computes the Minkowski distance with parameter p
func MinkowskiDistance(a, b []float64, p float64) float64 {
	if len(a) != len(b) {
		panic(fmt.Sprintf("vector length mismatch: %d vs %d", len(a), len(b)))
	}

	if p == 2.0 {
		return EuclideanDistance(a, b)
	}

	sum := 0.0
	for i := 0; i < len(a); i++ {
		sum += math.Pow(math.Abs(a[i]-b[i]), p)
	}
	return math.Pow(sum, 1.0/p)
}

// ============================================================================
// Similarity Metrics (for LSA Text Search)
// ============================================================================

// CosineSimilarity computes cosine similarity: (a · b) / (||a|| ||b||)
// Returns value in [-1, 1], where 1 means identical direction
// CRITICAL for LSA document similarity
func CosineSimilarity(a, b []float64) float64 {
	if len(a) != len(b) {
		panic(fmt.Sprintf("vector length mismatch: %d vs %d", len(a), len(b)))
	}

	dotProd := DotProduct(a, b)
	normA := VectorNorm(a)
	normB := VectorNorm(b)

	if normA < 1e-15 || normB < 1e-15 {
		return 0.0
	}

	similarity := dotProd / (normA * normB)
	
	// Clamp to [-1, 1] due to numerical errors
	if similarity > 1.0 {
		similarity = 1.0
	} else if similarity < -1.0 {
		similarity = -1.0
	}

	return similarity
}

// CosineDistance computes cosine distance: 1 - cosine_similarity
func CosineDistance(a, b []float64) float64 {
	return 1.0 - CosineSimilarity(a, b)
}

// PearsonCorrelation computes Pearson correlation coefficient
func PearsonCorrelation(a, b []float64) float64 {
	if len(a) != len(b) {
		panic(fmt.Sprintf("vector length mismatch: %d vs %d", len(a), len(b)))
	}

	n := len(a)
	if n == 0 {
		return 0
	}

	meanA := VectorMean(a)
	meanB := VectorMean(b)

	numerator := 0.0
	sumSqA := 0.0
	sumSqB := 0.0

	for i := 0; i < n; i++ {
		diffA := a[i] - meanA
		diffB := b[i] - meanB
		numerator += diffA * diffB
		sumSqA += diffA * diffA
		sumSqB += diffB * diffB
	}

	denominator := math.Sqrt(sumSqA * sumSqB)
	if denominator < 1e-15 {
		return 0.0
	}

	return numerator / denominator
}

// JaccardSimilarity computes Jaccard similarity for binary vectors
func JaccardSimilarity(a, b []float64) float64 {
	if len(a) != len(b) {
		panic(fmt.Sprintf("vector length mismatch: %d vs %d", len(a), len(b)))
	}

	intersection := 0.0
	union := 0.0

	for i := 0; i < len(a); i++ {
		if a[i] != 0 || b[i] != 0 {
			union += 1.0
			if a[i] != 0 && b[i] != 0 {
				intersection += 1.0
			}
		}
	}

	if union < 1e-15 {
		return 0.0
	}

	return intersection / union
}

// ============================================================================
// Matrix Column/Row Operations
// ============================================================================

// MeanCenterColumns subtracts mean from each column (for PCA preprocessing)
func MeanCenterColumns(m *Matrix) *Matrix {
	result := m.Copy()
	
	for j := 0; j < m.cols; j++ {
		col := m.GetCol(j)
		mean := VectorMean(col)
		
		for i := 0; i < m.rows; i++ {
			result.data[i*result.stride+j] -= mean
		}
	}
	
	return result
}

// MeanCenterRows subtracts mean from each row
func MeanCenterRows(m *Matrix) *Matrix {
	result := m.Copy()
	
	for i := 0; i < m.rows; i++ {
		row := m.GetRow(i)
		mean := VectorMean(row)
		
		for j := 0; j < m.cols; j++ {
			result.data[i*result.stride+j] -= mean
		}
	}
	
	return result
}

// StandardizeColumns standardizes each column to mean=0, std=1
func StandardizeColumns(m *Matrix) *Matrix {
	result := m.Copy()
	
	for j := 0; j < m.cols; j++ {
		col := m.GetCol(j)
		mean := VectorMean(col)
		std := VectorStd(col)
		
		if std < 1e-15 {
			std = 1.0 // Avoid division by zero
		}
		
		for i := 0; i < m.rows; i++ {
			result.data[i*result.stride+j] = (m.data[i*m.stride+j] - mean) / std
		}
	}
	
	return result
}

// NormalizeColumns normalizes each column to unit length
func NormalizeColumns(m *Matrix) *Matrix {
	result := m.Copy()
	
	for j := 0; j < m.cols; j++ {
		col := m.GetCol(j)
		norm := VectorNorm(col)
		
		if norm < 1e-15 {
			continue
		}
		
		for i := 0; i < m.rows; i++ {
			result.data[i*result.stride+j] /= norm
		}
	}
	
	return result
}

// NormalizeRows normalizes each row to unit length
func NormalizeRows(m *Matrix) *Matrix {
	result := m.Copy()
	
	for i := 0; i < m.rows; i++ {
		row := m.GetRow(i)
		norm := VectorNorm(row)
		
		if norm < 1e-15 {
			continue
		}
		
		for j := 0; j < m.cols; j++ {
			result.data[i*result.stride+j] /= norm
		}
	}
	
	return result
}

// ComputeColumnMeans returns mean of each column
func ComputeColumnMeans(m *Matrix) []float64 {
	means := make([]float64, m.cols)
	
	for j := 0; j < m.cols; j++ {
		col := m.GetCol(j)
		means[j] = VectorMean(col)
	}
	
	return means
}

// ComputeRowMeans returns mean of each row
func ComputeRowMeans(m *Matrix) []float64 {
	means := make([]float64, m.rows)
	
	for i := 0; i < m.rows; i++ {
		row := m.GetRow(i)
		means[i] = VectorMean(row)
	}
	
	return means
}

// ============================================================================
// Pairwise Distance/Similarity Matrices
// ============================================================================

// PairwiseEuclideanDistances computes all pairwise Euclidean distances
// Returns n×n matrix where D[i][j] = distance(row_i, row_j)
func PairwiseEuclideanDistances(m *Matrix) *Matrix {
	n := m.rows
	distances := New(n, n)
	
	for i := 0; i < n; i++ {
		rowI := m.GetRow(i)
		
		for j := i; j < n; j++ {
			if i == j {
				distances.data[i*distances.stride+j] = 0.0
			} else {
				rowJ := m.GetRow(j)
				dist := EuclideanDistance(rowI, rowJ)
				distances.data[i*distances.stride+j] = dist
				distances.data[j*distances.stride+i] = dist // Symmetric
			}
		}
	}
	
	return distances
}

// PairwiseCosineSimilarities computes all pairwise cosine similarities
// Returns n×n matrix where S[i][j] = cosine_similarity(row_i, row_j)
// CRITICAL for LSA: finding similar documents
func PairwiseCosineSimilarities(m *Matrix) *Matrix {
	n := m.rows
	similarities := New(n, n)
	
	for i := 0; i < n; i++ {
		rowI := m.GetRow(i)
		
		for j := i; j < n; j++ {
			if i == j {
				similarities.data[i*similarities.stride+j] = 1.0
			} else {
				rowJ := m.GetRow(j)
				sim := CosineSimilarity(rowI, rowJ)
				similarities.data[i*similarities.stride+j] = sim
				similarities.data[j*similarities.stride+i] = sim // Symmetric
			}
		}
	}
	
	return similarities
}

// ============================================================================
// Utility Functions
// ============================================================================

// Clamp restricts a value to a range [min, max]
func Clamp(val, min, max float64) float64 {
	if val < min {
		return min
	}
	if val > max {
		return max
	}
	return val
}

// Linspace generates n evenly spaced values between start and end
func Linspace(start, end float64, n int) []float64 {
	if n <= 0 {
		return nil
	}
	if n == 1 {
		return []float64{start}
	}

	result := make([]float64, n)
	step := (end - start) / float64(n-1)
	
	for i := 0; i < n; i++ {
		result[i] = start + float64(i)*step
	}
	
	return result
}

// ArgMax returns the index of the maximum value in a slice
func ArgMax(v []float64) int {
	if len(v) == 0 {
		return -1
	}

	maxIdx := 0
	maxVal := v[0]

	for i := 1; i < len(v); i++ {
		if v[i] > maxVal {
			maxVal = v[i]
			maxIdx = i
		}
	}

	return maxIdx
}

// ArgMin returns the index of the minimum value in a slice
func ArgMin(v []float64) int {
	if len(v) == 0 {
		return -1
	}

	minIdx := 0
	minVal := v[0]

	for i := 1; i < len(v); i++ {
		if v[i] < minVal {
			minVal = v[i]
			minIdx = i
		}
	}

	return minIdx
}

// ArgSort returns indices that would sort the slice in ascending order
func ArgSort(v []float64) []int {
	n := len(v)
	indices := make([]int, n)
	for i := 0; i < n; i++ {
		indices[i] = i
	}

	// Simple insertion sort for indices
	for i := 1; i < n; i++ {
		key := indices[i]
		keyVal := v[key]
		j := i - 1

		for j >= 0 && v[indices[j]] > keyVal {
			indices[j+1] = indices[j]
			j--
		}
		indices[j+1] = key
	}

	return indices
}

// ArgSortDescending returns indices that would sort the slice in descending order
func ArgSortDescending(v []float64) []int {
	n := len(v)
	indices := make([]int, n)
	for i := 0; i < n; i++ {
		indices[i] = i
	}

	// Simple insertion sort for indices (descending)
	for i := 1; i < n; i++ {
		key := indices[i]
		keyVal := v[key]
		j := i - 1

		for j >= 0 && v[indices[j]] < keyVal {
			indices[j+1] = indices[j]
			j--
		}
		indices[j+1] = key
	}

	return indices
}

// TopK returns indices of k largest values
func TopK(v []float64, k int) []int {
	if k > len(v) {
		k = len(v)
	}

	sorted := ArgSortDescending(v)
	return sorted[:k]
}

// BottomK returns indices of k smallest values
func BottomK(v []float64, k int) []int {
	if k > len(v) {
		k = len(v)
	}

	sorted := ArgSort(v)
	return sorted[:k]
}

// VectorEquals checks if two vectors are equal within tolerance
func VectorEquals(a, b []float64, tolerance float64) bool {
	if len(a) != len(b) {
		return false
	}

	for i := 0; i < len(a); i++ {
		if math.Abs(a[i]-b[i]) > tolerance {
			return false
		}
	}

	return true
}

// IsZeroVector checks if all elements are close to zero
func IsZeroVector(v []float64, tolerance float64) bool {
	for _, val := range v {
		if math.Abs(val) > tolerance {
			return false
		}
	}
	return true
}

// VectorSum returns the sum of all elements
func VectorSum(v []float64) float64 {
	sum := 0.0
	for _, val := range v {
		sum += val
	}
	return sum
}

// VectorMax returns the maximum value in the vector
func VectorMax(v []float64) float64 {
	if len(v) == 0 {
		return 0
	}

	max := v[0]
	for i := 1; i < len(v); i++ {
		if v[i] > max {
			max = v[i]
		}
	}
	return max
}

// VectorMin returns the minimum value in the vector
func VectorMin(v []float64) float64 {
	if len(v) == 0 {
		return 0
	}

	min := v[0]
	for i := 1; i < len(v); i++ {
		if v[i] < min {
			min = v[i]
		}
	}
	return min
}

// VectorCopy creates a deep copy of a vector
func VectorCopy(v []float64) []float64 {
	result := make([]float64, len(v))
	copy(result, v)
	return result
}