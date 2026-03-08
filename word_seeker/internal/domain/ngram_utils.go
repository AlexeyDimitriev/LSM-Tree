package domain

import "strings"

const (
	WordBeginSymbol = "$"
	MinNGram = 1
	MaxNGram = 6
)

func GetNGrams(word string) []string {
	ngrams := make([]string, 0)

	for n := MinNGram; n <= MaxNGram; n++ {
		for beg := 0; beg <= len(word) - n; beg++ {
			ngrams = append(ngrams, word[beg:beg + n])
		}
	}

	return ngrams
}

func GetNGramsWithPrefix(word string) []string {
	word = WordBeginSymbol + word
	return GetNGrams(word)
}

func GetPrefixNGrams(word string) []string {
	word = WordBeginSymbol + word
	ngrams := make([]string, 0)
	
	for n := MinNGram; n <= MaxNGram; n++ {
		ngrams = append(ngrams, word[:min(n, len(word))])
	}

	return ngrams
}

func GetWildcardNGrams(word string) []string {
	parts := strings.Split(WordBeginSymbol + word, "*")
	ngrams := make([]string, 0)

	for _, part := range parts {
		ngrams = append(ngrams, GetNGrams(part)...)
	}

	return ngrams
}
