package text

import (
	"regexp"
	"strings"
	"unicode"
)

type Tokenizer struct {
	caseSensitive bool
	minWordLength int
	wordPattern *regexp.Regexp
}

func NewTokenizer() *Tokenizer {
	return &Tokenizer{
		caseSensitive: false,
		minWordLength: 2,
		wordPattern: regexp.MustCompile(`\b[a-zA-Z0-9]+\b`),
	}
}

func (t *Tokenizer) Tokenizer(text string) []string {
	if !t.caseSensitive {
		text = strings.ToLower(text)
	}

	words := t.wordPattern.FindAllString(text, -1)
	filtered := make([]string, 0, len(words))
	for _, word := range words {
		if len(word) >= t.minWordLength {
			filtered = append(filtered, word)
		}
	}

	return filtered
}

func TokenizerSimple(text string) []string {
	text = strings.ToLower(text)

	words := strings.Fields((text))
	result := make([]string, 0, len(words))

	for _, word := range words {
		cleaned := cleanWord(word)
		if len(cleaned) >= 2 {
			result = append(result, cleaned)
		}
	}

	return result
}

func cleanWord(word string) string {
	var builder strings.Builder
	for _, r := range word {
		if unicode.IsLetter(r) {
			builder.WriteRune(r)
		}
	}
	return builder.String()
}
