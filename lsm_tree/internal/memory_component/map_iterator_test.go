package memorycomponent

import (
	"BIS/lsm_tree/internal/types"

	"testing"
	"github.com/stretchr/testify/assert"
)

func MapComponentFixture() MapComponent {
	component := MapComponent{}
	component.Put("key1", types.Content{[]byte{'v', 'a', 'l'}, false})
	component.Put("key2", types.Content{[]byte{'v', 'a', 'l', '1'}, true})
	component.Put("key3", types.Content{[]byte{'v', 'a', 'l', '1'}, true})
	component.Put("key4", types.Content{[]byte{'o'}, false})
	return component
}

func TestMapIteratorKey(t *testing.T) {
	component := MapComponentFixture()

	it := component.Iterator("key2", "key4")
	assert.Equal(t, it.Key(), "key2")
	it.Next()
	assert.Equal(t, it.Key(), "key3")
}

func TestMapIteratorContent(t *testing.T) {
	component := MapComponentFixture()

	it := component.Iterator("key2", "key4")
	assert.Equal(t, it.Content(), types.Content{[]byte{'v', 'a', 'l', '1'}, true})
	it.Next()
	assert.Equal(t, it.Content(), types.Content{[]byte{'v', 'a', 'l', '1'}, true})
}

func TestMapIteratorValid(t *testing.T) {
	component := MapComponentFixture()

	it := component.Iterator("key2", "key2")
	assert.Equal(t, it.Valid(), false)
	
	it = component.Iterator("key2", "key3")
	assert.Equal(t, it.Valid(), true)
	it.Next()
	assert.Equal(t, it.Valid(), false)
}
