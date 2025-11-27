package hash

import (
	"github.com/spaolacci/murmur3"
)

type MurmurHash struct {
	seed uint32
}

func NewMurmurHash(seed uint32) *MurmurHash {
	return &MurmurHash{seed: seed}
}
func (m *MurmurHash) Compute(data []byte) uint {
	hasher := murmur3.New32WithSeed(m.seed)
	hasher.Write(data)
	return uint(hasher.Sum32())
}
