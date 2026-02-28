package domain_test

import (
	"testing"
	"github.com/stretchr/testify/assert"
	"BIS/word_seeker/internal/domain"
)

func TestNewBitmap(t *testing.T) {
	b := domain.NewBitmap()

	assert.Equal(t, 0, len(b.Data.ToArray()))
}

func TestAddDocIdAndGetDocIds(t *testing.T) {
	b := domain.NewBitmap()

	b.AddDocId(1)
	b.AddDocId(5)
	b.AddDocId(3)

	assert.Equal(t, []int{1, 3, 5}, b.GetDocIds())
}

func TestToBytesAndGetBitmap(t *testing.T) {
	b := domain.NewBitmap()
	b.AddDocId(10)
	b.AddDocId(20)

	data, err := b.ToBytes()
	assert.NoError(t, err)

	restored := domain.GetBitmap(data)
	assert.NotNil(t, restored)

	assert.Equal(t, b.GetDocIds(), restored.GetDocIds())
}

func TestAnd(t *testing.T) {
	b1 := domain.NewBitmap()
	b2 := domain.NewBitmap()

	b1.AddDocId(1)
	b1.AddDocId(2)
	b1.AddDocId(3)

	b2.AddDocId(2)
	b2.AddDocId(3)
	b2.AddDocId(4)

	result := b1.And(b2)

	assert.Equal(t, []int{2, 3}, result.GetDocIds())
}

func TestOr(t *testing.T) {
 	b1 := domain.NewBitmap()
	b2 := domain.NewBitmap()

	b1.AddDocId(1)
	b1.AddDocId(2)
	b1.AddDocId(3)

	b2.AddDocId(2)
	b2.AddDocId(3)
	b2.AddDocId(4)

	result := b1.Or(b2)

	assert.Equal(t, []int{1, 2, 3, 4}, result.GetDocIds())
}

func TestNot(t *testing.T) {
	b := domain.NewBitmap()

	b.AddDocId(1)
	b.AddDocId(3)

	result := b.Not(4)

	assert.Equal(t, []int{0, 2, 4}, result.GetDocIds())
}

func TestAndWithEmpty(t *testing.T) {
	b1 := domain.NewBitmap()
	b2 := domain.NewBitmap()

	b1.AddDocId(1)
	b1.AddDocId(2)

	result := b1.And(b2)

	assert.Equal(t, 0, len(result.GetDocIds()))
}

func TestOr_WithEmpty(t *testing.T) {
	b1 := domain.NewBitmap()
	b2 := domain.NewBitmap()

	b1.AddDocId(1)
	b1.AddDocId(2)

	result := b1.Or(b2)

	assert.Equal(t, []int{1, 2}, result.GetDocIds())
}
