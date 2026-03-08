package application

import (
	"os"
	"bufio"

	"BIS/word_seeker/internal/domain"
)

type NGramSearchService struct {
	Index *IndexService
}

func NewNGramSearchService(dir string, lang string) *NGramSearchService {
	return &NGramSearchService{
		Index: NewIndexServiceWithoutStemming(dir, lang),
	}
}

func OpenNGramSearchService(dir string) *NGramSearchService {
	return &NGramSearchService{
		Index: OpenIndexServiceWithoutStemming(dir),
	}
}

func (service *NGramSearchService) AddDocument(path string) error {
	ngrams := make([]string, 0)

	file, err := os.Open(path)
    if err != nil {
        return err
    }

    scanner := bufio.NewScanner(file)
    scanner.Split(bufio.ScanWords)

    for scanner.Scan() {
		tokenized := service.Index.Tokenizer.Tokenize(scanner.Text())
		if len(tokenized) == 0 {
			continue
		}

		raw_word := tokenized[0]
		cur_ngrams := domain.GetNGramsWithPrefix(raw_word)

		ngrams = append(ngrams, cur_ngrams...)
    }
    if err := scanner.Err(); err != nil {
        return err
    }
	
	return service.Index.AddDocument(path, ngrams...)
}

func (service *NGramSearchService) Close() {
	service.Index.Close()
}

func (service *NGramSearchService) SearchByPrefix(prefix string) ([]string, error) {
	prefix_ngrams := domain.GetNGramsWithPrefix(prefix)

	query := ""
	if len(prefix_ngrams) > 0 {
		query = prefix_ngrams[0]
	}
	for i := 1; i < len(prefix_ngrams); i++ {
		query += " AND " + prefix_ngrams[i]
	}
	return service.Index.Search(query)
}

func (service *NGramSearchService) SearchWildcard(card string) ([]string, error) {
	card_ngrams := domain.GetWildcardNGrams(card)

	query := ""
	if len(card_ngrams) > 0 {
		query = card_ngrams[0]
	}
	for i := 1; i < len(card_ngrams); i++ {
		query += " AND " + card_ngrams[i]
	}
	return service.Index.Search(query)
}
