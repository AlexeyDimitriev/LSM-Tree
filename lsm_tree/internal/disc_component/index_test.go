package disccomponent

import (
	"testing"
	"github.com/stretchr/testify/assert"
)

func TestIndexBlock(t *testing.T) {
	indices := NewIndexBlock()
	indices.Add(int64(16))
	indices.Add(int64(4))

	assert.Contains(t, indices.Offsets, int64(16))
	assert.Contains(t, indices.Offsets, int64(4))
	assert.Equal(t, len(indices.Offsets), 2)
}