package domain_test

import (
	"testing"
	"github.com/stretchr/testify/assert"
	"BIS/word_seeker/internal/domain"
)

func TestChampionList(t *testing.T) {
	idx := domain.NewChampionList("key", 1)

	ids := []int{
		0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11,
	}
	scores := []float32{
		0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11,
	}
	idx.AddMany(ids, scores)

	content, err := idx.Serialize()
	assert.NoError(t, err)
	err = idx.Deserialize(content)
	assert.NoError(t, err)

	assert.Len(t, idx.Data, 10)
	for i := 2; i <= 11; i++ {
		assert.Contains(t, idx.Data, domain.ChampionElement{DocID: i, Score: float32(i)})
	}
	assert.Equal(t, domain.ChampionElement{DocID: 11, Score: float32(11)}, idx.Data[0])
}
