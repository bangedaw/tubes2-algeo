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

	docTokens := make(map[string][]string)
	
	termDocFreq := make(map[string]int)

	docIDs := make([]string, 0, len(documents))

	for docID, content := range documents {
		docIDs = append(docIDs, docID)
		
		tokens := tokenizer.Tokenizer(content)
		tokens = RemoveStopwords(tokens, stopwords)
		tokens = StemTokens(tokens)
		
		docTokens[docID] = tokens

		seenInThisDoc := make(map[string]bool)
		for _, token := range tokens {
			if !seenInThisDoc[token] {
				termDocFreq[token]++
				seenInThisDoc[token] = true
			}
		}
	}

	minDocFreq := 1
	
	vocabulary := make([]string, 0, len(termDocFreq))
	for term, freq := range termDocFreq {
		if freq >= minDocFreq {
			vocabulary = append(vocabulary, term)
		}
	}

	termToIndex := make(map[string]int)
	indexToTerm := make(map[int]string)
	for i, term := range vocabulary {
		termToIndex[term] = i
		indexToTerm[i] = term
	}

	docToIndex := make(map[string]int)
	indexToDoc := make(map[int]string)
	for i, docID := range docIDs {
		docToIndex[docID] = i
		indexToDoc[i] = docID
	}

	m := len(vocabulary)
	n := len(docIDs)
	
	tdMatrix := matrix.New(m, n)

	for docID, tokens := range docTokens {
		docIdx := docToIndex[docID]
		
		localTermFreq := make(map[string]int)
		for _, token := range tokens {
			if _, exists := termToIndex[token]; exists {
				localTermFreq[token]++
			}
		}

		for term, freq := range localTermFreq {
			termIdx := termToIndex[term]
			tdMatrix.Set(termIdx, docIdx, float64(freq))
		}
	}

	return &TermDocumentMatrix{
		Matrix:      tdMatrix,
		TermToIndex: termToIndex,
		IndexToTerm: indexToTerm,
		DocToIndex:  docToIndex,
		IndexToDoc:  indexToDoc,
		NumTerms:    m,
		NumDocs:     n,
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