package domain

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type DocDict struct {
	DocsCount int `json:"docs_count"`
	IdToPath map[int]string `json:"id_to_path"`
	IdToLength map[int]int `json:"id_to_length"`
	Generator *IdGenerator `json:"generator"`
}

func NewDocDict() *DocDict {
	return &DocDict{
		DocsCount: 0,
		IdToPath: make(map[int]string),
		IdToLength: make(map[int]int),
		Generator: NewIdGenerator(),
	}
}

func OpenDocDict(dir string) *DocDict {
	path := filepath.Join(dir, "doc_dict.json")

	file, err := os.Open(path)
	if os.IsNotExist(err) {
		return NewDocDict()
	}
	if err != nil {
		return nil
	}
	defer file.Close()

	decoder := json.NewDecoder(file)

	dict := &DocDict{}
	if err := decoder.Decode(dict); err != nil {
		return nil
	}

	return dict
}

func (dict *DocDict) GetPath(id int) (string, bool) {
	val, ok := dict.IdToPath[id]
	return val, ok
}

func (dict *DocDict) GetLength(id int) (int, bool) {
	val, ok := dict.IdToLength[id]
	return val, ok
}

func (dict *DocDict) InsertPath(path string) (int, bool) {
	id := dict.Generator.GetIdInt()
	_, ok := dict.IdToPath[id]
	if !ok {
		dict.DocsCount++
	}
	dict.IdToPath[id] = path
	return id, true
}

func (dict *DocDict) InsertLength(id int, len int) (bool) {
	_, ok := dict.IdToPath[id]
	if !ok {
		return false
	}
	dict.IdToLength[id] = len
	return true
}

func (dict *DocDict) Close(dir string) error {
	path := filepath.Join(dir, "doc_dict.json")

	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	return encoder.Encode(dict)
}
