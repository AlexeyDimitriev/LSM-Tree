package infrastructure_test

import (
	"testing"
	"github.com/stretchr/testify/assert"
	"BIS/word_seeker/internal/infrastructure"
)

func TestIndexStorage(t *testing.T) {
	dir := t.TempDir()

	s := infrastructure.NewIndexStorage(dir)
	word := "apple"
	path := "doc.txt"

	ok := s.WordDictionary.InsertWord(word)
	assert.True(t, ok)
	word_id, ok := s.WordDictionary.GetId(word)
	assert.True(t, ok)
	id, ok := s.DocumentDictionary.InsertPath(path)
	assert.True(t, ok)
	s.BMStorage.Put(word_id, bitmap(id))

	s.Close()

	restored := infrastructure.OpenIndexStorage(dir)

	word_id, ok = restored.WordDictionary.GetId(word)
	assert.True(t, ok)

	word_bm := restored.BMStorage.Get(word_id)
	assert.NotNil(t, word_bm)

	doc_ids := word_bm.GetDocIds()
	assert.Len(t, doc_ids, 1)
	id = doc_ids[0]

	doc_path, ok := restored.DocumentDictionary.GetPath(id)
	assert.True(t, ok)
	assert.Equal(t, path, doc_path)
}
