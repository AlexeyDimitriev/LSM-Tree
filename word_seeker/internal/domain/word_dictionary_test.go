package domain_test

import (
	"testing"
	"github.com/stretchr/testify/assert"
	"BIS/word_seeker/internal/domain"
)

func TestNewWordDict(t *testing.T) {
	d := domain.NewWordDict()

	assert.NotNil(t, d)
}

func TestWordDictInsertGet(t *testing.T) {
	d := domain.NewWordDict()

	ok := d.InsertWord("apple")
	assert.True(t, ok)
	ok = d.InsertWord("orange")
	assert.True(t, ok)

	id, ok := d.GetId("apple")
	assert.True(t, ok)
	cnt, err := d.GetDocsCount(id)
	assert.NoError(t, err)
	assert.Equal(t, 0, cnt)
	word, ok := d.GetWord(id)
	assert.True(t, ok)
	assert.Equal(t, "apple", word)

	id, ok = d.GetId("orange")
	assert.True(t, ok)
	cnt, err = d.GetDocsCount(id)
	assert.NoError(t, err)
	assert.Equal(t, 0, cnt)
	word, ok = d.GetWord(id)
	assert.True(t, ok)
	assert.Equal(t, "orange", word)

	_, ok = d.GetId("peas")
	assert.False(t, ok)

	id, ok = d.GetId("orange")
	d.AddDocToWord(id)

	assert.True(t, ok)
	cnt, err = d.GetDocsCount(id)
	assert.NoError(t, err)
	assert.Equal(t, 1, cnt)
}

func TestWordDictFile(t *testing.T) {
	dir := t.TempDir()
    
	d := domain.NewWordDict()
	ok := d.InsertWord("apple")
	assert.True(t, ok)
	ok = d.InsertWord("orange")
	assert.True(t, ok)
	d.Close(dir)

	restored := domain.OpenWordDict(dir)
	assert.Equal(t, 2, len(restored.IdToWord))
	assert.Equal(t, 2, len(restored.WordToId))

	id, ok := restored.GetId("apple")
	assert.True(t, ok)
	word, ok := restored.GetWord(id)
	assert.True(t, ok)
	assert.Equal(t, "apple", word)

	id, ok = restored.GetId("orange")
	assert.True(t, ok)
	word, ok = restored.GetWord(id)
	assert.True(t, ok)
	assert.Equal(t, "orange", word)
}
