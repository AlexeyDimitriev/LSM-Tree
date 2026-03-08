package application_test

import (
	"testing"
	"os"
	"path/filepath"
	"github.com/stretchr/testify/assert"
	"BIS/word_seeker/internal/application"
)

func TestIndexServiceFullFlow(t *testing.T) {
	dir := t.TempDir()

	doc1_path := filepath.Join(dir, "doc1.txt")
	doc2_path := filepath.Join(dir, "doc2.txt")

	err := os.WriteFile(doc1_path, []byte("apple tree night"), 0644)
	assert.NoError(t, err)

	err = os.WriteFile(doc2_path, []byte("apple sun"), 0644)
	assert.NoError(t, err)

	service := application.NewIndexService(dir, "english")

	assert.NoError(t, service.AddDocument(doc1_path))
	assert.NoError(t, service.AddDocument(doc2_path))

	t.Run("Single term", func(t *testing.T) {
		results, err := service.Search("apple")
		assert.NoError(t, err)
		assert.ElementsMatch(t, []string{doc1_path, doc2_path}, results)
	})

	t.Run("AND", func(t *testing.T) {
		results, err := service.Search("apple AND tree")
		assert.NoError(t, err)
		assert.ElementsMatch(t, []string{doc1_path}, results)
	})

	t.Run("OR", func(t *testing.T) {
		results, err := service.Search("tree OR sun")
		assert.NoError(t, err)
		assert.ElementsMatch(t, []string{doc1_path, doc2_path}, results)
	})

	t.Run("NOT", func(t *testing.T) {
		results, err := service.Search("NOT tree")
		assert.NoError(t, err)
		assert.ElementsMatch(t, []string{doc2_path}, results)
	})

	t.Run("Complex with priority", func(t *testing.T) {
		results, err := service.Search("tree OR apple AND sun")
		assert.NoError(t, err)
		assert.ElementsMatch(t, []string{doc1_path, doc2_path}, results)
	})

	t.Run("Brackets change priority", func(t *testing.T) {
		results, err := service.Search("(tree OR apple) AND sun")
		assert.NoError(t, err)
		assert.ElementsMatch(t, []string{doc2_path}, results)
	})

	service.Close()
}

func TestIndexServicePersistence(t *testing.T) {
	dir := t.TempDir()

	doc_path := filepath.Join(dir, "doc.txt")
	err := os.WriteFile(doc_path, []byte("apple tree"), 0644)
	assert.NoError(t, err)

	service := application.NewIndexService(dir, "english")
	assert.NoError(t, service.AddDocument(doc_path))
	service.Close()

	restored := application.OpenIndexService(dir)
	assert.NotNil(t, restored)

	results, err := restored.Search("apple")
	assert.NoError(t, err)
	assert.ElementsMatch(t, []string{doc_path}, results)
}

func TestIndexServiceWithoutStemming(t *testing.T) {
	dir := t.TempDir()

	doc1_path := filepath.Join(dir, "doc1.txt")
	doc2_path := filepath.Join(dir, "doc2.txt")

	err := os.WriteFile(doc1_path, []byte("I stopped my car"), 0644)
	assert.NoError(t, err)

	err = os.WriteFile(doc2_path, []byte("I want to stop a car"), 0644)
	assert.NoError(t, err)

	service := application.NewIndexServiceWithoutStemming(dir, "english")

	assert.NoError(t, service.AddDocument(doc1_path))
	assert.NoError(t, service.AddDocument(doc2_path))

	t.Run("Search stemmable word", func(t *testing.T) {
		results, err := service.Search("stop")
		assert.NoError(t, err)
		assert.ElementsMatch(t, []string{doc2_path}, results)
	})

	t.Run("Search stop word", func(t *testing.T) {
		results, err := service.Search("I")
		assert.NoError(t, err)
		assert.ElementsMatch(t, []string{doc1_path, doc2_path}, results)
	})

	service.Close()
}
