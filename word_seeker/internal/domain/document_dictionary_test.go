package domain_test

import (
	"testing"
	"github.com/stretchr/testify/assert"
	"BIS/word_seeker/internal/domain"
)

func TestNewDocDict(t *testing.T) {
	d := domain.NewDocDict()

	assert.Equal(t, 0, len(d.IdToPath))
}

func TestDocDictInsertGetPath(t *testing.T) {
	d := domain.NewDocDict()
	id1, _ := d.InsertPath("doc1.txt")
	id2, _ := d.InsertPath("doc2.txt")
	assert.Equal(t, 2, len(d.IdToPath))

	path, ok := d.GetPath(id1)
	assert.True(t, ok)
	assert.Equal(t, "doc1.txt", path)

	path, ok = d.GetPath(id2)
	assert.True(t, ok)
	assert.Equal(t, "doc2.txt", path)
}

func TestDocDictInsertGetLength(t *testing.T) {
	d := domain.NewDocDict()
	id1, _ := d.InsertPath("doc1.txt")
	assert.Equal(t, 1, len(d.IdToPath))

	_, ok := d.GetLength(id1)
	assert.False(t, ok)

	d.InsertLength(id1, 2)
	len, ok := d.GetLength(id1)
	assert.True(t, ok)
	assert.Equal(t, 2, len)
}

func TestDocDictFile(t *testing.T) {
	dir := t.TempDir()
    
	d := domain.NewDocDict()
	id1, _ := d.InsertPath("doc1.txt")
	id2, _ := d.InsertPath("doc2.txt")
	assert.Equal(t, 2, len(d.IdToPath))
	d.Close(dir)

	restored := domain.OpenDocDict(dir)
	assert.Equal(t, 2, len(restored.IdToPath))

	path, ok := restored.GetPath(id1)
	assert.True(t, ok)
	assert.Equal(t, "doc1.txt", path)

	path, ok = restored.GetPath(id2)
	assert.True(t, ok)
	assert.Equal(t, "doc2.txt", path)
}
