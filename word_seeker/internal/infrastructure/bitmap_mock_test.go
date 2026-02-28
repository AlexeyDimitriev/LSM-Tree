package infrastructure_test

import (
	"BIS/word_seeker/internal/domain"
)

func bitmap(ids ...int) *domain.Bitmap {
	b := domain.NewBitmap()
		for _, id := range ids {
			b.AddDocId(id)
		}
	return b
}
