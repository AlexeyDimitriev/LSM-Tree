package infrastructure_test

import (
	"testing"
	"github.com/stretchr/testify/assert"
	"BIS/word_seeker/internal/infrastructure"
)

func TestBitmapStorage(t *testing.T) {
	dir := t.TempDir()

	s := infrastructure.NewBitmapStorage(dir)
	s.Put(
		"hehe",
		bitmap(1, 2, 3),
	)
	s.Put(
		"not hehe",
		bitmap(5, 0, 9),
	)

	s.Close()
	restored := infrastructure.OpenBitmapStorage(dir)

	assert.Equal(t, bitmap(1, 2, 3), restored.Get("hehe"))
	assert.Equal(t, bitmap(5, 0, 9), restored.Get("not hehe"))

	assert.Nil(t, restored.Get("not found"))
}
