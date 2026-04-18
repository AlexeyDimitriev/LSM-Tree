package infrastructure_test

import (
	"BIS/word_seeker/internal/domain"
	"BIS/word_seeker/internal/infrastructure"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestChampionStorage(t *testing.T) {
	dir := t.TempDir()

	s := infrastructure.NewChampionStorage(dir)
	idx1 := domain.NewChampionList("hehe", 1)
	ids := []int{
		0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11,
	}
	scores := []float32{
		0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11,
	}
	idx1.AddMany(ids, scores)

	idx2 := domain.NewChampionList("not hehe", 2)
	ids = []int{
		10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21,
	}
	scores = []float32{
		10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21,
	}
	idx2.AddMany(ids, scores)

	s.Put(
		"hehe",
		1,
		idx1,
	)
	s.Put(
		"not hehe",
		2,
		idx2,
	)

	s.Close()
	restored := infrastructure.OpenChampionStorage(dir)

	idx1 = domain.NewChampionList("hehe", 1)
	ids = []int{
		2, 3, 4, 5, 6, 7, 8, 9, 10, 11,
	}
	scores = []float32{
		2, 3, 4, 5, 6, 7, 8, 9, 10, 11,
	}
	idx1.AddMany(ids, scores)
	assert.Equal(t, *idx1, *restored.Get("hehe", 1))
	assert.Equal(t, *idx2, *restored.Get("not hehe", 2))

	assert.Nil(t, restored.Get("not found", 0))
}
