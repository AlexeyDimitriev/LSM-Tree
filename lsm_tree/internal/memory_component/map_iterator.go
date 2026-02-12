package memorycomponent

import (
	"BIS/lsm_tree/internal/types"
)

type mapIterator struct {
	Keys []types.Key
	Data map[types.Key]types.Content
	Ind int
}

func (m *mapIterator) Key() types.Key {
	return m.Keys[m.Ind]
}

func (m *mapIterator) Content() types.Content {
	return m.Data[m.Keys[m.Ind]]
}

func (m *mapIterator) Valid() bool {
	return m.Ind >= 0 && m.Ind < len(m.Keys)
}

func (m *mapIterator) Next() {
	m.Ind++;
}
