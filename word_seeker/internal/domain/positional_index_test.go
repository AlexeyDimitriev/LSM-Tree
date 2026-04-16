package domain_test

import (
	"testing"
	"github.com/stretchr/testify/assert"
	"BIS/word_seeker/internal/domain"
)

func TestPositionalIndex(t *testing.T) {
	idx := domain.NewPositionalIndex("key")

	idx.Add(0, 0)
	idx.Add(0, 2)
	idx.Add(1, 46)

	content, err := idx.Serialize()
	assert.NoError(t, err)
	err = idx.Deserialize(content)
	assert.NoError(t, err)

	assert.Len(t, idx.Data[0], 2)
	assert.True(t, idx.Data[0][0])
	assert.True(t, idx.Data[0][2])

	assert.Len(t, idx.Data[1], 1)
	assert.True(t, idx.Data[1][46])
}
