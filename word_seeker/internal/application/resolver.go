package application

import (
	"fmt"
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

func (r Resolver) ResolveDateValidInDiapasone(from string, to string) *domain.Bitmap {
	return r.service.Storage.BMStorage.GetRange("@deleted:" + from + "_", "@deleted:INFINITY").Or(
		r.service.Storage.BMStorage.GetRange("@created:1970-01-01", "@created:" + to + "_"),
	)
}

func (r Resolver) ResolveDateCreatedInDiapasone(from string, to string) *domain.Bitmap {
	start_date := fmt.Sprintf("@created:%s", from)
	end_date := fmt.Sprintf("@created:%s", to)

	fmt.Println(start_date, end_date)

	res_data := r.service.Storage.BMStorage.GetRange(start_date, end_date)

	return res_data
}
