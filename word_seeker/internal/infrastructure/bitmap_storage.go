package infrastructure

import (
	"path/filepath"

	"BIS/word_seeker/internal/domain"
	"BIS/lsm_tree/pkg/tree"
)

type BitmapStorage struct {
	Data tree.Tree
}

func NewBitmapStorage(dir string) *BitmapStorage {
	return &BitmapStorage{
		Data: *tree.NewTree(filepath.Join(dir, "bm_storage")),
	}
}

func OpenBitmapStorage(dir string) *BitmapStorage {
	return &BitmapStorage{
		Data: *tree.OpenTree(filepath.Join(dir, "bm_storage")),
	}
}

func (s *BitmapStorage) Close() {
	s.Data.Close()
}

func (s *BitmapStorage) Get(key string) *domain.Bitmap {
	val, ok := s.Data.Get(key)
	if !ok {
		return nil
	}
	return domain.GetBitmap(val)
}

func (s *BitmapStorage) GetRange(from string, to string) *domain.Bitmap {
	vals := s.Data.GetRange(from, to)

	res := domain.NewBitmap()
	for _, val := range vals {
		bm := domain.GetBitmap(val)
		res = res.Or(bm)
	}

	return res
}

func (s *BitmapStorage) Put(key string, b *domain.Bitmap) error {
	content, err := b.ToBytes()
	if err != nil {
		return err
	}

	s.Data.Add(key, content)
	return nil
}
