package domain

import (
	"bytes"
	"encoding/gob"
)

type PositionalIndex struct {
	Key string
	Data map[int]map[int]bool
}

func NewPositionalIndex(key string) *PositionalIndex {
	return &PositionalIndex{
		Key: key,
		Data: make(map[int]map[int]bool, 0),
	}
}

func (ind *PositionalIndex) Add(docID int, pos int) error {
	_, ok := ind.Data[docID]
	if !ok {
		ind.Data[docID] = make(map[int]bool, 0)
	}
	ind.Data[docID][pos] = true
	return nil
}

func (ind *PositionalIndex) Serialize() ([]byte, error) {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	err := enc.Encode(ind.Data)
	return buf.Bytes(), err
}

func (ind *PositionalIndex) Deserialize(content []byte) error {
	buf := bytes.NewBuffer(content)
	dec := gob.NewDecoder(buf)
	err := dec.Decode(&ind.Data)
	return err
}
