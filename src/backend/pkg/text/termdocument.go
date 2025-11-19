package text

import (
	"github.com/IRK-23/algeo2-boelangoesonk/pkg/matrix"
)

type TermDocumentMatrix struct {
	Matrix *matrix.Matrix
	TermToIndex map[string]int
	IndexToTerm map[int]string
	DocToIndex map[string]int
	IndexToDoc map[int]string
	NumTerms int
	NumDocs int
}

func BuildTermDocumentMatrix(documents map[string]string) *TermDocumentMatrix {
	tokenizer := NewTokenizer()
	stopwords := CommonStopwords()

	vocabulary := make(map[string]bool)
	docIDs := make([]string, 0, len(documents))

	for docID := range documents {
		docIDs = append(docIDs, docID)
	}

	docTokens := make(map[string][]string)
	for docID, content := range documents {
		tokens := tokenizer.Tokenizer(content)
		tokens = RemoveStopwords(tokens, stopwords)

		tokens = StemTokens(tokens)
		docTokens[docID] = tokens

		for _, token := range tokens {
			vocabulary[token] = true
		}
	}

	termList := make([]string, 0, len(vocabulary))
	for term := range vocabulary {
		termList = append(termList, term)
	}

	termToIndex := make(map[string]int)
	indexToTerm := make(map[int]string)
	for i, term := range termList {
		termToIndex[term] = i
		indexToTerm[i] = term
	}

	docToIndex := make(map[string]int)
	indexToDoc := make(map[int]string)
	for i, docID := range docIDs {
		docToIndex[docID] = i
		indexToDoc[i] = docID
	}

	m := len(termList)
	n := len(docIDs)
	tdMatrix := matrix.New(m, n)

	for docID, tokens := range docTokens {
		docIdx := docToIndex[docID]
		termFreq := make(map[string]int)

		for _, token := range tokens {
			termFreq[token]++
		}

		for term, freq := range termFreq {
			termIdx := termToIndex[term]
			tdMatrix.Set(termIdx, docIdx, float64(freq))
		}
	}

	return &TermDocumentMatrix{
		Matrix: tdMatrix,
		TermToIndex: termToIndex,
		IndexToTerm: indexToTerm,
		DocToIndex: docToIndex,
		IndexToDoc: indexToDoc,
		NumTerms: m,
		NumDocs: n,
	}
}

func (td *TermDocumentMatrix) GetTermFrequency(term string, docID string) float64 {
	termIdx, termExists := td.TermToIndex[term]
	docIdx, docExists := td.DocToIndex[docID]

	if !termExists || !docExists {
		return 0.0
	}

	return td.Matrix.At(termIdx, docIdx)
}