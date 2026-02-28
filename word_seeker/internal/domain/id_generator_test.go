package domain_test

import (
	"testing"
	"github.com/stretchr/testify/assert"
	"BIS/word_seeker/internal/domain"
)

func TestNewIdGenerator(t *testing.T) {
	g := domain.NewIdGenerator()

	assert.Equal(t, 0, g.NextId)
}

func TestRestoreIdGenerator(t *testing.T) {
	g := domain.RestoreIdGenerator(42)

	assert.Equal(t, 42, g.NextId)
}

func TestGetStringIdGenerator(t *testing.T) {
	g := domain.NewIdGenerator()

	assert.Equal(t, "0", g.GetIdString())
	assert.Equal(t, "1", g.GetIdString())
	assert.Equal(t, "2", g.GetIdString())
}

func TestGetIntIdGenerator(t *testing.T) {
	g := domain.NewIdGenerator()

	assert.Equal(t, 0, g.GetIdInt())
	assert.Equal(t, 1, g.GetIdInt())
	assert.Equal(t, 2, g.GetIdInt())
}
