package tree

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTreePersistAndRecover(t *testing.T) {
    dir := t.TempDir()

    t1 := NewTree(dir)

    t1.Add("a", []byte("1"))
    t1.Add("b", []byte("2"))
    t1.Add("c", []byte("3"))
    t1.Delete("b")

    t1.Close()

    t2 := OpenTree(dir)

    v, ok := t2.Get("a")
    assert.True(t, ok)
    assert.Equal(t, []byte("1"), v)

    _, ok = t2.Get("b")
    assert.False(t, ok)

    v, ok = t2.Get("c")
    assert.True(t, ok)
    assert.Equal(t, []byte("3"), v)

    res := t2.GetRange("a", "z")
    assert.Len(t, res, 2)
    assert.Equal(t, []byte("1"), res["a"])
    assert.Equal(t, []byte("3"), res["c"])
}

func TestTreePersistAndRecoverStress(t *testing.T) {
	dir := t.TempDir()
    t1 := NewTree(dir)

	for ind := 0; ind < 1000; ind++ {
		t1.Add(strconv.Itoa(ind), []byte{'h', 'a', 'h', 'a'})
	}

	t1.Close()

	t2 := OpenTree(dir)
	for ind := 0; ind < 1000; ind++ {
		v, ok := t2.Get(strconv.Itoa(ind))
		assert.True(t, ok)
		assert.Equal(t, []byte{'h', 'a', 'h', 'a'}, v)

		t2.Delete(strconv.Itoa(ind))
		v, ok = t2.Get(strconv.Itoa(ind))
		assert.False(t, ok)
	}

	t2.Close()
}

func TestTreeGetRange(t *testing.T) {
	dir := t.TempDir()
    t1 := NewTree(dir)

	for ind := 0; ind < 1000; ind++ {
		t1.Add(strconv.Itoa(ind), []byte{'h', 'a', 'h', 'a'})
	}

	t1.Close()

	t2 := OpenTree(dir)

	res := t2.GetRange("", "")
	assert.Equal(t, 1000, len(res))
	for k, v := range(res) {
		k_int, err := strconv.Atoi(k)
		assert.NoError(t, err)
		assert.LessOrEqual(t, k_int, 999)
		assert.GreaterOrEqual(t, k_int, 0)
		assert.Equal(t, []byte{'h', 'a', 'h', 'a'}, v)
	}

	res = t2.GetRange("990", "999")
	assert.Equal(t, 9, len(res))
	for k, v := range(res) {
		k_int, err := strconv.Atoi(k)
		assert.NoError(t, err)
		assert.LessOrEqual(t, k_int, 998)
		assert.GreaterOrEqual(t, k_int, 990)
		assert.Equal(t, []byte{'h', 'a', 'h', 'a'}, v)
	}

	t2.Close()
}
