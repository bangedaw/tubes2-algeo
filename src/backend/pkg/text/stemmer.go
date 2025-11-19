package text

import (
	"strings"
)

type SimpleStemmer struct{}

func (s *SimpleStemmer) Stem(word string) string {
	if len(word) <= 3 {
		return word
	}

	suffixes := []string{"ing", "ed", "es", "s", "ly", "er", "est"}

	for _, suffix := range suffixes {
		if strings.HasSuffix(word, suffix) {
			stem := word[:len(word) - len(suffix)]
			if len(stem) >= 3 {
				return stem
			}
		}
	}

	return word
}

func StemTokens(tokens []string) []string {
	stemmer := &SimpleStemmer{}
	stemmed := make([]string, len(tokens))

	for i, token := range tokens {
		stemmed[i] = stemmer.Stem(token)
	}
	return stemmed
}