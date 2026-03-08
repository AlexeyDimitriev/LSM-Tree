package domain_test

import (
	"testing"
	"github.com/stretchr/testify/assert"
	"BIS/word_seeker/internal/domain"
)

func TestGetNGrams(t *testing.T) {
	word := "word"
	required := []string{
		"wo",
		"or",
		"rd",
		"wor",
		"ord",
		"word",
	}

	ngrams := domain.GetNGrams(word)
	for _, req := range required {
		assert.Contains(t, ngrams, req)
	}
}

func TestGetNGramsWithPrefix(t *testing.T) {
	word := "word"
	required := []string{
		"$",
		"w",
		"o",
		"r",
		"d",
		"wo",
		"or",
		"rd",
		"wor",
		"ord",
		"word",
		"$w",
		"$wo",
		"$wor",
		"$word",
	}

	ngrams := domain.GetNGramsWithPrefix(word)
	for _, req := range required {
		assert.Contains(t, ngrams, req)
	}
}

func TestGetPrefixNGrams(t *testing.T) {
	word := "word"
	required := []string{
		"$",
		"$w",
		"$wo",
		"$wor",
		"$word",
	}

	ngrams := domain.GetNGramsWithPrefix(word)
	for _, req := range required {
		assert.Contains(t, ngrams, req)
	}
}

func TestGetWildcardNGrams(t *testing.T) {
	word := "pro*blem"
	required := []string{
		"$",
		"p",
		"r",
		"o",
		"b",
		"l",
		"e",
		"m",
		"$p",
		"pr",
		"ro",
		"$pr",
		"pro",
		"$pro",
		"bl",
		"le",
		"em",
		"ble",
		"lem",
		"blem",
	}

	ngrams := domain.GetWildcardNGrams(word)
	for _, req := range required {
		assert.Contains(t, ngrams, req)
	}
}
