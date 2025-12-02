package text

import (
	"fmt"

	"github.com/IRK-23/algeo2-boelangoesonk/pkg/matrix"
)

type LSAModel struct {
	SVD                *matrix.SVDResult
	K                  int
	TermToIndex        map[string]int
	IndexToTerm        map[int]string
	DocToIndex         map[string]int
	IndexToDoc         map[int]string
	DocumentEmbeddings *matrix.Matrix
	TermEmbeddings     *matrix.Matrix
	IDF                []float64
}

func TrainLSA(documents map[string]string, k int) (*LSAModel, error) {
	td := BuildTermDocumentMatrix(documents)

	if td.NumDocs < k {
		k = td.NumDocs
	}
	if td.NumTerms < k {
		k = td.NumTerms
	}

	tfidf, idf := ComputeTFIDF(td)

	svd, err := matrix.TruncatedSVD(tfidf, k, 5000, 1e-6)
	if err != nil {
		return nil, fmt.Errorf("SVD failed: %v", err)
	}

	actualK := len(svd.S)
	docEmbeddings := matrix.Multiply(svd.V, svd.SingularMatrix)
	docEmbeddingsNorm := matrix.NormalizeRows(docEmbeddings)
	termEmbeddings := matrix.Multiply(svd.U, svd.SingularMatrix)

	return &LSAModel{
		SVD:                svd,
		K:                  actualK,
		TermToIndex:        td.TermToIndex,
		IndexToTerm:        td.IndexToTerm,
		DocToIndex:         td.DocToIndex,
		IndexToDoc:         td.IndexToDoc,
		DocumentEmbeddings: docEmbeddingsNorm,
		TermEmbeddings:     termEmbeddings,
		IDF:                idf,
	}, nil
}

func (lsa *LSAModel) GetDocumentEmbedding(docID string) ([]float64, error) {
	docIdx, exists := lsa.DocToIndex[docID]
	if !exists {
		return nil, fmt.Errorf("document ID not found: %s", docID)
	}

	return lsa.DocumentEmbeddings.GetRow(docIdx), nil
}

func (lsa *LSAModel) ComputeSimilarity(docID1, docID2 string) (float64, error) {
	emb1, err := lsa.GetDocumentEmbedding(docID1)
	if err != nil {
		return 0, err
	}

	emb2, err := lsa.GetDocumentEmbedding(docID2)
	if err != nil {
		return 0, err
	}

	return matrix.CosineSimilarity(emb1, emb2), nil
}

func (lsa *LSAModel) FindSimilarDocuments(docID string, k int) ([]string, []float64, error) {
	queryEmb, err := lsa.GetDocumentEmbedding(docID)
	if err != nil {
		return nil, nil, err
	}

	n := lsa.DocumentEmbeddings.Rows()
	similarities := make([]float64, n)

	for i := 0; i < n; i++ {
		docEmb := lsa.DocumentEmbeddings.GetRow(i)
		similarities[i] = matrix.CosineSimilarity(queryEmb, docEmb)
	}

	if k >= n {
		k = n - 1
	}
	topIndices := matrix.TopK(similarities, k+1)

	results := make([]string, 0, k)
	scores := make([]float64, 0, k)

	queryIdx := lsa.DocToIndex[docID]
	for _, idx := range topIndices {
		// Skip dokumen itu sendiri
		if idx != queryIdx && len(results) < k {
			results = append(results, lsa.IndexToDoc[idx])
			scores = append(scores, similarities[idx])
		}
	}

	return results, scores, nil
}

func (lsa *LSAModel) QueryDocument(content string) ([]float64, error) {
	tokenizer := NewTokenizer()
	stopwords := CommonStopwords()
	tokens := tokenizer.Tokenizer(content)
	tokens = RemoveStopwords(tokens, stopwords)
	tokens = StemTokens(tokens)

	queryVec := make([]float64, len(lsa.TermToIndex))
	termFreq := make(map[string]int)

	for _, token := range tokens {
		termFreq[token]++
	}

	totalTerms := float64(len(tokens))
	if totalTerms == 0 {
		return nil, fmt.Errorf("query kosong setelah preprocessing")
	}

	for term, freq := range termFreq {
		if termIdx, exists := lsa.TermToIndex[term]; exists {
			tf := float64(freq) / totalTerms
			queryVec[termIdx] = tf * lsa.IDF[termIdx]
		}
	}

	qU := matrix.MultiplyVector(matrix.Transpose(lsa.SVD.U), queryVec)

	actualK := len(lsa.SVD.S)
	queryEmb := make([]float64, actualK)

	for i := range actualK {
		sigma := lsa.SVD.S[i]
		if sigma > 1e-15 {
			queryEmb[i] = qU[i] / sigma
		} else {
			queryEmb[i] = 0
		}
	}

	queryEmb = matrix.NormalizeVector(queryEmb)
	return queryEmb, nil
}

func (lsa *LSAModel) SearchByQuery(query string, k int) ([]string, []float64, error) {
	queryEmb, err := lsa.QueryDocument(query)
	if err != nil {
		return nil, nil, err
	}

	n := lsa.DocumentEmbeddings.Rows()
	similarities := make([]float64, n)

	for i := range n {
		docEmb := lsa.DocumentEmbeddings.GetRow(i)
		similarities[i] = matrix.CosineSimilarity(queryEmb, docEmb)
	}

	if k > n {
		k = n
	}

	topIndices := matrix.TopK(similarities, k)
	results := make([]string, k)
	scores := make([]float64, k)

	for i, idx := range topIndices {
		results[i] = lsa.IndexToDoc[idx]
		scores[i] = similarities[idx]
	}

	return results, scores, nil
}

func (lsa *LSAModel) GetVarianceExplained() float64 {
	return lsa.SVD.VarianceExplained(lsa.K)
}

func (lsa *LSAModel) GetCumulativeVariance() []float64 {
	return lsa.SVD.CumulativeVarianceExplained()
}
