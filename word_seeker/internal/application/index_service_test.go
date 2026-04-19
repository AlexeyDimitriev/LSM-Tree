package application_test

import (
	"fmt"
	"testing"
	"os"
	"strings"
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

func TestTFIDFRankingBasicTF(t *testing.T) {
    dir := t.TempDir()
    
    doc1_path := filepath.Join(dir, "doc1.txt")
    err := os.WriteFile(doc1_path, []byte("apple tree night"), 0644)
    assert.NoError(t, err)
    
    doc2_path := filepath.Join(dir, "doc2.txt")
    err = os.WriteFile(doc2_path, []byte("apple apple apple sun"), 0644)
    assert.NoError(t, err)
    
    doc3_path := filepath.Join(dir, "doc3.txt")
    err = os.WriteFile(doc3_path, []byte("tree sun moon"), 0644)
    assert.NoError(t, err)
    
    service := application.NewIndexService(dir, "english")
    assert.NoError(t, service.AddDocument(doc1_path, "", ""))
    assert.NoError(t, service.AddDocument(doc2_path, "", ""))
    assert.NoError(t, service.AddDocument(doc3_path, "", ""))
    defer service.Close()
    
    results, err := service.GetRangeByTFIDF("apple", 10)
    assert.NoError(t, err)
    
    assert.Len(t, results, 2)
    assert.Equal(t, doc2_path, results[0])
    assert.Equal(t, doc1_path, results[1])
}

func TestTFIDFRankingTFNormalization(t *testing.T) {
    dir := t.TempDir()
    
    doc1_path := filepath.Join(dir, "doc1.txt")
    err := os.WriteFile(doc1_path, []byte("apple tree sun"), 0644)
    assert.NoError(t, err)
    
    doc2_content := "apple " + strings.Repeat("hehe ", 98) + "word"
    doc2_path := filepath.Join(dir, "doc2.txt")
    err = os.WriteFile(doc2_path, []byte(doc2_content), 0644)
    assert.NoError(t, err)

	doc3_content := strings.Repeat("hehe ", 98) + "word"
    doc3_path := filepath.Join(dir, "doc3.txt")
    err = os.WriteFile(doc3_path, []byte(doc3_content), 0644)
    assert.NoError(t, err)
    
    service := application.NewIndexService(dir, "english")
    assert.NoError(t, service.AddDocument(doc1_path, "", ""))
    assert.NoError(t, service.AddDocument(doc2_path, "", ""))
	assert.NoError(t, service.AddDocument(doc3_path, "", ""))
    defer service.Close()
    
    results, err := service.GetRangeByTFIDF("apple", 10)
    assert.NoError(t, err)
    
    assert.Len(t, results, 2)
    assert.Equal(t, doc1_path, results[0])
    assert.Equal(t, doc2_path, results[1])
}

func TestTFIDFRankingIDFEffect(t *testing.T) {
    dir := t.TempDir()

    for i := 0; i < 50; i++ {
        path := filepath.Join(dir, fmt.Sprintf("common_%d.txt", i))
        content := fmt.Sprintf("common word %d", i)
        err := os.WriteFile(path, []byte(content), 0644)
        assert.NoError(t, err)
        
        service := application.NewIndexService(dir, "english")
        assert.NoError(t, service.AddDocument(path, "", ""))
        service.Close()
    }

    doc1_path := filepath.Join(dir, "doc1.txt")
    err := os.WriteFile(doc1_path, []byte("common rare apple"), 0644)
    assert.NoError(t, err)

    doc2_path := filepath.Join(dir, "doc2.txt")
    err = os.WriteFile(doc2_path, []byte("common common common"), 0644)
    assert.NoError(t, err)
    
    service := application.NewIndexService(dir, "english")
    assert.NoError(t, service.AddDocument(doc1_path, "", ""))
    assert.NoError(t, service.AddDocument(doc2_path, "", ""))
    defer service.Close()

    results, err := service.GetRangeByTFIDF("rare", 10)
    assert.NoError(t, err)
    assert.Contains(t, results, doc1_path)
    
    results, err = service.GetRangeByTFIDF("common", 10)
    assert.NoError(t, err)
    assert.Contains(t, results, doc1_path)
    assert.Contains(t, results, doc2_path)
}

func TestTFIDFRankingMultiTermQuery(t *testing.T) {
    dir := t.TempDir()

    doc1_path := filepath.Join(dir, "doc1.txt")
    err := os.WriteFile(doc1_path, []byte("apple tree other words here"), 0644)
    assert.NoError(t, err)

    doc2_path := filepath.Join(dir, "doc2.txt")
    err = os.WriteFile(doc2_path, []byte("apple apple tree tree sun"), 0644)
    assert.NoError(t, err)

    doc3_path := filepath.Join(dir, "doc3.txt")
    err = os.WriteFile(doc3_path, []byte("apple sun moon"), 0644)
    assert.NoError(t, err)
    
    service := application.NewIndexService(dir, "english")
    assert.NoError(t, service.AddDocument(doc1_path, "", ""))
    assert.NoError(t, service.AddDocument(doc2_path, "", ""))
    assert.NoError(t, service.AddDocument(doc3_path, "", ""))
    defer service.Close()

    results, err := service.GetRangeByTFIDF("apple tree", 10)
    assert.NoError(t, err)

    assert.Len(t, results, 3)
    assert.Equal(t, doc2_path, results[0])

    assert.Equal(t, doc1_path, results[1])
    assert.Equal(t, doc3_path, results[2])
}

func TestTFIDFRankingTopKLimit(t *testing.T) {
    dir := t.TempDir()

    paths := make([]string, 15)
    for i := 0; i < 10; i++ {
        path := filepath.Join(dir, fmt.Sprintf("doc%d.txt", i))
        content := strings.Repeat("apple ", i+1) + "hehe"
        err := os.WriteFile(path, []byte(content), 0644)
        assert.NoError(t, err)
        paths[i] = path
    }

	for i := 10; i < 15; i++ {
        path := filepath.Join(dir, fmt.Sprintf("doc%d.txt", i))
        content := strings.Repeat("hehe ", 42)
        err := os.WriteFile(path, []byte(content), 0644)
        assert.NoError(t, err)
        paths[i] = path
    }
    
    service := application.NewIndexService(dir, "english")
    for _, path := range paths {
        assert.NoError(t, service.AddDocument(path, "", ""))
    }
    defer service.Close()

    results, err := service.GetRangeByTFIDF("apple", 3)
    assert.NoError(t, err)

    assert.Len(t, results, 3)
    
    assert.Equal(t, paths[9], results[0])
    assert.Equal(t, paths[8], results[1])
    assert.Equal(t, paths[7], results[2])
}

func TestTFIDFRankingTieredSearch(t *testing.T) {
    dir := t.TempDir()
    service := application.NewIndexService(dir, "english")
    
    paths := make([]string, 0)

    for i := 0; i < 10; i++ {
        path := filepath.Join(dir, fmt.Sprintf("tier1_%d.txt", i))
        content := strings.Repeat("apple ", 10-i) + strings.Repeat("unique ", 5)
        err := os.WriteFile(path, []byte(content), 0644)
        assert.NoError(t, err)
        assert.NoError(t, service.AddDocument(path, "", ""))
        paths = append(paths, path)
    }

    for i := 0; i < 20; i++ {
        path := filepath.Join(dir, fmt.Sprintf("tier2_%d.txt", i))
        content := strings.Repeat("apple ", 3) + strings.Repeat("unique ", 50)
        err := os.WriteFile(path, []byte(content), 0644)
        assert.NoError(t, err)
        assert.NoError(t, service.AddDocument(path, "", ""))
        paths = append(paths, path)
    }

    for i := 0; i < 10; i++ {
        path := filepath.Join(dir, fmt.Sprintf("no_apple_%d.txt", i))
        content := strings.Repeat("unique ", 100)
        err := os.WriteFile(path, []byte(content), 0644)
        assert.NoError(t, err)
        assert.NoError(t, service.AddDocument(path, "", ""))
        paths = append(paths, path)
    }
    
    defer service.Close()

    results, err := service.GetRangeByTFIDF("apple", 5)
    assert.NoError(t, err)
    assert.Len(t, results, 5)
    
    for _, path := range results {
        assert.Contains(t, path, "tier1_")
    }
    
    results, err = service.GetRangeByTFIDF("apple", 25)
    assert.NoError(t, err)
    assert.Len(t, results, 25)
    
    tier1Count := 0
    tier2Count := 0
    for _, path := range results {
        if strings.Contains(path, "tier1_") {
            tier1Count++
        } else if strings.Contains(path, "tier2_") {
            tier2Count++
        }
    }
    
    assert.Equal(t, 10, tier1Count)
    assert.Equal(t, 15, tier2Count)
    
    for _, path := range results {
        assert.NotContains(t, path, "no_apple_")
    }
}

func TestTFIDFRankingEdgeCases(t *testing.T) {
    dir := t.TempDir()
    service := application.NewIndexService(dir, "english")
    
    doc_path := filepath.Join(dir, "doc.txt")
    err := os.WriteFile(doc_path, []byte("apple tree"), 0644)
    assert.NoError(t, err)
    assert.NoError(t, service.AddDocument(doc_path, "", ""))
    defer service.Close()
    
    results, err := service.GetRangeByTFIDF("", 10)
    assert.NoError(t, err)
    assert.Empty(t, results)
    
    results, err = service.GetRangeByTFIDF("nonexistent", 10)
    assert.NoError(t, err)
    assert.Empty(t, results)
    
    results, err = service.GetRangeByTFIDF("apple nonexistent", 10)
    assert.NoError(t, err)
    assert.Contains(t, results, doc_path)
}

func TestTFIDFRankingPersistence(t *testing.T) {
    dir := t.TempDir()
    
    doc1_path := filepath.Join(dir, "doc1.txt")
    doc2_path := filepath.Join(dir, "doc2.txt")
	doc3_path := filepath.Join(dir, "doc3.txt")
    
    err := os.WriteFile(doc1_path, []byte("apple apple tree"), 0644)
    assert.NoError(t, err)
    err = os.WriteFile(doc2_path, []byte("apple sun"), 0644)
    assert.NoError(t, err)
	err = os.WriteFile(doc3_path, []byte("sunset"), 0644)
    assert.NoError(t, err)
    
    service := application.NewIndexService(dir, "english")
    assert.NoError(t, service.AddDocument(doc1_path, "", ""))
    assert.NoError(t, service.AddDocument(doc2_path, "", ""))
	assert.NoError(t, service.AddDocument(doc3_path, "", ""))
    service.Close()
    
    restored := application.OpenIndexService(dir)
    assert.NotNil(t, restored)
    defer restored.Close()
    
    results, err := restored.GetRangeByTFIDF("apple", 10)
    assert.NoError(t, err)
    assert.Len(t, results, 2)
    assert.Equal(t, doc1_path, results[0])
    assert.Equal(t, doc2_path, results[1])
}

func TestVSMRankingBasic(t *testing.T) {
    dir := t.TempDir()
    service := application.NewIndexService(dir, "english")

    doc1_path := filepath.Join(dir, "doc1.txt")
    err := os.WriteFile(doc1_path, []byte("apple apple other word test"), 0644)
    assert.NoError(t, err)

    doc2_content := "apple apple " + strings.Repeat("unique ", 98)
    doc2_path := filepath.Join(dir, "doc2.txt")
    err = os.WriteFile(doc2_path, []byte(doc2_content), 0644)
    assert.NoError(t, err)

    for i := 0; i < 10; i++ {
        path := filepath.Join(dir, fmt.Sprintf("no_apple_%d.txt", i))
        os.WriteFile(path, []byte(strings.Repeat("unique ", 50)), 0644)
        service.AddDocument(path, "", "")
    }
    
    assert.NoError(t, service.AddDocument(doc1_path, "", ""))
    assert.NoError(t, service.AddDocument(doc2_path, "", ""))
    defer service.Close()

    results, err := service.GetRangeByVSM("apple", 10)
    assert.NoError(t, err)
    assert.Len(t, results, 2)
    assert.Equal(t, doc1_path, results[0])
    assert.Equal(t, doc2_path, results[1])
}

func TestVSMRankingMultiTerm(t *testing.T) {
    dir := t.TempDir()
    service := application.NewIndexService(dir, "english")

    doc1_path := filepath.Join(dir, "doc1.txt")
    err := os.WriteFile(doc1_path, []byte("apple tree other"), 0644)
    assert.NoError(t, err)

    doc2_path := filepath.Join(dir, "doc2.txt")
    err = os.WriteFile(doc2_path, []byte("apple other words"), 0644)
    assert.NoError(t, err)

    for i := 0; i < 10; i++ {
        path := filepath.Join(dir, fmt.Sprintf("no_terms_%d.txt", i))
        os.WriteFile(path, []byte(strings.Repeat("unique ", 50)), 0644)
        service.AddDocument(path, "", "")
    }
    
    assert.NoError(t, service.AddDocument(doc1_path, "", ""))
    assert.NoError(t, service.AddDocument(doc2_path, "", ""))
    defer service.Close()

    results, err := service.GetRangeByVSM("apple tree", 10)
    assert.NoError(t, err)
    assert.Len(t, results, 2)
    assert.Equal(t, doc1_path, results[0])
    assert.Equal(t, doc2_path, results[1])
}

func TestVSMRankingPersistence(t *testing.T) {
    dir := t.TempDir()
    
    doc_path := filepath.Join(dir, "doc.txt")
    err := os.WriteFile(doc_path, []byte("apple tree sun"), 0644)
    assert.NoError(t, err)

    service := application.NewIndexService(dir, "english")
    assert.NoError(t, service.AddDocument(doc_path, "", ""))
    service.Close()

    restored := application.OpenIndexService(dir)
    assert.NotNil(t, restored)
    defer restored.Close()

    results, err := restored.GetRangeByVSM("apple", 10)
    assert.NoError(t, err)
    assert.Contains(t, results, doc_path)
}

func TestVSM_vs_TFIDF(t *testing.T) {
    dir := t.TempDir()
    service := application.NewIndexService(dir, "english")

    doc1_path := filepath.Join(dir, "doc1.txt")
    err := os.WriteFile(doc1_path, []byte("apple apple other"), 0644)
    assert.NoError(t, err)

    doc2_content := "apple apple " + strings.Repeat("unique ", 50)
    doc2_path := filepath.Join(dir, "doc2.txt")
    err = os.WriteFile(doc2_path, []byte(doc2_content), 0644)
    assert.NoError(t, err)

    for i := 0; i < 10; i++ {
        path := filepath.Join(dir, fmt.Sprintf("no_apple_%d.txt", i))
        os.WriteFile(path, []byte(strings.Repeat("unique ", 50)), 0644)
        service.AddDocument(path, "", "")
    }
    
    assert.NoError(t, service.AddDocument(doc1_path, "", ""))
    assert.NoError(t, service.AddDocument(doc2_path, "", ""))
    defer service.Close()

    vsm_results, _ := service.GetRangeByVSM("apple", 10)

    assert.Equal(t, doc1_path, vsm_results[0])
}
