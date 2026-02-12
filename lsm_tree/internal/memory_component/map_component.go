package memorycomponent

import (
	"github.com/tidwall/btree"

	"BIS/lsm_tree/internal/types"
	"BIS/lsm_tree/internal/iterator"
)

type MapComponent struct {
	Data btree.Map[types.Key, types.Content]
}

func NewMapComponent() *MapComponent {
	return &MapComponent{}
}

func (m *MapComponent) Put(key types.Key, content types.Content) {
	m.Data.Set(key, content)
}

func (m *MapComponent) Get(key types.Key) (types.Content, bool) {
	res, ok := m.Data.Get(key)
	return res, ok
}

func (m *MapComponent) Delete(key types.Key) {
	res, ok := m.Get(key)
	c := types.Content{Tombstone: true}
	if ok {
		c.Data = res.Data
	}

	m.Put(key, c)
}

func (m *MapComponent) Iterator(from types.Key, to types.Key) iterator.Iterator {
	keys := make([]types.Key, 0)
	data := make(map[types.Key]types.Content)

	m.Data.Ascend(
		from,
		func(k types.Key, c types.Content) bool {
			if to != "" && to <= k {
				return false
			}

			keys = append(keys, k)
			data[k] = c
			return true
		},
	)

	return &mapIterator {
		Keys: keys,
		Data: data,
		Ind: 0,
	}
}

func (m *MapComponent) Size() int {
	return m.Data.Len()
}
