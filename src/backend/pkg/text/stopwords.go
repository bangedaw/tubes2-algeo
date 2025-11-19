package text

func CommonStopwords() map[string]bool {
	stopwords := []string{
		"a", "about", "above", "after", "again", "against", "all", "am", "an", "and",
		"any", "are", "as", "at", "be", "because", "been", "before", "being", "below",
		"between", "both", "but", "by", "can", "did", "do", "does", "doing", "down",
		"during", "each", "few", "for", "from", "further", "had", "has", "have",
		"having", "he", "her", "here", "hers", "herself", "him", "himself", "his",
		"how", "i", "if", "in", "into", "is", "it", "its", "itself", "just", "me",
		"might", "more", "most", "must", "my", "myself", "no", "nor", "not", "now",
		"of", "off", "on", "once", "only", "or", "other", "our", "ours", "ourselves",
		"out", "over", "own", "same", "she", "should", "so", "some", "such", "than",
		"that", "the", "their", "theirs", "them", "themselves", "then", "there",
		"these", "they", "this", "those", "through", "to", "too", "under", "until",
		"up", "very", "was", "we", "were", "what", "when", "where", "which", "while",
		"who", "whom", "why", "will", "with", "would", "you", "your", "yours",
		"yourself", "yourselves",
	}

	stopwordSet := make(map[string]bool, len(stopwords))
	for _, word := range stopwords {
		stopwordSet[word] = true
	}

	return  stopwordSet
}

type SImpleStemmer struct{}

func RemoveStopwords(tokens []string, stopwords map[string]bool) []string {
	filtered := make([]string, 0, len(tokens))
	for _, token := range tokens {
		if !stopwords[token] {
			filtered = append(filtered, token)
		}
	}
	return filtered
}