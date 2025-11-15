package main

import (
	"fmt"

	// INI ADALAH BAGIAN YANG DIPERBAIKI:
	// Path ini didasarkan pada 'module' di go.mod + path relatif ke pkg/matrix
	"github.com/IRK-23/algeo2-boelangoesonk/pkg/matrix"
)

func main() {
	fmt.Println("--- Menjalankan Pengecekan Cepat Paket Matrix ---")

	// --- 1. Tes Operasi Dasar (Add, Multiply) ---
	fmt.Println("\n[Tes Operasi Dasar]")
	a := matrix.NewFromSlice([][]float64{
		{1, 2},
		{3, 4},
	})
	b := matrix.NewFromSlice([][]float64{
		{5, 6},
		{7, 8},
	})

	fmt.Println("Matrix A:\n", a)
	fmt.Println("Matrix B:\n", b)

	addResult := matrix.Add(a, b)
	fmt.Println("A + B:\n", addResult)

	multResult := matrix.Multiply(a, b)
	fmt.Println("A * B:\n", multResult)

	// --- 2. Tes Eigendecomposition (Penting untuk PCA) ---
	fmt.Println("\n[Tes Eigendecomposition (untuk PCA)]")
	// Matriks simetris
	symmetricMat := matrix.NewFromSlice([][]float64{
		{5, -1},
		{-1, 5},
	})
	fmt.Println("Matrix Simetris (S):\n", symmetricMat)

	// Menggunakan EigenDecompositionSorted dari eigen.go
	eigenResult, err := matrix.EigenDecompositionSorted(symmetricMat, 100, 1e-9)
	if err != nil {
		fmt.Println("Error EigenDecomposition:", err)
	} else {
		fmt.Println("Eigenvalues (Sorted):", eigenResult.Values)
		fmt.Println("Eigenvectors (sebagai kolom V):\n", eigenResult.Vectors)

		// Verifikasi pasangan eigen pertama
		if len(eigenResult.Pairs) > 0 {
			pair1 := eigenResult.Pairs[0]
			// Menggunakan fungsi VerifyEigenPair dari eigen.go
			residual := matrix.VerifyEigenPair(symmetricMat, pair1.Value, pair1.Vector)
			fmt.Printf("Verifikasi Eigenpair 1 (Residu ||Av - λv||): %.2e\n", residual)
		}
	}

	// --- 3. Tes SVD (Penting untuk LSA & PCA) ---
	fmt.Println("\n[Tes SVD (untuk LSA & PCA)]")
	svdMat := matrix.NewFromSlice([][]float64{
		{1, 1},
		{0, 1},
		{1, 0},
	})
	fmt.Println("Matrix C (untuk SVD):\n", svdMat)

	// Menggunakan SVD dari svd.go
	svdResult, err := matrix.SVD(svdMat, 100, 1e-9)
	if err != nil {
		fmt.Println("Error SVD:", err)
	} else {
		fmt.Println("Singular Values (S):", svdResult.S)
		fmt.Println("Matrix U:\n", svdResult.U)
		fmt.Println("Matrix V:\n", svdResult.V)

		// Tes rekonstruksi dari svd.go
		reconstructed := svdResult.Reconstruct()
		fmt.Println("Rekonstruksi (U * Σ * V^T):\n", reconstructed)
	}

	// --- 4. Tes Utilitas (Penting untuk Similarity) ---
	fmt.Println("\n[Tes Utilitas (untuk Similarity)]")
	vec1 := []float64{1, 2, 3}
	vec2 := []float64{1, 5, 1} // Vektor berbeda
	vec3 := []float64{2, 4, 6} // Vektor searah

	// Cosine Similarity dari utils.go
	cosSim12 := matrix.CosineSimilarity(vec1, vec2)
	cosSim13 := matrix.CosineSimilarity(vec1, vec3)
	fmt.Printf("Cosine Similarity (v1, v2): %.4f\n", cosSim12)
	fmt.Printf("Cosine Similarity (v1, v3 - searah): %.4f\n", cosSim13)

	// Euclidean Distance dari utils.go
	euclidDist := matrix.EuclideanDistance(vec1, vec2)
	fmt.Printf("Euclidean Distance (v1, v2): %.4f\n", euclidDist)
}
