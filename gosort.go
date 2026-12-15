// Thomas FernandesAraujo 251ADB193
// Resources used: ChatGPT (https://chatgpt.com/share/6b219d48-1268-83eb-be9c-02787bfb7e39), W3Schools (https://www.w3schools.com/go/), Coddy (https://coddy.tech/landing/go), A Tour of Go (https://go.dev/tour/), Go documentation (sync, strconv).

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

const (
	StudentName    = "Thomas"
	StudentSurname = "FernandesAraujo"
	StudentID      = "251ADB193"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// AI (ChatGPT): prompt "escreva como base, o chunkcount deve devolver max(4, ceil(sqrt(n))) sem overflow de inteiros."
// I used ChatGPT's implementation as a "starting point" and rewrote the function using the suggested integer division approach.
// Integer division and operators: https://www.w3schools.com/go/go_operators.php
// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
func ChunkCount(n int) int {
	if n <= 16 {
		return 4
	}

	chunks := 4

	// find the smallest int >= 4 whose square is at least n.
	for chunks <= (n-1)/chunks {
		chunks++
	}

	return chunks
}

// I wrote the function, distributing the remainder among the first chunks.
// Copying and modifying slices: https://www.w3schools.com/go/go_slices_modify.php
// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	if k <= 0 {
		return nil
	}

	chunks := make([][]int, k)
	baseSize := len(nums) / k
	extra := len(nums) % k
	start := 0

	for i := 0; i < k; i++ {
		size := baseSize
		if i < extra {
			size++
		}

		chunks[i] = make([]int, size)
		copy(chunks[i], nums[start:start+size])
		start += size
	}

	return chunks
}

// AI (ChatGPT): prompt "altere MergeTwo para unir dois slices ordenados e produzir um novo slice ordenadom, escreva isso sem dar a resposta completa ou com tudo solucionado."
// I used the two-index approach from GPT code and rewrote the merging logic following that example, used W3 as well to check some concepts and doubts I had.
// Slices and append: https://www.w3schools.com/go/go_slices.php
// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	merged := make([]int, 0, len(a)+len(b))
	i, j := 0, 0

	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			merged = append(merged, a[i])
			i++
		} else {
			merged = append(merged, b[j])
			j++
		}
	}

	merged = append(merged, a[i:]...)
	merged = append(merged, b[j:]...)

	return merged
}

// AI (ChatGPT): prompt "crie mergeall de base para juntar qualquer quantidade de chunks ordenados em um unico slice ordenado."
// Used GPT example as a base, which repeated calls to MergeTwo inside a range loop.
// Range loop: https://www.w3schools.com/go/go_loops.php
// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	merged := []int{}

	for _, chunk := range chunks {
		merged = MergeTwo(merged, chunk)
	}

	return merged
}

// I wrote the function after consulting the Go documentation.
// Goroutines: https://go.dev/tour/
// WaitGroup: https://pkg.go.dev/sync
// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup

	for _, chunk := range chunks {
		wg.Add(1)

		go func(chunk []int) {
			defer wg.Done()
			sortFn(chunk)
		}(chunk)
	}

	wg.Wait()
}

// AI (ChatGPT): prompt "agora implemente concurrentsort utilizando as funções exigidas de divisão, ordenaçao paralela e junçao, sem modificar a entrada original, faça como código-base."
// I made the sequence of calls to the previously implemented functions, used a base code made by GPT as well.
// Function calls: https://www.w3schools.com/go/go_functions.php
// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	chunks := SplitChunks(nums, ChunkCount(len(nums)))
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// I wrote the parser using strconv as a reference for integer conversion and line-number error handling.
// String to integer conversion: https://pkg.go.dev/strconv
// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	lines := strings.Split(text, "\n")
	numbers := make([]int, 0)

	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		number, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("invalid integer on line %d: %w", i+1, err)
		}

		numbers = append(numbers, number)
	}

	return numbers, nil
}
