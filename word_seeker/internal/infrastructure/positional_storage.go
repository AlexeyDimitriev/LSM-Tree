package infrastructure

import (
	"path/filepath"

	"BIS/lsm_tree/pkg/tree"
	"BIS/word_seeker/internal/domain"
)

type PositionalStorage struct {
	Data tree.Tree
}

func NewPositionalStorage(dir string) *PositionalStorage {
	return &PositionalStorage{
		Data: *tree.NewTree(filepath.Join(dir, "pi_storage")),
	}
}

func OpenPositionalStorage(dir string) *PositionalStorage {
	return &PositionalStorage{
		Data: *tree.OpenTree(filepath.Join(dir, "pi_storage")),
	}
}

func (s *PositionalStorage) Close() {
	s.Data.Close()
}

func (s *PositionalStorage) Get(key string) *domain.PositionalIndex {
	val, ok := s.Data.Get(key)
	if !ok {
		return nil
	}
	ind := &domain.PositionalIndex{Key: key}
	ind.Deserialize(val)
	return ind
}

func (s *PositionalStorage) Put(key string, p *domain.PositionalIndex) error {
	content, err := p.Serialize()
	if err != nil {
		return err
	}

	s.Data.Add(key, content)
	return nil
}
