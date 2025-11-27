package pkg_test

import (
	"foundry/bloom/pkg"
	"testing"
)

func TestBloomFilter(t *testing.T) {
	capacity := uint(10)
	hashCount := uint(3)
	bloom := pkg.NewBloomFilter(capacity, hashCount)

	// Test adding and checking items
	item := []byte("test")
	bloom.AddItem(item)
	if !bloom.Exists(item) {
		t.Errorf("Expected item to exist in Bloom Filter, but it does not")
	}

	// Test non-existent item
	nonExistentItem := []byte("not_in_filter")
	if bloom.Exists(nonExistentItem) {
		t.Errorf("Expected item to not exist in Bloom Filter, but it does")
	}

	// Test false positives (expected behavior)
	// Note: This is probabilistic and may not always trigger
	falsePositiveItem := []byte("false_positive")
	bloom.AddItem(falsePositiveItem)
	if !bloom.Exists(falsePositiveItem) {
		t.Errorf("Expected false positive item to exist in Bloom Filter, but it does not")
	}
}

func BenchmarkBloomFilterAdd(b *testing.B) {
	capacity := uint(1000000)
	hashCount := uint(5)
	bloom := pkg.NewBloomFilter(capacity, hashCount)

	item := []byte("benchmark_item")

	// Reset the timer to exclude setup time

	for b.Loop() {
		bloom.AddItem(item)
	}
}

func BenchmarkBloomFilterExists(b *testing.B) {
	capacity := uint(1000000)
	hashCount := uint(5)
	bloom := pkg.NewBloomFilter(capacity, hashCount)

	item := []byte("benchmark_item")
	bloom.AddItem(item)

	// Reset the timer to exclude setup time

	for b.Loop() {
		bloom.Exists(item)
	}
}
