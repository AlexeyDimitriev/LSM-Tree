package domain

import (
	"github.com/RoaringBitmap/roaring"
)

type Bitmap struct {
	Data roaring.Bitmap
}

func NewBitmap() *Bitmap {
	return &Bitmap{
		Data: *roaring.NewBitmap(),
	}
}

func GetBitmap(data []byte) *Bitmap {
	bitmap := roaring.NewBitmap()
	if err := bitmap.UnmarshalBinary(data); err != nil {
		return nil
	}
	return &Bitmap{
		Data: *bitmap,
	}
}

func (b *Bitmap) GetDocIds() []int {
	stored := b.Data.ToArray()
	res := make([]int, len(stored))
	for i, val := range stored {
		res[i] = int(val)
	}
	return res
}

func (b *Bitmap) AddDocId(doc_id int) {
	b.Data.AddInt(doc_id)
}

func (b *Bitmap) ToBytes() ([]byte, error) {
	return b.Data.ToBytes()
}

func (b *Bitmap) And(b1 *Bitmap) *Bitmap {
	return &Bitmap{
		Data: *roaring.And(&b.Data, &b1.Data),
	}
}

func (b *Bitmap) Or(b1 *Bitmap) *Bitmap {
	return &Bitmap{
		Data: *roaring.Or(&b.Data, &b1.Data),
	}
}

func (b *Bitmap) Not(max_id int) *Bitmap {
	universe := roaring.New()
	universe.AddRange(0, uint64(max_id + 1))
	return &Bitmap{
		Data: *roaring.AndNot(universe, &b.Data),
	}
}
