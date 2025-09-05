package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	if size <= 0 {
		err := fmt.Errorf("wrong slice size: %v", size)
		fmt.Println(err)
		return nil
	}

	randMap := make([]int, size)
	rand.NewSource(time.Now().UnixNano())

	for i := range randMap {
		randMap[i] = rand.Int()
	}
	return randMap
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		err := fmt.Errorf("slice is empty")
		fmt.Println(err)
		return 0
	}

	maxInt := data[0]

	for _, p := range data[1:] {
		if maxInt < p {
			maxInt = p
		}
	}
	return maxInt
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	sizeChunk := len(data) / CHUNKS
	res := make([]int, CHUNKS)

	var wg sync.WaitGroup

	for i := 0; i < CHUNKS; i++ {

		start := i * sizeChunk
		end := start + sizeChunk

		if i == CHUNKS-1 {
			end = len(data)
		}

		wg.Add(1)

		go func(chunk []int, i int) {
			defer wg.Done()
			maxInChunk := maximum(chunk)
			res[i] = maxInChunk
		}(data[start:end], i)
	}

	wg.Wait()

	maxInChunks := maximum(res)
	return maxInChunks
}

func main() {
	fmt.Printf("Генерируем целые числа\n\n")
	nums := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max := maximum(nums)
	elapsed := time.Since(start).Milliseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max = maxChunks(nums)
	elapsed = time.Since(start).Milliseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
