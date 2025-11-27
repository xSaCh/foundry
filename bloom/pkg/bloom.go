package pkg

import (
	"foundry/bloom/pkg/hash"
	"math"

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

func NewBloomFilterFromErrorRate(capacity uint, errorRate float64) *BloomFilter {
	lnError := math.Log(errorRate)
	//optimal number of hash functions =  ceil(-ln(error_rate) / ln(2))
	optimalFunctions := math.Ceil(-lnError / math.Ln2)
	//number of bits in the filter = capacity * -ln(error_rate) / ln(2)^2.
	numBits := float64(capacity) * -lnError / (math.Ln2 * math.Ln2)
	return NewBloomFilter(uint(numBits), uint(optimalFunctions))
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
