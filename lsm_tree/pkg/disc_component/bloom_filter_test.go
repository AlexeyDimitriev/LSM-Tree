package disccomponent

import (
	"testing"
	"github.com/stretchr/testify/assert"
)

func TestBloomFilter(t *testing.T) {
	filter := NewBloomFilter()

	filter.Add("woah")
	assert.True(t, filter.MayContain("woah"))

	filter.Add("woooooah")
	assert.True(t, filter.MayContain("woooooah"))

	assert.False(t, filter.MayContain("not_woah"))
}