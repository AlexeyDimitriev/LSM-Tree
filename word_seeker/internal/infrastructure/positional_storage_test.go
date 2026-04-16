package infrastructure_test

import (
	"BIS/word_seeker/internal/domain"
	"BIS/word_seeker/internal/infrastructure"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPositionalStorage(t *testing.T) {
	dir := t.TempDir()

	s := infrastructure.NewPositionalStorage(dir)
	idx1 := domain.NewPositionalIndex("hehe")
	idx1.Add(1, 0)
	idx1.Add(2, 2)
	idx1.Add(3, 4)

	idx2 := domain.NewPositionalIndex("not hehe")
	idx2.Add(5, 6)
	idx2.Add(0, 8)
	idx2.Add(9, 10)

	s.Put(
		"hehe",
		idx1,
	)
	s.Put(
		"not hehe",
		idx2,
	)

	s.Close()
	restored := infrastructure.OpenPositionalStorage(dir)

	assert.Equal(t, *idx1, *restored.Get("hehe"))
	assert.Equal(t, *idx2, *restored.Get("not hehe"))

	assert.Nil(t, restored.Get("not found"))
}
