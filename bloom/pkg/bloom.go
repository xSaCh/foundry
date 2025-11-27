package pkg

import (
	"foundry/bloom/pkg/hash"

	"github.com/bits-and-blooms/bitset"
)

type BloomFilter struct {
	HashCount uint
	Capacity  uint

	hashes []hash.Hash
	bits   *bitset.BitSet
}

func NewBloomFilter(capacity uint, hashCount uint) *BloomFilter {
	bloom := &BloomFilter{
		Capacity:  capacity,
		HashCount: hashCount,
	}
	bloom.hashes = make([]hash.Hash, hashCount)
	bloom.bits = bitset.New(capacity)
	for i := 0; i < int(hashCount); i++ {
		bloom.hashes[i] = hash.HashFactory(hash.MurmurHashType, uint32(i+69))
	}
	return bloom
}

func (b *BloomFilter) Bits() *bitset.BitSet {
	return b.bits
}

func (b *BloomFilter) AddItem(item []byte) {
	calculatedHashes := b.computeHashes(item)
	for _, hash := range calculatedHashes {
		b.bits.Set(hash)
	}
}

func (b *BloomFilter) Exists(item []byte) bool {
	calculatedHashes := b.computeHashes(item)
	for _, hash := range calculatedHashes {
		if !b.bits.Test(hash) {
			return false
		}
	}
	return true
}

func (b *BloomFilter) computeHashes(item []byte) []uint {
	result := make([]uint, b.HashCount)
	for i, hasher := range b.hashes {
		result[i] = hasher.Compute(item) % b.Capacity
	}
	return result
}
