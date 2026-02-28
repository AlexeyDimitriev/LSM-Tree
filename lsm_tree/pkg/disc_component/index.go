package disccomponent

import (

)

type IndexBlock struct {
	Offsets []int64
}

func NewIndexBlock() *IndexBlock {
	return &IndexBlock{}
}

func (i *IndexBlock) Add(offset int64) {
	i.Offsets = append(i.Offsets, offset)
}
