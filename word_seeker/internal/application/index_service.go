package application

import (
	"BIS/word_seeker/internal/domain"
	"BIS/word_seeker/internal/infrastructure"
	"bufio"
	"fmt"
	"os"
	"path/filepath"
)

type IndexService struct {
	Storage *infrastructure.IndexStorage
	Tokenizer *domain.Tokenizer
}

func NewIndexService(dir string, lang string) *IndexService {
	return &IndexService{
		Storage: infrastructure.NewIndexStorage(dir),
		Tokenizer: domain.NewTokenizer(lang),
	}
}

func NewIndexServiceWithoutStemming(dir string, lang string) *IndexService {
	return &IndexService{
		Storage: infrastructure.NewIndexStorage(dir),
		Tokenizer: domain.NewTokenizerWithoutStemming(lang),
	}
}

func OpenIndexService(dir string) *IndexService {
	content, err := os.ReadFile(filepath.Join(dir, "language.txt"))
	if err != nil {
		return nil
	}

	language := string(content)

	return &IndexService{
		Storage: infrastructure.OpenIndexStorage(dir),
		Tokenizer: domain.NewTokenizer(language),
	}
}

func OpenIndexServiceWithoutStemming(dir string) *IndexService {
	content, err := os.ReadFile(filepath.Join(dir, "language.txt"))
	if err != nil {
		return nil
	}

	language := string(content)

	return &IndexService{
		Storage: infrastructure.OpenIndexStorage(dir),
		Tokenizer: domain.NewTokenizerWithoutStemming(language),
	}
}

func (service *IndexService) Close() {
	language_path := filepath.Join(service.Storage.Dir, "language.txt")

	file, err := os.Create(language_path)
	if err != nil {
		return
	}
	defer file.Close()

	err = os.WriteFile(language_path, []byte(service.Tokenizer.GetLanguage()), 0644)
	if err != nil {
		return
	}

	service.Storage.Close()
}

func (service *IndexService) AddDocument(path string, tags ...string) error {
	doc_id, ok := service.Storage.DocumentDictionary.InsertPath(path)
	if !ok {
		return fmt.Errorf("Error with adding document to dictionary.")
	}

	file, err := os.Open(path)
    if err != nil {
        return err
    }

    scanner := bufio.NewScanner(file)
    scanner.Split(bufio.ScanWords)

    for scanner.Scan() {
		tokenized := service.Tokenizer.Tokenize(scanner.Text())
		if len(tokenized) == 0 {
			continue
		}

		raw_word := tokenized[0]
        word, ok := service.Storage.WordDictionary.GetId(raw_word)
		if !ok {
			service.Storage.WordDictionary.InsertWord(raw_word)
			word, _ = service.Storage.WordDictionary.GetId(raw_word)
		}

		data := service.Storage.BMStorage.Get(word)

		if data == nil {
			data = domain.NewBitmap()
		}
		data.Data.Add(uint32(doc_id))

		service.Storage.BMStorage.Put(word, data)
    }
    if err := scanner.Err(); err != nil {
        return err
    }

	for _, tag := range tags {
		tokenized := service.Tokenizer.Tokenize(tag)
		if len(tokenized) == 0 {
			continue
		}

		raw_word := tokenized[0]
        word, ok := service.Storage.WordDictionary.GetId(raw_word)
		if !ok {
			service.Storage.WordDictionary.InsertWord(raw_word)
			word, _ = service.Storage.WordDictionary.GetId(raw_word)
		}

		data := service.Storage.BMStorage.Get(word)

		if data == nil {
			data = domain.NewBitmap()
		}
		data.Data.Add(uint32(doc_id))

		service.Storage.BMStorage.Put(word, data)
	}

	return nil
}

func (service *IndexService) Search(query string) ([]string, error) {
	root, err := domain.ParseQuery(query)
	if err != nil {
		return nil, err
	}

	resolver := Resolver{
		max_doc_id: service.Storage.DocumentDictionary.Generator.NextId - 1,
		service: service,
	}

	res_bitmap := root.Evaluate(resolver)

	var results []string

	it := res_bitmap.Data.Iterator()
	for it.HasNext() {
		doc_id := it.Next()

		path, ok := service.Storage.DocumentDictionary.GetPath(int(doc_id))
		if ok {
			results = append(results, path)
		}
	}

	return results, nil
}
