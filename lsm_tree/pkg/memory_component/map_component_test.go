package memorycomponent

import (
	"BIS/lsm_tree/pkg/types"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPutGetMapComponent(t *testing.T) {
	component := MapComponent{}

	component.Put("key1", types.Content{[]byte{'v', 'a', 'l'}, false})
	component.Put("key2", types.Content{[]byte{'v', 'a', 'l', '1'}, true})

	res, ok := component.Get("key1")
	assert.Equal(
		t,
		res,
		types.Content{[]byte{'v', 'a', 'l'}, false},
	)
	assert.Equal(
		t,
		ok,
		true,
	)

	res, ok = component.Get("key2")
	assert.Equal(
		t,
		res,
		types.Content{[]byte{'v', 'a', 'l', '1'}, true},
	)
	assert.Equal(
		t,
		ok,
		true,
	)

	_, ok = component.Get("key3")
	assert.Equal(
		t,
		ok,
		false,
	)

	component.Put("key1", types.Content{[]byte{'v', 'a', 'l'}, true})
	res, ok = component.Get("key1")
	assert.Equal(
		t,
		res,
		types.Content{[]byte{'v', 'a', 'l'}, true},
	)
	assert.Equal(
		t,
		ok,
		true,
	)
}

func TestDeleteFromMapComponent(t *testing.T) {
	component := MapComponent{}

	component.Put("key1", types.Content{[]byte{'v', 'a', 'l'}, false})
	component.Put("key2", types.Content{[]byte{'v', 'a', 'l', '1'}, true})

	res, ok := component.Get("key1")
	assert.Equal(
		t,
		res,
		types.Content{[]byte{'v', 'a', 'l'}, false},
	)
	assert.Equal(
		t,
		ok,
		true,
	)

	res, ok = component.Get("key2")
	assert.Equal(
		t,
		res,
		types.Content{[]byte{'v', 'a', 'l', '1'}, true},
	)
	assert.Equal(
		t,
		ok,
		true,
	)

	component.Delete("key1")
	component.Delete("key2")
	res, ok = component.Get("key1")
	assert.Equal(
		t,
		res,
		types.Content{[]byte{'v', 'a', 'l'}, true},
	)
	assert.Equal(
		t,
		ok,
		true,
	)
	res, ok = component.Get("key2")
	assert.Equal(
		t,
		res,
		types.Content{[]byte{'v', 'a', 'l', '1'}, true},
	)
	assert.Equal(
		t,
		ok,
		true,
	)
}

func TestSizeMapComponent(t *testing.T) {
	component := MapComponent{}

	component.Put("key1", types.Content{[]byte{'v', 'a', 'l'}, false})
	assert.Equal(t, component.Size(), 1)

	component.Put("key2", types.Content{[]byte{'v', 'a', 'l'}, false})
	assert.Equal(t, component.Size(), 2)

	component.Delete("key2")
	assert.Equal(t, component.Size(), 2)
}

func TestIteratorMapComponent(t *testing.T) {
	component := MapComponent{}

	component.Put("key1", types.Content{[]byte{'v', 'a', 'l'}, false})
	component.Put("key2", types.Content{[]byte{'v', 'a', 'l'}, false})
	component.Put("key3", types.Content{[]byte{'v', 'a', 'l'}, false})

	it := component.Iterator("key1", "key3")
	assert.Equal(t, it.Valid(), true)
	assert.Equal(t, it.Key(), "key1")
	assert.Equal(t, it.Content(), types.Content{[]byte{'v', 'a', 'l'}, false})
	it.Next()
	assert.Equal(t, it.Key(), "key2")
	assert.Equal(t, it.Content(), types.Content{[]byte{'v', 'a', 'l'}, false})

	it.Next()
	assert.Equal(t, it.Valid(), false)
}
