package application

import (
	"BIS/word_seeker/internal/domain"
)

type Resolver struct {
	max_doc_id int
	service *IndexService
}

func(r Resolver) Resolve(term string) *domain.Bitmap {
	tokens := r.service.Tokenizer.Tokenize(term)
	if len(tokens) == 0 {
		return domain.NewBitmap()
	}
	normalized := tokens[0]

	word_id, ok := r.service.Storage.WordDictionary.GetId(normalized)
	if !ok {
		return domain.NewBitmap()
	}

	bm := r.service.Storage.BMStorage.Get(word_id)
	if bm == nil {
		return domain.NewBitmap()
	}

	return bm
}

func (r Resolver) GetMaxDocId() int {
	return r.max_doc_id
}
