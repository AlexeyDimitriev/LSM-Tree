package infrastructure_test

import (
	"BIS/word_seeker/internal/domain"
	"BIS/word_seeker/internal/infrastructure"
	"testing"

	"github.com/stretchr/testify/assert"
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

	posIdx := domain.NewPositionalIndex(word_id)
	posIdx.Add(id, 1)
	s.PosStorage.Put(
		word_id,
		posIdx,
	)

	champList := domain.NewChampionList(word_id, 0)
	champList.Add(id, 7.2)
	s.ChampStorage.Put(word_id, 0, champList)
	champList = domain.NewChampionList(word_id, 1)
	champList.Add(id, 7.2)
	s.ChampStorage.Put(word_id, 1, champList)
	champList = domain.NewChampionList(word_id, 2)
	champList.Add(id, 7.2)
	s.ChampStorage.Put(word_id, 2, champList)
	champList = domain.NewChampionList(word_id, 3)
	champList.Add(id, 7.2)
	s.ChampStorage.Put(word_id, 3, champList)

	s.Close()

	restored := infrastructure.OpenIndexStorage(dir)

	word_id, ok = restored.WordDictionary.GetId(word)
	assert.True(t, ok)

	word_bm := restored.BMStorage.Get(word_id)
	assert.NotNil(t, word_bm)

	posIdx = restored.PosStorage.Get(word_id)
	assert.NotNil(t, posIdx)
	assert.Len(t, posIdx.Data, 1)

	doc_ids := word_bm.GetDocIds()
	assert.Len(t, doc_ids, 1)
	id = doc_ids[0]

	assert.Len(t, posIdx.Data[id], 1)
	assert.Equal(t, posIdx.Data[id][1], true)

	doc_path, ok := restored.DocumentDictionary.GetPath(id)
	assert.True(t, ok)
	assert.Equal(t, path, doc_path)

	assert.Equal(t, champList.Data, restored.ChampStorage.Get(word_id, 0).Data)
	assert.Equal(t, champList.Data, restored.ChampStorage.Get(word_id, 1).Data)
	assert.Equal(t, champList.Data, restored.ChampStorage.Get(word_id, 2).Data)
	assert.Equal(t, champList.Data, restored.ChampStorage.Get(word_id, 3).Data)
}
