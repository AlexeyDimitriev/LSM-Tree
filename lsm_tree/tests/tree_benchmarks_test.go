package tests

import (
	"strconv"
	"testing"
    "math/rand"

	"BIS/lsm_tree/internal/tree"
)

func BenchmarkTreeAdd(b *testing.B) {
    dir := "./bench_tree"
    tree := tree.NewTree(dir)

    keys := make([]string, b.N)
    for ind := 0; ind < b.N; ind++ {
        keys[ind] = strconv.Itoa(ind)
    }

    b.ResetTimer()

    for ind := 0; ind < b.N; ind++ {
        tree.Add(keys[ind], []byte{'h', 'a', 'h', 'a'})
    }
}

func BenchmarkTreeGet(b *testing.B) {
    dir := "./bench_tree"
    tree := tree.NewTree(dir)

    keys := make([]string, b.N)
    for ind := 0; ind < b.N; ind++ {
        keys[ind] = strconv.Itoa(ind)
        tree.Add(keys[ind], []byte{'h', 'a', 'h', 'a'})
    }

    b.ResetTimer()

    for ind := 0; ind < b.N; ind++ {
        tree.Get(keys[ind])
    }
}

func BenchmarkTreeGetRange(b *testing.B) {
    dir := "./bench_tree"
    tree := tree.NewTree(dir)
    froms := make([]string, 0)
    tos := make([]string, 0)
    keys := make([]string, b.N)
    for ind := 0; ind < b.N; ind++ {
        keys[ind] = strconv.Itoa(ind)
        tree.Add(keys[ind], []byte{'h', 'a', 'h', 'a'})

        from := strconv.Itoa(rand.Intn(b.N))
        to := strconv.Itoa(rand.Intn(b.N))
        if to < from {
            from, to = to, from
        } else if from == to {
            from = ""
        }

        froms = append(froms, from)
        tos = append(tos, to)
    }

    b.ResetTimer()

    for ind := 0; ind < b.N; ind++ {       
        tree.GetRange(froms[ind], tos[ind])
    }
}
