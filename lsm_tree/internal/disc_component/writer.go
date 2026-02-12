package disccomponent

import (
	"os"
	"encoding/binary"

	"BIS/lsm_tree/internal/types"
	"BIS/lsm_tree/internal/iterator"
	"BIS/lsm_tree/internal/memory_component"
)

type Writer struct {
	Path string
}

func NewWriter(path string) *Writer {
	return &Writer{
		Path: path,
	}
}

func (w *Writer) MergeDiscComponents(components []*DiscComponent, new_level bool) {
	file, err := os.Create(w.Path)
	if err != nil {
		return
	}

	count := uint32(0)
	cur_offset := int64(0)
	indices := NewIndexBlock()
	filter := NewBloomFilter()

	its := make([]iterator.Iterator, 0)
	for ind := 0; ind < len(components); ind++ {
		its = append(its, components[ind].Iterator("", ""))
	}

	last_key := types.Key("")
	check_last_key := false
	for ; ; {
		cur_ind := -1
		for ind := 0; ind < len(its); ind++ {
			it := its[ind]

			if it.Valid() && (cur_ind == -1 || its[cur_ind].Key() >= it.Key()) {
				cur_ind = ind;
			}
		}
		if cur_ind == -1 {
			break
		}

		if !check_last_key || its[cur_ind].Key() != last_key {
			if !new_level || !its[cur_ind].Content().Tombstone {
				written, err := Encode(file, its[cur_ind].Key(), its[cur_ind].Content())
				if err != nil {
					return
				}
				indices.Add(cur_offset)
				filter.Add(its[cur_ind].Key())
				count++;
				cur_offset += written
			}
			last_key = its[cur_ind].Key()
		}

		its[cur_ind].Next()
		check_last_key = true
	}

	index_block_offset := cur_offset
	for ind := uint32(0); ind < count; ind++ {
		err = binary.Write(file, binary.LittleEndian, indices.Offsets[ind])
		if err != nil {
			return
		}
		cur_offset += 8
	}

	bloom_data_offset := cur_offset
	err = binary.Write(file, binary.LittleEndian, filter.data)
	if err != nil {
		return
	}
	cur_offset += Bloom_data_size

	err = binary.Write(file, binary.LittleEndian, index_block_offset)
	if err != nil {
		return
	}
	err = binary.Write(file, binary.LittleEndian, bloom_data_offset)
	if err != nil {
		return
	}
	err = binary.Write(file, binary.LittleEndian, count)
	if err != nil {
		return
	}
}

func (w *Writer) MoveToDisc(component memorycomponent.MemoryComponent, new_level bool) {
	file, err := os.Create(w.Path)
	if err != nil {
		return
	}

	count := uint32(0)
	cur_offset := int64(0)
	indices := NewIndexBlock()
	filter := NewBloomFilter()

	it := component.Iterator("", "")
	for ; it.Valid(); {
		key := it.Key()
		content := it.Content()

		if !new_level || !content.Tombstone {
			written, err := Encode(file, key, content)
			if err != nil {
				return
			}
			indices.Add(cur_offset)
			filter.Add(key)
			count++;
			cur_offset += written
		}
		it.Next()
	}

	index_block_offset := cur_offset
	for ind := uint32(0); ind < count; ind++ {
		err = binary.Write(file, binary.LittleEndian, indices.Offsets[ind])
		if err != nil {
			return
		}
		cur_offset += 8
	}

	bloom_data_offset := cur_offset
	err = binary.Write(file, binary.LittleEndian, filter.data)
	if err != nil {
		return
	}
	cur_offset += Bloom_data_size

	err = binary.Write(file, binary.LittleEndian, index_block_offset)
	if err != nil {
		return
	}
	err = binary.Write(file, binary.LittleEndian, bloom_data_offset)
	if err != nil {
		return
	}
	err = binary.Write(file, binary.LittleEndian, count)
	if err != nil {
		return
	}
}
