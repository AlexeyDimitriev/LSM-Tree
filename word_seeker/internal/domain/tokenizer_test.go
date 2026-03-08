package domain_test

import (
	"testing"
	"github.com/stretchr/testify/assert"
	"BIS/word_seeker/internal/domain"
)

func TestTokenizerGetLanguage(t *testing.T) {
	tknzr := domain.NewTokenizer("english")
	assert.Equal(t, "english", tknzr.GetLanguage())

	tknzr = domain.NewTokenizer("russian")
	assert.Equal(t, "russian", tknzr.GetLanguage())
}

func TestTokenizerStem(t *testing.T) {
	tknzr := domain.NewTokenizer("english")
	assert.Equal(t, "blur", tknzr.Stem("blurred"))
	assert.Equal(t, "stop", tknzr.Stem("stopped"))
}

func TestTokenizerTokenize(t *testing.T) {
	tknzr := domain.NewTokenizer("english")
	res := tknzr.Tokenize("I stopped my car.")
	assert.Contains(t, res, "stop")
	assert.Contains(t, res, "car")
}

func TestTokenizerWithoutStemming(t *testing.T) {
	tknzr := domain.NewTokenizerWithoutStemming("english")
	assert.Equal(t, "english", tknzr.GetLanguage())
	res := tknzr.Tokenize("I stopped my car.")
	assert.Contains(t, res, "i")
	assert.Contains(t, res, "my")
	assert.Contains(t, res, "stopped")
	assert.Contains(t, res, "car")
}
