package domain

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"sort"
)

type ChampionElement struct {
	DocID int
	Score float32
}

const tier1Len int = 10
const tier2Len int = 100
const tier3Len int = 1000

type ChampionList struct {
	Key string
	Data []ChampionElement
	Capacity int
}

func NewChampionList(key string, tier int) *ChampionList {
	if (tier > 3 || tier < 0) {
		return nil
	}

	capacity := tier1Len
	if tier == 2 {
		capacity = tier2Len
	} else if tier == 3 {
		capacity = tier3Len
	} else if tier == 0 {
		capacity = -1
	}

	return &ChampionList{
		Key: key,
		Data: make([]ChampionElement, 0, max(capacity, 1)),
		Capacity: capacity,
	}
}

func (l *ChampionList) Add(docID int, score float32) error {
	newElem := ChampionElement {
		DocID: docID,
		Score: score,
	}

	l.Data = append(l.Data, newElem)
	sort.Slice(l.Data, 
		func(a, b int) bool {
			return l.Data[a].Score > l.Data[b].Score
		},
	)

	if l.Capacity != -1 && len(l.Data) > l.Capacity {
		l.Data = l.Data[:l.Capacity]
	}

	return nil
}

func (l *ChampionList) AddMany(docIDs []int, scores []float32) error {
	if len(docIDs) != len(scores) {
		return fmt.Errorf("Array sizes do not match")
	}

	for i := 0; i <len(docIDs); i++ {
		newElem := ChampionElement {
			DocID: docIDs[i],
			Score: scores[i],
		}

		l.Data = append(l.Data, newElem)
	}
	
	sort.Slice(l.Data, 
		func(a, b int) bool {
			return l.Data[a].Score > l.Data[b].Score
		},
	)

	if l.Capacity != -1 && len(l.Data) > l.Capacity {
		l.Data = l.Data[:l.Capacity]
	}

	return nil
}

func (l *ChampionList) Serialize() ([]byte, error) {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	err := enc.Encode(l.Data)
	return buf.Bytes(), err
}

func (l *ChampionList) Deserialize(content []byte) error {
	buf := bytes.NewBuffer(content)
	dec := gob.NewDecoder(buf)
	err := dec.Decode(&l.Data)
	return err
}
