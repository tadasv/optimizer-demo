package main

import (
	"fmt"
	"reflect"
	"testing"
)

func TestSort(t *testing.T) {
	tests := []struct {
		name     string
		input    []string
		expected []string
	}{
		{
			name:     "empty slice",
			input:    []string{},
			expected: []string{},
		},
		{
			name:     "single element",
			input:    []string{"apple"},
			expected: []string{"apple"},
		},
		{
			name:     "already sorted",
			input:    []string{"apple", "banana", "cherry"},
			expected: []string{"apple", "banana", "cherry"},
		},
		{
			name:     "reverse sorted",
			input:    []string{"cherry", "banana", "apple"},
			expected: []string{"apple", "banana", "cherry"},
		},
		{
			name:     "unsorted",
			input:    []string{"banana", "cherry", "apple", "date"},
			expected: []string{"apple", "banana", "cherry", "date"},
		},
		{
			name:     "duplicate elements",
			input:    []string{"banana", "apple", "banana", "cherry"},
			expected: []string{"apple", "banana", "banana", "cherry"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// We need to copy the input because Sort modifies it in-place
			inputCopy := make([]string, len(tt.input))
			copy(inputCopy, tt.input)
			actual := Sort(inputCopy)
			if !reflect.DeepEqual(actual, tt.expected) {
				t.Errorf("Sort(%v) = %v; want %v", tt.input, actual, tt.expected)
			}
		})
	}
}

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
