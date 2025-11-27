package hash

type HashType string

const (
	MurmurHashType HashType = "murmur"
)

type Hash interface {
	Compute(data []byte) uint32
}

func HashFactory(hashType HashType, seed uint32) Hash {
	switch hashType {
	case MurmurHashType:
		return NewMurmurHash(seed)
	default:
		return NewMurmurHash(seed)
	}
}
