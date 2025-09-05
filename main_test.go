package main

import (
	"testing"

	"github.com/magiconair/properties/assert"
)

// Тестируем функцию генерации данных
func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
	}{
		{"zero", 0},
		{"one", 1},
		{"small", 52},
		{"big", 1337},
	}
	for _, nn := range tests {
		t.Run(nn.name, func(t *testing.T) {
			result := generateRandomElements(nn.size)
			assert.Equal(t, nn.size, len(result), "wrong slice size")
		})
	}
}

// Тестируем функцию нахождения максимума
func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"maxPositive", []int{1, 3, 2, 10, 5}, 10},
		{"allEqual", []int{7, 7, 7}, 7},
		{"oneElement", []int{42}, 42},
		{"emptySlice", []int{}, 0},
	}
	for _, nn := range tests {
		t.Run(nn.name, func(t *testing.T) {
			got := maximum(nn.data)
			assert.Equal(t, nn.want, got, "maximum() result mismatch")
		})
	}
}
