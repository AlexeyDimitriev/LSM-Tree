package domain_test

import (
	"testing"
	"github.com/stretchr/testify/assert"
	"BIS/word_seeker/internal/domain"
)

func TestTokenizeSimple(t *testing.T) {
	tokens := domain.Tokenize("apple AND orange")

	assert.Len(t, tokens, 3)
	assert.Equal(t, "apple", tokens[0].Val)
	assert.Equal(t, "orange", tokens[2].Val)
}

func TestTokenizeCaseInsensitiveOperators(t *testing.T) {
	tokens := domain.Tokenize("apple and NOT orange")

	assert.Len(t, tokens, 4)
	assert.Equal(t, "apple", tokens[0].Val)
	assert.Equal(t, "orange", tokens[3].Val)
}

func TestTokenizeWithBrackets(t *testing.T) {
	tokens := domain.Tokenize("(apple OR orange)")

	assert.Len(t, tokens, 5)
	assert.Equal(t, "apple", tokens[1].Val)
	assert.Equal(t, "orange", tokens[3].Val)
}

func TestParseQuerySingleTerm(t *testing.T) {
	node, err := domain.ParseQuery("apple")

	assert.NoError(t, err)
	assert.NotNil(t, node)
}

func TestParseQueryAND(t *testing.T) {
	node, err := domain.ParseQuery("apple AND orange")

	assert.NoError(t, err)
	assert.NotNil(t, node)
}

func TestParseQueryOR(t *testing.T) {
	node, err := domain.ParseQuery("apple OR orange")

	assert.NoError(t, err)
	assert.NotNil(t, node)
}

func TestParseQueryNOT(t *testing.T) {
	node, err := domain.ParseQuery("NOT apple")

	assert.NoError(t, err)
	assert.NotNil(t, node)
}

func TestParseQueryPriority(t *testing.T) {
	node, err := domain.ParseQuery("tree OR apple AND night")

	assert.NoError(t, err)
	assert.NotNil(t, node)
}

func TestParseQueryWithBrackets(t *testing.T) {
	node, err := domain.ParseQuery("(tree OR apple) AND night")

	assert.NoError(t, err)
	assert.NotNil(t, node)
}

func TestParseQueryUnmatchedBracket(t *testing.T) {
	node, err := domain.ParseQuery("(apple AND orange")

	assert.Error(t, err)
	assert.Nil(t, node)
}

func TestParseQueryInvalidExpression(t *testing.T) {
	node, err := domain.ParseQuery("AND apple")

	assert.Error(t, err)
	assert.Nil(t, node)
}

func TestParseQueryEmpty(t *testing.T) {
	node, err := domain.ParseQuery("")

	assert.Error(t, err)
	assert.Nil(t, node)
}

func TestParseQueryDate(t *testing.T) {
	tokens := domain.Tokenize("@created:[2025-01-01 TO 2026-01-01] AND @valid:[2024-03-15 TO 2025-11-08]")
	created_token := domain.Tokenize("@created:")
	valid_token := domain.Tokenize("@valid:")

	assert.Len(t, tokens, 13)
	assert.Equal(t, created_token[0].Typ, tokens[0].Typ)
	assert.Equal(t, "2025-01-01", tokens[2].Val)
	assert.Equal(t, "2026-01-01", tokens[4].Val)
	assert.Equal(t, valid_token[0].Typ, tokens[7].Typ)
	assert.Equal(t, "2024-03-15", tokens[9].Val)
	assert.Equal(t, "2025-11-08", tokens[11].Val)
}
