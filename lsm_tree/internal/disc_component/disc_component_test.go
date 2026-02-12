package disccomponent

import (
	"testing"
	"path/filepath"
	"github.com/stretchr/testify/assert"

	"BIS/lsm_tree/internal/types"
	"BIS/lsm_tree/internal/memory_component"
)

func TestOpenDiscComponent(t *testing.T) {
	dir := t.TempDir()
    path := filepath.Join(dir, "sstable.dat")

    mem := memorycomponent.NewMapComponent()
    mem.Put("a", types.Content{Data: []byte{'1'}})
    mem.Put("b", types.Content{Data: []byte{'2'}})
    mem.Put("c", types.Content{Data: []byte{'3'}})

    w := NewWriter(path)
    w.MoveToDisc(mem, false)

    dc := OpenDiscComponent(path)
    assert.NotNil(t, dc)

	dc.Close()
}

func TestGetDiscComponent(t *testing.T) {
	dir := t.TempDir()
    path := filepath.Join(dir, "sstable.dat")

    mem := memorycomponent.NewMapComponent()
    mem.Put("a", types.Content{Data: []byte{'1'}})
    mem.Put("b", types.Content{Data: []byte{'2'}})
    mem.Put("c", types.Content{Data: []byte{'3'}})

    w := NewWriter(path)
    w.MoveToDisc(mem, false)

    dc := OpenDiscComponent(path)
    assert.NotNil(t, dc)

	v, ok := dc.Get("a")
    assert.True(t, ok)
    assert.Equal(t, []byte{'1'}, v.Data)

    v, ok = dc.Get("b")
    assert.True(t, ok)
    assert.Equal(t, []byte{'2'}, v.Data)

    v, ok = dc.Get("c")
    assert.True(t, ok)
    assert.Equal(t, []byte{'3'}, v.Data)

    _, ok = dc.Get("missing")
    assert.False(t, ok)

	dc.Close()
}

func TestIteratorDiscComponent(t *testing.T) {
	dir := t.TempDir()
    path := filepath.Join(dir, "sstable.dat")

    mem := memorycomponent.NewMapComponent()
    mem.Put("a", types.Content{Data: []byte{'1'}})
    mem.Put("b", types.Content{Data: []byte{'2'}})
    mem.Put("c", types.Content{Data: []byte{'3'}})

    w := NewWriter(path)
    w.MoveToDisc(mem, false)

    dc := OpenDiscComponent(path)
    assert.NotNil(t, dc)

	it := dc.Iterator("a", "c")
	assert.True(t, it.Valid())
	assert.Equal(t, it.Key(), "a")
	assert.Equal(t, it.Content().Data, []byte{'1'})
	it.Next()
	assert.True(t, it.Valid())
	assert.Equal(t, it.Key(), "b")
	assert.Equal(t, it.Content().Data, []byte{'2'})
	it.Next()
	assert.False(t, it.Valid())

	dc.Close()
}

func TestSizeDiscComponent(t *testing.T) {
	dir := t.TempDir()
    path := filepath.Join(dir, "sstable.dat")

    mem := memorycomponent.NewMapComponent()
    mem.Put("a", types.Content{Data: []byte{'1'}})
    mem.Put("b", types.Content{Data: []byte{'2'}})
    mem.Put("c", types.Content{Data: []byte{'3'}})

    w := NewWriter(path)
    w.MoveToDisc(mem, false)

    dc := OpenDiscComponent(path)
    assert.NotNil(t, dc)
	assert.Equal(t, uint32(3), dc.Size())

	dc.Close()
}
