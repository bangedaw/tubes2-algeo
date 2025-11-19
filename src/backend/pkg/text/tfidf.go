package text

import (
	"math"

	"github.com/IRK-23/algeo2-boelangoesonk/pkg/matrix"
)

func ComputeTFIDF(td *TermDocumentMatrix) *matrix.Matrix {
	m := td.NumTerms
	n := td.NumDocs

	tf := td.Matrix.Copy()

	for j := 0 ; j < n ; j++ {
		col := tf.GetCol(j)
		total := matrix.VectorSum(col)

		if total > 0 {
			for i := 0 ; i < m ; i++ {
				tf.Set(i, j, tf.At(i, j)/total)
			}
		}
	}

	idf := make([]float64, m)
	for i := 0 ; i < m ; i++ {
		df := 0.0
		for j := 0 ; j < n ; j++ {
			if td.Matrix.At(i, j) > 0 {
				df++
			}
		}

		if df > 0 {
			idf[i] = math.Log10(float64(n) / (1.0 + df))
		} else {
			idf[i] = 0.0
		}
	}

	tfidf := matrix.New(m, n)
	for i := 0 ; i < m ; i++ {
		for j := 0 ; j < n ; j++ {
			tfidf.Set(i, j, tf.At(i, j)*idf[i])
		}
	}

	return tfidf
}

func ComputeTFIDFWithSmoothing(td *TermDocumentMatrix, smoothIDF bool) *matrix.Matrix {
	m := td.NumTerms
	n := td.NumDocs

	tf := td.Matrix.Copy()
	for j := 0 ; j < m ; j++ {
		col := tf.GetCol(j)
		total := matrix.VectorSum(col)

		if total > 0 {
			for i := 0 ; i < m ; i++ {
				tf.Set(i, j, tf.At(i, j) / total)
			}
		}
	}

	idf := make([]float64, m)
	for i:= 0 ; i < m ; i++ {
		df := 0.0
		for j := 0 ; j < n ; j++ {
			if td.Matrix.At(i, j) > 0 {
				df++
			}
		}

		if smoothIDF {
			idf[i] = math.Log10((float64(n) + 1.0) / (df + 1.0)) + 1.0
		} else {
			idf[i] = math.Log10(float64(n) / (1.0 + df))
		}
	}

	tfidf := matrix.New(m, n)
	for i := 0 ; i < m ; i++ {
		for j := 0 ; j < n ; j++ {
			tfidf.Set(i, j, tf.At(i, j)*idf[i])
		}
	}

	return tfidf
}
