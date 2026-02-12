package disccomponent

import (
	"hash/fnv"
)

type BloomFilter struct {
	data []byte
}

func NewBloomFilter() *BloomFilter {
	return &BloomFilter{
		data: make([]byte, Bloom_data_size),
	}
}

func (b *BloomFilter) SetData(bytes []byte) {
	b.data = bytes
}

func hash1(s string) uint64 {
	h := fnv.New64()
	h.Write([]byte(s))
	return h.Sum64()
}

func hash2(s string) uint64 {
	h := fnv.New64a()
	h.Write([]byte(s))
	return h.Sum64()
}

func (b *BloomFilter) Add(s string) {
	h1 := hash1(s)
	h2 := hash2(s)

	for i := 0; i < Bloom_k; i++ {
		h := h1 + uint64(i) * h2
		byte_position := h % uint64(Bloom_m)

		b.data[byte_position / 8] |= 1 << (byte_position % 8)
	}
}

func (b *BloomFilter) MayContain(s string) bool {
	h1 := hash1(s)
	h2 := hash2(s)

	for i := 0; i < Bloom_k; i++ {
		h := h1 + uint64(i) * h2
		byte_position := h % uint64(Bloom_m)

		if b.data[byte_position / 8] & (1 << (byte_position % 8)) == 0 {
			return false
		}
	}

	return true
}
