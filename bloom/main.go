package main

import (
	"fmt"
	"foundry/bloom/pkg"
)

func main() {
	bloom := pkg.NewBloomFilterFromErrorRate(10_00_000, 0.01)
	fmt.Printf("bloom.Capacity: %v\n", bloom.Capacity)
	fmt.Printf("bloom.Capacity: %v\n", bloom.HashCount)
	bloom.AddItem([]byte("Hello"))
	bloom.AddItem([]byte("World"))
	bloom.AddItem([]byte("This"))
	bloom.AddItem([]byte("is"))
	bloom.AddItem([]byte("test"))

	fmt.Printf("bloom.Exists([]byte(\"Hello\")): %v\n", bloom.Exists([]byte("Hello")))
	fmt.Printf("bloom.Exists([]byte(\"hello\")): %v\n", bloom.Exists([]byte("hello")))
}
