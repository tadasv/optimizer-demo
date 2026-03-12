package main

import (
	"fmt"
	"testing"
)

func BenchmarkSort(b *testing.B) {
	input := make([]string, 1000)
	for i := 0; i < 1000; i++ {
		input[i] = fmt.Sprintf("word%d", (i*7+13)%1000) // Simple deterministic pseudo-randomness
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		data := make([]string, len(input))
		copy(data, input)
		Sort(data)
	}
}
