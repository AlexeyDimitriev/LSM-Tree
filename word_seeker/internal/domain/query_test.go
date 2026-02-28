package domain_test

import (
	"testing"
	"github.com/stretchr/testify/assert"
	"BIS/word_seeker/internal/domain"
)

type mockResolver struct {
	data map[string]*domain.Bitmap
	maxDocID int
}

func (m *mockResolver) Resolve(term string) *domain.Bitmap {
	return m.data[term]
}

func (m *mockResolver) GetMaxDocId() int {
	return m.maxDocID
}

func bitmap(ids ...int) *domain.Bitmap {
	b := domain.NewBitmap()
		for _, id := range ids {
			b.AddDocId(id)
		}
	return b
}

func TestQueryTermNodeEvaluate(t *testing.T) {
	resolver := &mockResolver{
		data: map[string]*domain.Bitmap{
			"apple": bitmap(1, 2, 3),
		},
		maxDocID: 5,
	}

	node := &domain.TermNode{Term: "apple"}
	result := node.Evaluate(resolver)

	assert.ElementsMatch(t, []int{1, 2, 3}, result.GetDocIds())
}

func TestQueryTermNodeNotFound(t *testing.T) {
	resolver := &mockResolver{
		data:     map[string]*domain.Bitmap{},
		maxDocID: 5,
	}

	node := &domain.TermNode{Term: "missing"}
	result := node.Evaluate(resolver)

	assert.Empty(t, result.GetDocIds())
}

func TestQueryAndNodeEvaluate(t *testing.T) {
	resolver := &mockResolver{
		data: map[string]*domain.Bitmap{
			"a": bitmap(1, 2, 3),
			"b": bitmap(2, 3, 4),
		},
		maxDocID: 5,
	}

	node := &domain.AndNode{
		Left:  &domain.TermNode{Term: "a"},
		Right: &domain.TermNode{Term: "b"},
	}

	result := node.Evaluate(resolver)

	assert.ElementsMatch(t, []int{2, 3}, result.GetDocIds())
}

func TestQueryOrNodeEvaluate(t *testing.T) {
	resolver := &mockResolver{
		data: map[string]*domain.Bitmap{
			"a": bitmap(1, 2),
			"b": bitmap(2, 3),
		},
		maxDocID: 5,
	}

	node := &domain.OrNode{
		Left:  &domain.TermNode{Term: "a"},
		Right: &domain.TermNode{Term: "b"},
	}

	result := node.Evaluate(resolver)

	assert.ElementsMatch(t, []int{1, 2, 3}, result.GetDocIds())
}

func TestQueryNotNodeEvaluate(t *testing.T) {
	resolver := &mockResolver{
		data: map[string]*domain.Bitmap{
			"a": bitmap(1, 3),
		},
		maxDocID: 4,
	}

	node := &domain.NotNode{
		Stmt: &domain.TermNode{Term: "a"},
	}

	result := node.Evaluate(resolver)

	assert.ElementsMatch(t, []int{0, 2, 4}, result.GetDocIds())
}

func TestQueryComplexExpressionEvaluate(t *testing.T) {
	resolver := &mockResolver{
		data: map[string]*domain.Bitmap{
			"tree":  bitmap(0),
			"apple": bitmap(1, 2),
			"night": bitmap(2),
		},
		maxDocID: 3,
	}

	query, err := domain.ParseQuery("tree OR apple AND night")
	assert.NoError(t, err)

	result := query.Evaluate(resolver)

	assert.ElementsMatch(t, []int{0, 2}, result.GetDocIds())
}

func TestQueryBracketsChangePriority(t *testing.T) {
	resolver := &mockResolver{
		data: map[string]*domain.Bitmap{
			"tree":  bitmap(0),
			"apple": bitmap(1, 2),
			"night": bitmap(2),
		},
		maxDocID: 3,
	}

	query, err := domain.ParseQuery("(tree OR apple) AND night")
	assert.NoError(t, err)

	result := query.Evaluate(resolver)

	assert.ElementsMatch(t, []int{2}, result.GetDocIds())
}
