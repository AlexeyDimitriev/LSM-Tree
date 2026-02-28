package infrastructure

import (
	"BIS/word_seeker/internal/domain"
)

type IndexStorage struct {
	Dir string
	WordDictionary *domain.WordDict
	DocumentDictionary *domain.DocDict
	BMStorage *BitmapStorage
}

func NewIndexStorage(dir string) *IndexStorage {
	return &IndexStorage{
		Dir: dir,
		WordDictionary: domain.NewWordDict(),
		DocumentDictionary: domain.NewDocDict(),
		BMStorage: NewBitmapStorage(dir),
	}
}

func OpenIndexStorage(dir string) *IndexStorage {
	return &IndexStorage{
		Dir: dir,
		WordDictionary: domain.OpenWordDict(dir),
		DocumentDictionary: domain.OpenDocDict(dir),
		BMStorage: OpenBitmapStorage(dir),
	}
}

func (storage *IndexStorage) Close() error {
	err := storage.WordDictionary.Close(storage.Dir)
	if err != nil {
		return err
	}

	err = storage.DocumentDictionary.Close(storage.Dir)
	if err != nil {
		return err
	}

	storage.BMStorage.Close()
	return nil
}
