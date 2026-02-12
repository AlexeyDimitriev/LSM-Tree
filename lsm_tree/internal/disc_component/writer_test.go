package disccomponent

import (
	"testing"
	"path/filepath"
	"github.com/stretchr/testify/assert"

	"BIS/lsm_tree/internal/types"
	"BIS/lsm_tree/internal/memory_component"
)

func TestMoveToDisc(t *testing.T) {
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

func TestMoveToDiscNewLevel(t *testing.T) {
    dir := t.TempDir()
    path := filepath.Join(dir, "sstable.dat")

    mem := memorycomponent.NewMapComponent()
    mem.Put("a", types.Content{Data: []byte{'1'}, Tombstone: true})
    mem.Put("b", types.Content{Data: []byte{'2'}})
    mem.Put("c", types.Content{Data: []byte{'3'}, Tombstone: true})

    w := NewWriter(path)
    w.MoveToDisc(mem, true)

    dc := OpenDiscComponent(path)
    assert.NotNil(t, dc)

    v, ok := dc.Get("a")
    assert.False(t, ok)

    v, ok = dc.Get("b")
    assert.True(t, ok)
    assert.Equal(t, []byte{'2'}, v.Data)

    v, ok = dc.Get("c")
    assert.False(t, ok)

    _, ok = dc.Get("missing")
    assert.False(t, ok)

	dc.Close()
}

func TestMergeDiscComponents(t *testing.T) {
	dir := t.TempDir()

    path1 := filepath.Join(dir, "sstable1.dat")
    mem := memorycomponent.NewMapComponent()
    mem.Put("a", types.Content{Data: []byte{'1'}})
    mem.Put("b", types.Content{Data: []byte{'2'}})
    mem.Put("c", types.Content{Data: []byte{'3'}})
    w1 := NewWriter(path1)
    w1.MoveToDisc(mem, false)

	path2 := filepath.Join(dir, "sstable2.dat")
    mem = memorycomponent.NewMapComponent()
    mem.Put("a", types.Content{Data: []byte{'4'}})
    mem.Put("c", types.Content{Data: []byte{'5'}})
    w2 := NewWriter(path2)
    w2.MoveToDisc(mem, false)

    dc1 := OpenDiscComponent(path1)
    assert.NotNil(t, dc1)
	dc2 := OpenDiscComponent(path2)
    assert.NotNil(t, dc2)

	path3 := filepath.Join(dir, "sstable3.dat")
	w3 := NewWriter(path3)
	w3.MergeDiscComponents([]*DiscComponent{dc1, dc2}, false)

	dc3 := OpenDiscComponent(path3)

    v, ok := dc3.Get("a")
    assert.True(t, ok)
    assert.Equal(t, []byte{'4'}, v.Data)

	v, ok = dc3.Get("b")
    assert.True(t, ok)
    assert.Equal(t, []byte{'2'}, v.Data)

	v, ok = dc3.Get("c")
    assert.True(t, ok)
    assert.Equal(t, []byte{'5'}, v.Data)

    _, ok = dc3.Get("missing")
    assert.False(t, ok)

	dc1.Close()
	dc2.Close()
	dc3.Close()
}

func TestMergeDiscComponentsNewLevel(t *testing.T) {
	dir := t.TempDir()

    path1 := filepath.Join(dir, "sstable1.dat")
    mem := memorycomponent.NewMapComponent()
    mem.Put("a", types.Content{Data: []byte{'1'}})
    mem.Put("b", types.Content{Data: []byte{'2'}, Tombstone: true})
    mem.Put("c", types.Content{Data: []byte{'3'}})
    w1 := NewWriter(path1)
    w1.MoveToDisc(mem, false)

	path2 := filepath.Join(dir, "sstable2.dat")
    mem = memorycomponent.NewMapComponent()
    mem.Put("a", types.Content{Data: []byte{'4'}, Tombstone: true})
    mem.Put("c", types.Content{Data: []byte{'5'}})
    w2 := NewWriter(path2)
    w2.MoveToDisc(mem, false)

    dc1 := OpenDiscComponent(path1)
    assert.NotNil(t, dc1)
	dc2 := OpenDiscComponent(path2)
    assert.NotNil(t, dc2)

	path3 := filepath.Join(dir, "sstable3.dat")
	w3 := NewWriter(path3)
	w3.MergeDiscComponents([]*DiscComponent{dc1, dc2}, true)

	dc3 := OpenDiscComponent(path3)

    _, ok := dc3.Get("a")
    assert.False(t, ok)

	_, ok = dc3.Get("b")
    assert.False(t, ok)

	v, ok := dc3.Get("c")
    assert.True(t, ok)
    assert.Equal(t, []byte{'5'}, v.Data)

    _, ok = dc3.Get("missing")
    assert.False(t, ok)

	dc1.Close()
	dc2.Close()
	dc3.Close()
}
