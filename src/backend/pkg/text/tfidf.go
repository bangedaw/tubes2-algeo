package text

import (
	"math"
	"github.com/IRK-23/algeo2-boelangoesonk/pkg/matrix"
)

func ComputeTFIDF(td *TermDocumentMatrix) (*matrix.Matrix, []float64) {
	m := td.NumTerms
	n := td.NumDocs

	tfidf := matrix.New(m, n)
	idf := make([]float64, m)

	// Hitung IDF
	for i := 0; i < m; i++ {
		df := 0.0
		for j := 0; j < n; j++ {
			if td.Matrix.At(i, j) > 0 {
				df++
			}
		}
		if df > 0 {
			idf[i] = math.Log10(float64(n) / (1.0 + df))
		}
	}

	// Hitung TF-IDF
	for j := 0; j < n; j++ {
		col := td.Matrix.GetCol(j)
		docTotalTerms := matrix.VectorSum(col)

		if docTotalTerms > 0 {
			for i := 0; i < m; i++ {
				rawCount := td.Matrix.At(i, j)
				if rawCount > 0 {
					tf := rawCount / docTotalTerms
					val := tf * idf[i]
					tfidf.Set(i, j, val)
				}
			}
		}
	}

	return tfidf, idf
}