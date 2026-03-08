package application_test

import (
	"testing"
	"os"
	"path/filepath"
	"github.com/stretchr/testify/assert"
	"BIS/word_seeker/internal/application"
)

func TestNGramSearchServiceFullFlow(t *testing.T) {
	dir := t.TempDir()

	doc1_path := filepath.Join(dir, "doc1.txt")
	doc2_path := filepath.Join(dir, "doc2.txt")
	doc3_path := filepath.Join(dir, "doc3.txt")

	err := os.WriteFile(doc1_path, []byte("oh my god its albert einstein"), 0644)
	assert.NoError(t, err)

	err = os.WriteFile(doc2_path, []byte("ein zvein drei"), 0644)
	assert.NoError(t, err)

	err = os.WriteFile(doc3_path, []byte("oh nein no prefix"), 0644)
	assert.NoError(t, err)

	service := application.NewNGramSearchService(dir, "english")

	assert.NoError(t, service.AddDocument(doc1_path))
	assert.NoError(t, service.AddDocument(doc2_path))
	assert.NoError(t, service.AddDocument(doc3_path))

	t.Run("Single word with prefix", func(t *testing.T) {
		results, err := service.SearchByPrefix("alb")
		assert.NoError(t, err)
		assert.ElementsMatch(t, []string{doc1_path}, results)
	})

	t.Run("Several words with prefix", func(t *testing.T) {
		results, err := service.SearchByPrefix("ein")
		assert.NoError(t, err)
		assert.ElementsMatch(t, []string{doc1_path, doc2_path}, results)
	})

	t.Run("Basic wildcard", func(t *testing.T) {
		results, err := service.SearchWildcard("*ein")
		assert.NoError(t, err)
		assert.ElementsMatch(t, []string{doc1_path, doc2_path, doc3_path}, results)
	})

	t.Run("Complex wildcrad", func(t *testing.T) {
		results, err := service.SearchWildcard("oh*ein")
		assert.NoError(t, err)
		assert.ElementsMatch(t, []string{doc1_path, doc3_path}, results)
	})

	service.Close()
}

func TestNGramSearchServicePersistence(t *testing.T) {
	dir := t.TempDir()

	doc_path := filepath.Join(dir, "doc.txt")
	err := os.WriteFile(doc_path, []byte("apple tree"), 0644)
	assert.NoError(t, err)

	service := application.NewNGramSearchService(dir, "english")
	assert.NoError(t, service.AddDocument(doc_path))
	service.Close()

	restored := application.OpenNGramSearchService(dir)
	assert.NotNil(t, restored)

	results, err := restored.SearchByPrefix("app")
	assert.NoError(t, err)
	assert.ElementsMatch(t, []string{doc_path}, results)
}
