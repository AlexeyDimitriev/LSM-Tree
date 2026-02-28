package iterator

import (
	"BIS/lsm_tree/pkg/types"
)

type Iterator interface {
	Key() types.Key
	Content() types.Content
	Valid() bool
	Next()
}
