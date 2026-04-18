package infrastructure

import (
	"fmt"
	"path/filepath"

	"BIS/lsm_tree/pkg/tree"
	"BIS/word_seeker/internal/domain"
)

type ChampionStorage struct {
	Tier1 tree.Tree // 10
	Tier2 tree.Tree // 100
	Tier3 tree.Tree // 1000
	Fallback tree.Tree // all
}

func NewChampionStorage(dir string) *ChampionStorage {
	return &ChampionStorage{
		Tier1: *tree.NewTree(filepath.Join(dir, "ch_storage", "t1")),
		Tier2: *tree.NewTree(filepath.Join(dir, "ch_storage", "t2")),
		Tier3: *tree.NewTree(filepath.Join(dir, "ch_storage", "t3")),
		Fallback: *tree.NewTree(filepath.Join(dir, "ch_storage", "t0")),
	}
}

func OpenChampionStorage(dir string) *ChampionStorage {
	return &ChampionStorage{
		Tier1: *tree.OpenTree(filepath.Join(dir, "ch_storage", "t1")),
		Tier2: *tree.OpenTree(filepath.Join(dir, "ch_storage", "t2")),
		Tier3: *tree.OpenTree(filepath.Join(dir, "ch_storage", "t3")),
		Fallback: *tree.OpenTree(filepath.Join(dir, "ch_storage", "t0")),
	}
}

func (s *ChampionStorage) Close() {
	s.Tier1.Close()
	s.Tier2.Close()
	s.Tier3.Close()
	s.Fallback.Close()
}

func (s *ChampionStorage) Get(key string, tier int) *domain.ChampionList {
	if tier < 0 || tier > 3 {
		return nil
	}
	var val []byte
	var ok bool
	if tier == 1 {
		val, ok = s.Tier1.Get(key)
	} else if tier == 2 {
		val, ok = s.Tier2.Get(key)
	} else if tier == 3 {
		val, ok = s.Tier3.Get(key)
	} else if tier == 0 {
		val, ok = s.Fallback.Get(key)
	}
	if !ok {
		return nil
	}
	list := domain.NewChampionList(key, tier)
	list.Deserialize(val)
	return list
}

func (s *ChampionStorage) Put(key string, tier int, list *domain.ChampionList) error {
	if tier < 0 || tier > 3 {
		return fmt.Errorf("Invalid tier: %v", tier)
	}
	
	content, err := list.Serialize()
	if err != nil {
		return err
	}

	if tier == 1 {
		s.Tier1.Add(key, content)
	} else if tier == 2 {
		s.Tier2.Add(key, content)
	} else if tier == 3 {
		s.Tier3.Add(key, content)
	} else if tier == 0 {
		s.Fallback.Add(key, content)
	}

	return nil
}
