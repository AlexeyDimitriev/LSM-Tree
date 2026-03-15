package domain_test

import (
	"BIS/word_seeker/internal/domain"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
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

func (m *mockResolver) ResolveDateValidInDiapasone(from string, to string) *domain.Bitmap {
	res_from := domain.NewBitmap()
	res_to := domain.NewBitmap()
	for k, v := range m.data {
		if strings.HasPrefix(k, "@created:") && strings.TrimPrefix(k, "@created:") <= to {
			res_from = res_from.Or(v)
		} else if strings.HasPrefix(k, "@deleted:") && (strings.TrimPrefix(k, "@deleted:") > from || strings.TrimPrefix(k, "@deleted:") == "INF") {
			res_to = res_to.Or(v)
		}
	}
	return res_from.And(res_to)
}

func (m *mockResolver) ResolveDateCreatedInDiapasone(from string, to string) *domain.Bitmap {
	res := domain.NewBitmap()
	for k, v := range m.data {
		if strings.HasPrefix(k, "@created:") && strings.TrimPrefix(k, "@created:") >= from && strings.TrimPrefix(k, "@created:") < to {
			res = res.Or(v)
		}
	}
	return res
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

func TestQueryDateRangeNodeEvaluate(t *testing.T) {
	resolver := &mockResolver{
		data: map[string]*domain.Bitmap{
			"tree":  bitmap(0),
			"apple": bitmap(1, 2),
			"night": bitmap(2),
			"@created:2026-01-01": bitmap(0),
			"@created:2026-01-26": bitmap(1, 2),
			"@deleted:2026-02-07": bitmap(1),
			"@deleted:2026-02-21": bitmap(0, 2),
		},
		maxDocID: 3,
	}

	query, err := domain.ParseQuery("@created:[2026-01-01 TO 2026-02-01]")
	assert.NoError(t, err)
	result := query.Evaluate(resolver)
	assert.ElementsMatch(t, []int{0, 1, 2}, result.GetDocIds())

	query, err = domain.ParseQuery("@created:[2026-01-01 TO 2026-01-20]")
	assert.NoError(t, err)
	result = query.Evaluate(resolver)
	assert.ElementsMatch(t, []int{0}, result.GetDocIds())

	query, err = domain.ParseQuery("@created:[2025-01-01 TO 2025-01-20]")
	assert.NoError(t, err)
	result = query.Evaluate(resolver)
	assert.Len(t, result.GetDocIds(), 0)

	query, err = domain.ParseQuery("@valid:[2026-01-01 TO 2026-02-21]")
	assert.NoError(t, err)
	result = query.Evaluate(resolver)
	assert.ElementsMatch(t, []int{0, 1, 2}, result.GetDocIds())

	query, err = domain.ParseQuery("@valid:[2026-01-01 TO 2026-01-20]")
	assert.NoError(t, err)
	result = query.Evaluate(resolver)
	assert.ElementsMatch(t, []int{0}, result.GetDocIds())

	query, err = domain.ParseQuery("@valid:[2025-01-01 TO 2025-01-20]")
	assert.NoError(t, err)
	result = query.Evaluate(resolver)
	assert.Len(t, result.GetDocIds(), 0)

	query, err = domain.ParseQuery("@valid:[2026-02-20 TO 2026-02-21]")
	assert.NoError(t, err)
	result = query.Evaluate(resolver)
	assert.ElementsMatch(t, []int{0, 2}, result.GetDocIds())
}
