package disccomponent

import (
	"encoding/binary"
	"io"
	"os"
	"path/filepath"

	"BIS/lsm_tree/internal/iterator"
	"BIS/lsm_tree/internal/types"
)

type DiscComponent struct {
	File *os.File
	Filename string
	Indices *IndexBlock
	Filter *BloomFilter
	Count uint32
}

func OpenDiscComponent(path string) *DiscComponent {
	file, err := os.Open(path)
	if err != nil {
		return nil
	}

	_, err = file.Seek(-MetaDataSize, io.SeekEnd)
	if err != nil {
		return nil
	}

	index_offset_bytes := make([]byte, 8)
	_, err = file.Read(index_offset_bytes)
	if err != nil {
		return nil
	}

	bloom_offset_bytes := make([]byte, 8)
	_, err = file.Read(bloom_offset_bytes)
	if err != nil {
		return nil
	}

	count_bytes := make([]byte, 4)
	_, err = file.Read(count_bytes)
	if err != nil {
		return nil
	}

	index_offset := int64(binary.LittleEndian.Uint64(index_offset_bytes))
	bloom_offset := int64(binary.LittleEndian.Uint64(bloom_offset_bytes))
	count := uint32(binary.LittleEndian.Uint32(count_bytes))

	indices := NewIndexBlock()
	_, err = file.Seek(index_offset, io.SeekStart)
	if err != nil {
		return nil
	}

	for i := uint32(0); i < count; i++ {
		offset_bytes := make([]byte, 8)
		_, err = file.Read(offset_bytes)
		if err != nil {
			return nil
		}

		offset := int64(binary.LittleEndian.Uint64(offset_bytes))
		indices.Add(offset)
	}

	filter := NewBloomFilter()
	_, err = file.Seek(bloom_offset, io.SeekStart)
	if err != nil {
		return nil
	}

	filter_bytes := make([]byte, Bloom_data_size)
	_, err = file.Read(filter_bytes)
	filter.SetData(filter_bytes)

	return &DiscComponent{
		File: file,
		Filename: filepath.Base(file.Name()),
		Indices: indices,
		Filter: filter,
		Count: count,
	}
}

func (d *DiscComponent) Close() error {
	return d.File.Close()
}

func (d *DiscComponent) Clear() error {
	d.Close()
	return os.Remove(d.File.Name())
}

func (d *DiscComponent) Search(key types.Key) uint32 {
	var l uint32 = 0
	var r uint32 = d.Count

	for ; l + 1 < r; {
		var m uint32 = (l + r) / 2

		_, err := d.File.Seek(d.Indices.Offsets[m], io.SeekStart)
		if err != nil {
			return 0
		}
		k, _, _, err := Decode(d.File)
		if err != nil {
			return 0
		}

		if k == key {
			return m
		} else if k < key {
			l = m
		} else {
			r = m
		}
	}

	return l
}

func (d *DiscComponent) Get(key types.Key) (types.Content, bool) {
	if !d.Filter.MayContain(key) {
		return types.Content{}, false
	}

	candidate := d.Search(key)
	_, err := d.File.Seek(d.Indices.Offsets[candidate], io.SeekStart)
	if err != nil {
		return types.Content{}, false
	}
	k, c, _, err := Decode(d.File)
	if err != nil {
		return types.Content{}, false
	}

	if k == key {
		return c, true
	}
	return types.Content{}, false
}

func (d *DiscComponent) Iterator(from types.Key, to types.Key) iterator.Iterator {
	file, err := os.Open(d.File.Name())
	if err != nil {
		return nil
	}
	return NewDiscIterator(d, file, from, to)
}

func (d *DiscComponent) Size() uint32 {
	return d.Count
}
