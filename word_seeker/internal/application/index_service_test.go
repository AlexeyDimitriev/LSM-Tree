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

	assert.NoError(t, service.AddDocument(doc1_path, "", ""))
	assert.NoError(t, service.AddDocument(doc2_path, "", ""))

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
	assert.NoError(t, service.AddDocument(doc_path, "", ""))
	service.Close()

	restored := application.OpenIndexService(dir)
	assert.NotNil(t, restored)

	results, err := restored.Search("apple")
	assert.NoError(t, err)
	assert.ElementsMatch(t, []string{doc_path}, results)
}

func TestIndexServiceDate(t *testing.T) {
	dir := t.TempDir()

	doc1_path := filepath.Join(dir, "doc1.txt")
	doc2_path := filepath.Join(dir, "doc2.txt")
	doc3_path := filepath.Join(dir, "doc3.txt")

	err := os.WriteFile(doc1_path, []byte("apple tree night"), 0644)
	assert.NoError(t, err)

	err = os.WriteFile(doc2_path, []byte("apple sun"), 0644)
	assert.NoError(t, err)

	err = os.WriteFile(doc3_path, []byte("night rose star"), 0644)
	assert.NoError(t, err)

	service := application.NewIndexService(dir, "english")

	assert.NoError(t, service.AddDocument(doc1_path, "2026-01-01", "2026-02-21"))
	assert.NoError(t, service.AddDocument(doc2_path, "2026-01-15", ""))
	assert.NoError(t, service.AddDocument(doc3_path, "2026-01-15", "2026-02-07"))

	t.Run("Test created", func(t *testing.T) {
		results, err := service.Search("@created:[2026-01-15 TO 2026-03-01]")
		assert.NoError(t, err)
		assert.ElementsMatch(t, []string{doc2_path, doc3_path}, results)
	})

	t.Run("Test valid", func(t *testing.T) {
		results, err := service.Search("@valid:[2026-02-03 TO 2026-02-07]")
		assert.NoError(t, err)
		assert.ElementsMatch(t, []string{doc1_path, doc2_path, doc3_path}, results)
	})

	t.Run("Test combined", func(t *testing.T) {
		results, err := service.Search("@valid:[2026-02-03 TO 2026-02-07] AND night")
		assert.NoError(t, err)
		assert.ElementsMatch(t, []string{doc1_path, doc3_path}, results)
	})
}

func TestIndexServicePhraseSearch(t *testing.T) {
    dir := t.TempDir()
    
    doc1_path := filepath.Join(dir, "doc1.txt")
    doc2_path := filepath.Join(dir, "doc2.txt")
    doc3_path := filepath.Join(dir, "doc3.txt")
    doc4_path := filepath.Join(dir, "doc4.txt")

    err := os.WriteFile(doc1_path, []byte("apple tree night"), 0644)
    assert.NoError(t, err)

    err = os.WriteFile(doc2_path, []byte("tree apple sun"), 0644)
    assert.NoError(t, err)

    err = os.WriteFile(doc3_path, []byte("apple and tree"), 0644)
    assert.NoError(t, err)

    err = os.WriteFile(doc4_path, []byte("apple tree apple"), 0644)
    assert.NoError(t, err)
    
    service := application.NewIndexService(dir, "english")
    assert.NoError(t, service.AddDocument(doc1_path, "", ""))
    assert.NoError(t, service.AddDocument(doc2_path, "", ""))
    assert.NoError(t, service.AddDocument(doc3_path, "", ""))
    assert.NoError(t, service.AddDocument(doc4_path, "", ""))
    
    defer service.Close()

    t.Run("Exact phrase match", func(t *testing.T) {
        results, err := service.SearchByPhrase("apple tree")
        assert.NoError(t, err)
        assert.ElementsMatch(t, []string{doc1_path, doc4_path}, results)
    })

    t.Run("Phrase at end of document", func(t *testing.T) {
        results, err := service.SearchByPhrase("tree night")
        assert.NoError(t, err)
        assert.ElementsMatch(t, []string{doc1_path}, results)
    })

    t.Run("Phrase not found", func(t *testing.T) {
        results, err := service.SearchByPhrase("sun apple")
        assert.NoError(t, err)
        assert.Empty(t, results)
    })

    t.Run("Single word phrase", func(t *testing.T) {
        results, err := service.SearchByPhrase("apple")
        assert.NoError(t, err)
        assert.ElementsMatch(t, []string{doc1_path, doc2_path, doc3_path, doc4_path}, results)
    })

    t.Run("Phrase with tokenization", func(t *testing.T) {
        results, err := service.SearchByPhrase("APPLE TREE")
        assert.NoError(t, err)
        assert.ElementsMatch(t, []string{doc1_path, doc4_path}, results)
    })

    t.Run("Non-existent phrase", func(t *testing.T) {
        results, err := service.SearchByPhrase("banana orange")
        assert.NoError(t, err)
        assert.Empty(t, results)
    })
}
