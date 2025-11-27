package main

import (
	"fmt"
	"foundry/bloom/pkg"
)

func main() {
	bloom := pkg.NewBloomFilter(10, 3)
	bloom.AddItem([]byte("Hello"))
	fmt.Printf("bloom.Bits(): %v\n", bloom.Bits())
	bloom.AddItem([]byte("World"))
	fmt.Printf("bloom.Bits(): %v\n", bloom.Bits())
	bloom.AddItem([]byte("This"))
	fmt.Printf("bloom.Bits(): %v\n", bloom.Bits())
	bloom.AddItem([]byte("is"))
	fmt.Printf("bloom.Bits(): %v\n", bloom.Bits())
	bloom.AddItem([]byte("test"))
	fmt.Printf("bloom.Bits(): %v\n", bloom.Bits())
}
