package memorycomponent

import (
	"BIS/lsm_tree/internal/types"
	"BIS/lsm_tree/internal/iterator"
)

type MemoryComponent interface {
	Put(types.Key, types.Content)
	Get(types.Key) (types.Content, bool)
	Delete(types.Key)
	Iterator(from types.Key, to types.Key) iterator.Iterator
	Size() int
}
