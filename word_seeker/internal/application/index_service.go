package application

import (
	"BIS/word_seeker/internal/domain"
	"BIS/word_seeker/internal/infrastructure"
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"math"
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

func (service *IndexService) AddDocument(path string, created_date string, deleted_date string) error {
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

	pos := -1
	cnt := 0
	baseWordCount := make(map[string]int, 0)
    for scanner.Scan() {
		pos++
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

		posIdx := service.Storage.PosStorage.Get(word)
		if posIdx == nil {
			posIdx = domain.NewPositionalIndex(word)
		}
		err = posIdx.Add(doc_id, pos)
		if err != nil {
			fmt.Println("ERROR: ", err.Error())
			continue
		}
		service.Storage.PosStorage.Put(word, posIdx)

		_, ok = baseWordCount[word]
		if !ok {
			baseWordCount[word] = 0
			service.Storage.WordDictionary.AddDocToWord(word)
		}
		baseWordCount[word]++

		cnt++
    }
    if err := scanner.Err(); err != nil {
        return err
    }

	service.Storage.DocumentDictionary.InsertLength(doc_id, cnt)

	for word, wordCount := range baseWordCount {
		for tier := 0; tier <= 3; tier++ {
			list := service.Storage.ChampStorage.Get(word, tier)
			if list == nil {
				list = domain.NewChampionList(word, tier)
			}

			list.Add(
				doc_id,
				float32(wordCount) / float32(cnt),
			)
			// fmt.Println("ADD: ", doc_id, word, wordCount, cnt)
			service.Storage.ChampStorage.Put(word, tier, list)
		}
	}

	if created_date != "" {
		raw_word := "@created:" + created_date

		fmt.Println(path, raw_word, doc_id)

		data := service.Storage.BMStorage.Get(raw_word)

		if data == nil {
			data = domain.NewBitmap()
		}
		data.Data.Add(uint32(doc_id))

		service.Storage.BMStorage.Put(raw_word, data)
	}

	if deleted_date != "" {
		raw_word := "@deleted:" + created_date

		data := service.Storage.BMStorage.Get(raw_word)

		if data == nil {
			data = domain.NewBitmap()
		}
		data.Data.Add(uint32(doc_id))

		service.Storage.BMStorage.Put(raw_word, data)
	} else {
		raw_word := "@deleted:INF"

		data := service.Storage.BMStorage.Get(raw_word)

		if data == nil {
			data = domain.NewBitmap()
		}
		data.Data.Add(uint32(doc_id))

		service.Storage.BMStorage.Put(raw_word, data)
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

func (service *IndexService) SearchByPhrase(phrase string) ([]string, error) {
	words := strings.Split(phrase, " ")
	pos := -1
	last_idx := &domain.PositionalIndex{}
	doc_ids := make(map[int]bool, 0)
	for _, word := range words {
		pos++
		tokenized := service.Tokenizer.Tokenize(word)
		if len(tokenized) == 0 {
			continue
		}

		raw_word := tokenized[0]
        word_id, ok := service.Storage.WordDictionary.GetId(raw_word)
		if !ok {
			return []string{}, nil
		}

		idx := service.Storage.PosStorage.Get(word_id)
		
		if pos == 0 {
			for doc_id := range idx.Data {
				doc_ids[doc_id] = true
			}

			last_idx = idx
		} else {
			temp_idx := domain.NewPositionalIndex(word_id)
			for doc_id, has := range doc_ids {
				if !has {
					continue
				}
				found := false

				for pos, has := range last_idx.Data[doc_id] {
					if !has {
						continue
					}

					if idx.Data[doc_id][pos + 1] {
						found = true
						temp_idx.Add(doc_id, pos + 1)
					}
				}

				if !found {
					doc_ids[doc_id] = false
				}
			}
			last_idx = temp_idx
		}
	}

	results := make([]string, 0)
	for doc_id, has := range doc_ids {
		if !has {
			continue
		}

		path, ok := service.Storage.DocumentDictionary.GetPath(doc_id)
		if ok {
			results = append(results, path)
		}
	}

	return results, nil
}

func (service *IndexService) getIDF(word_id string) float32 {
	D := service.Storage.DocumentDictionary.DocsCount
	if D == 0 {
		return 0
	}
	
	d, ok := service.Storage.WordDictionary.IdToNumDocs[word_id]
	if !ok {
		d = 1
	}

	return float32(math.Log(float64(D) / float64(d)))
}

func (service *IndexService) searchInTierTFIDF(words []string, tier int) ([]string) {
	docScores := make(map[int]float32, 0)

	for _, word := range words {
		list := service.Storage.ChampStorage.Get(word, tier)
		if list == nil {
			// fmt.Println("List is nil")
			continue
		}

		idf := service.getIDF(word)

		for _, elem := range list.Data {
			tf := elem.Score

			_, ok := docScores[elem.DocID]
			if !ok {
				docScores[elem.DocID] = 0
			}
			// fmt.Println("TF: ", tf, " IDF: ", idf, " ID: ", elem.DocID)
			docScores[elem.DocID] += tf * idf
		}
	}

	list := domain.NewChampionList("", tier)
	docIDs := make([]int, 0)
	scores := make([]float32, 0)
	for docID, score := range docScores {
		docIDs = append(docIDs, docID)
		scores = append(scores, score)
	}

	list.AddMany(docIDs, scores)

	results := make([]string, 0)
	for _, elem := range list.Data {
		// fmt.Println(elem.DocID, elem.Score)
		docID := elem.DocID
		path, ok := service.Storage.DocumentDictionary.GetPath(docID)
		if ok {
			results = append(results, path)
		}
	}

	return results
}

func (service *IndexService) GetRangeByTFIDF(query string, k int) ([]string, error) {
	words := strings.Fields(query)
	if len(words) == 0 {
		return []string{}, nil
	}
	wordIDs := make([]string, 0)
	for _, word := range words {
		tokenized := service.Tokenizer.Tokenize(word)
		if len(tokenized) == 0 {
			continue
		}

		raw_word := tokenized[0]
        word_id, ok := service.Storage.WordDictionary.GetId(raw_word)
		if !ok {
			continue
		}

		wordIDs = append(wordIDs, word_id)
	}

	for tier := 1; tier <= 3; tier++ {
		res := service.searchInTierTFIDF(wordIDs, tier)

		if len(res) >= k {
			return res[:k], nil
		}
	}

	res := service.searchInTierTFIDF(wordIDs, 0)

	if len(res) >= k {
		return res[:k], nil
	}
	return res, nil
}

func (service *IndexService) getQueryNorm(wordIDs []string) float32 {
	if len(wordIDs) == 0 {
		return 1
	}

	queryNormSquared := float64(0)
	for _, wordID := range wordIDs {
		idf := float64(service.getIDF(wordID))
		tf := float64(1) / float64(len(wordIDs))
		queryNormSquared += tf * idf * tf * idf
	}

	return float32(math.Sqrt(float64(queryNormSquared)))
}

func (service *IndexService) searchInTierVSM(words []string, tier int, queryNorm float32) []string {
	dotProducts := make(map[int]float32, 0)
	docNormSquared := make(map[int]float32, 0)

	for _, word := range words {
		list := service.Storage.ChampStorage.Get(word, tier)
		if list == nil {
			continue
		}

		idf := service.getIDF(word)
		queryTF := float32(1) / float32(len(words))

		for _, elem := range list.Data {
			tf := elem.Score

			_, ok := dotProducts[elem.DocID]
			if !ok {
				dotProducts[elem.DocID] = 0
			}
			dotProducts[elem.DocID] += tf * idf * queryTF * idf

			_, ok = docNormSquared[elem.DocID]
			if !ok {
				docNormSquared[elem.DocID] = 0
			}
			docNormSquared[elem.DocID] += tf * idf * tf * idf
		}
	}

	scoresMap := make(map[int]float32, 0)
	for docID, dotProduct := range dotProducts {
		docNorm := float32(math.Sqrt(float64(docNormSquared[docID])))
		scoresMap[docID] = dotProduct / (docNorm * queryNorm)
	}

	list := domain.NewChampionList("", tier)
	docIDs := make([]int, 0)
	scores := make([]float32, 0)
	for docID, _ := range dotProducts {
		docIDs = append(docIDs, docID)
		scores = append(scores, scoresMap[docID])
	}

	list.AddMany(docIDs, scores)

	results := make([]string, 0)
	for _, elem := range list.Data {
		docID := elem.DocID
		path, ok := service.Storage.DocumentDictionary.GetPath(docID)
		if ok {
			results = append(results, path)
		}
	}

	return results
}

func (service *IndexService) GetRangeByVSM(query string, k int) ([]string, error) {
	words := strings.Fields(query)
	if len(words) == 0 {
		return []string{}, nil
	}
	wordIDs := make([]string, 0)
	for _, word := range words {
		tokenized := service.Tokenizer.Tokenize(word)
		if len(tokenized) == 0 {
			continue
		}

		raw_word := tokenized[0]
        word_id, ok := service.Storage.WordDictionary.GetId(raw_word)
		if !ok {
			continue
		}

		wordIDs = append(wordIDs, word_id)
	}

	for tier := 1; tier <= 3; tier++ {
		res := service.searchInTierVSM(wordIDs, tier, service.getQueryNorm(wordIDs))

		if len(res) >= k {
			return res[:k], nil
		}
	}

	res := service.searchInTierVSM(wordIDs, 0, service.getQueryNorm(wordIDs))

	if len(res) >= k {
		return res[:k], nil
	}
	return res, nil
}
