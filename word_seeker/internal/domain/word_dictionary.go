package domain

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type WordDict struct {
	WordToId map[string]string `json:"word_to_id"`
	IdToWord map[string]string `json:"id_to_word"`
	IdToNumDocs map[string]int `json:"id_to_num_docs"`
	Generator *IdGenerator `json:"generator"`
}

func NewWordDict() *WordDict {
	return &WordDict{
		WordToId: make(map[string]string),
		IdToWord: make(map[string]string),
		IdToNumDocs: make(map[string]int),
		Generator: NewIdGenerator(),
	}
}

func OpenWordDict(dir string) *WordDict {
	path := filepath.Join(dir, "word_dict.json")

	file, err := os.Open(path)
	if os.IsNotExist(err) {
		return NewWordDict()
	}
	if err != nil {
		return nil
	}
	defer file.Close()

	decoder := json.NewDecoder(file)

	dict := &WordDict{}
	if err := decoder.Decode(dict); err != nil {
		return nil
	}

	return dict
}

func (dict *WordDict) Close(dir string) error {
	path := filepath.Join(dir, "word_dict.json")

	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	return encoder.Encode(dict)
}

func (dict *WordDict) GetId(word string) (string, bool) {
	val, ok := dict.WordToId[word]
	return val, ok
}

func (dict *WordDict) GetWord(id string) (string, bool) {
	val, ok := dict.IdToWord[id]
	return val, ok
}

func (dict *WordDict) InsertWord(word string) bool {
	_, ok := dict.GetWord(word)
	if ok {
		return false
	}

	id := dict.Generator.GetIdString()
	dict.IdToWord[id] = word
	dict.WordToId[word] = id
	dict.IdToNumDocs[id] = 0

	return true
}

func (dict *WordDict) AddDocToWord(id string) error {
	_, ok := dict.IdToNumDocs[id]
	if !ok {
		return fmt.Errorf("No such word id: %v", id)
	}

	dict.IdToNumDocs[id]++
	return nil
}

func (dict *WordDict) GetDocsCount(id string) (int, error) {
	_, ok := dict.IdToNumDocs[id]
	if !ok {
		return 0, fmt.Errorf("No such word id: %v", id)
	}

	return dict.IdToNumDocs[id], nil	
}
