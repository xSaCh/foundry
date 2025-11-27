package pkg

import (
	"foundry/bloom/pkg/hash"
)

type BloomFilter struct {
	HashCount uint
	Capacity  uint32

	hashes []hash.Hash
	bits   []bool
}

func NewBloomFilter(capacity uint32, hashCount uint) *BloomFilter {
	bloom := &BloomFilter{
		Capacity:  capacity,
		HashCount: hashCount,
	}
	bloom.hashes = make([]hash.Hash, hashCount)
	bloom.bits = make([]bool, capacity)
	for i := 0; i < int(hashCount); i++ {
		bloom.hashes[i] = hash.HashFactory(hash.MurmurHashType, uint32(i+69))
	}
	return bloom
}

func (b *BloomFilter) Bits() []bool {
	return b.bits
}

func (b *BloomFilter) AddItem(item []byte) {
	calculatedHashes := b.computeHashes(item)
	for _, hash := range calculatedHashes {
		b.bits[hash] = true
	}
}

func (b *BloomFilter) Exists(item []byte) bool {
	calculatedHashes := b.computeHashes(item)
	for _, hash := range calculatedHashes {
		if !b.bits[hash] {
			return false
		}
	}
	return true
}

func (b *BloomFilter) computeHashes(item []byte) []uint32 {
	result := make([]uint32, b.HashCount)
	for i, hasher := range b.hashes {
		result[i] = hasher.Compute(item) % b.Capacity
	}
	return result
}
