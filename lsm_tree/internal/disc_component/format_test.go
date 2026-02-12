package disccomponent

import (
	"bytes"
	"testing"
	"github.com/stretchr/testify/assert"

	"BIS/lsm_tree/internal/types"
)

func TestEncodeDecode(t *testing.T) {
	buf := bytes.Buffer{}

	key := types.Key("key")
	content := types.Content{
		Data: types.Value("value"),
		Tombstone: true,
	}

	_, err := Encode(&buf, key, content)
	assert.Nil(t, err)

	key, content, _, err = Decode(&buf)
	assert.Nil(t, err)
	assert.Equal(t, key, "key")
	assert.Equal(t, content,
		types.Content{
			Data: types.Value("value"),
			Tombstone: true,
		},
	)
}