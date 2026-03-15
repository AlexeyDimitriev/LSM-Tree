package disccomponent

import (
	"os"
	"io"

	"BIS/lsm_tree/internal/types"
)

type DiscIterator struct {
	File *os.File
	To types.Key
	Indices *IndexBlock
	Ind uint32
	key types.Key
	content types.Content
}

func NewDiscIterator(component *DiscComponent, file *os.File, from types.Key, to types.Key) *DiscIterator {
	ind := component.Search(from)
	_, err := file.Seek(component.Indices.Offsets[ind], io.SeekStart)
	if err != nil {
		return nil
	}
	k, c, _, err := Decode(file)
	if err != nil {
		return nil
	}

	it := &DiscIterator{
		File: file,
		To: to,
		Indices: component.Indices,
		Ind: ind,
		key: k,
		content: c,
	}

	if k < from {
		it.Next()
	}

	return it
}

func (it *DiscIterator) Key() types.Key {
	return it.key
}

func (it *DiscIterator) Content() types.Content {
	return it.content
}

func (it *DiscIterator) Valid() bool {
	return it.Ind >= 0 && it.Ind < uint32(len(it.Indices.Offsets)) && (it.key < it.To || it.To == "")
}

func (it *DiscIterator) Next() {
	it.Ind++;
	if !it.Valid() {
		return
	}

	_, err := it.File.Seek(it.Indices.Offsets[it.Ind], io.SeekStart)
	if err != nil {
		return
	}
	k, c, _, err := Decode(it.File)
	if err != nil {
		return
	}
	
	it.key = k
	it.content = c
}
