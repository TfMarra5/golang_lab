// Thomas FernandesAraujo 251ADB193
// Resources used: AI (ChatGPT) conversation https://chatgpt.com/share/6b219d48-1268-83eb-be9c-02787bfb7e39; W3Schools integer types (https://www.w3schools.com/go/go_integer_data_type.php), operators (https://www.w3schools.com/go/go_operators.php), loops (https://www.w3schools.com/go/go_loops.php), conditions (https://www.w3schools.com/go/go_conditions.php), slices (https://www.w3schools.com/go/go_slices.php), modifying slices (https://www.w3schools.com/go/go_slices_modify.php), functions (https://www.w3schools.com/go/go_functions.php), strings (https://www.w3schools.com/go/go_string_data_type.php); Coddy Go course (https://coddy.tech/landing/go); A Tour of Go (https://go.dev/tour/); sync package docs (https://pkg.go.dev/sync); strconv docs (https://pkg.go.dev/strconv); errors docs (https://pkg.go.dev/errors).
package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Thomas"
	StudentSurname = "FernandesAraujo"
	StudentID      = "251ADB193"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// AI (ChatGPT): prompt "Implement ChunkCount to return max(4, ceil(sqrt(n))) without integer overflow." Link: https://chatgpt.com/share/6b219d48-1268-83eb-be9c-02787bfb7e39; References: W3Schools integer types, operators, loops, and conditions.
// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
func ChunkCount(n int) int {
	if n <= 0 {
		return 4
	}

	low, high := 1, n
	for low < high {
		mid := low + (high-low)/2
		quotient := n / mid

		if mid < quotient || (mid == quotient && n%mid != 0) {
			low = mid + 1
		} else {
			high = mid
		}
	}

	if low < 4 {
		low = 4
	}
	return low
}

// AI (ChatGPT): prompt "Implement SplitChunks to divide a slice into exactly k ordered chunks with sizes differing by at most one." Link: https://chatgpt.com/share/6b219d48-1268-83eb-be9c-02787bfb7e39; References: W3Schools slices, modifying slices, and loops.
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

// AI (ChatGPT): prompt "Implement MergeTwo to merge two sorted slices into a new sorted slice." Link: https://chatgpt.com/share/6b219d48-1268-83eb-be9c-02787bfb7e39; References: W3Schools slices, loops, and conditions.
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

// AI (ChatGPT): prompt "Implement MergeAll to merge any number of sorted chunks into one sorted slice." Link: https://chatgpt.com/share/6b219d48-1268-83eb-be9c-02787bfb7e39; References: W3Schools slices and loops.
// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	merged := []int{}

	for _, chunk := range chunks {
		merged = MergeTwo(merged, chunk)
	}

	return merged
}

// AI (ChatGPT): prompt "Implement SortChunks to run sortFn concurrently on each chunk and wait for all goroutines to finish." Link: https://chatgpt.com/share/6b219d48-1268-83eb-be9c-02787bfb7e39; References: W3Schools functions, A Tour of Go, and the sync package documentation.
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

// AI (ChatGPT): prompt "Implement ConcurrentSort using the required chunking, parallel sorting, and merging functions without modifying the input." Link: https://chatgpt.com/share/6b219d48-1268-83eb-be9c-02787bfb7e39; References: W3Schools functions and slices.
// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	chunks := SplitChunks(nums, ChunkCount(len(nums)))
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// AI (ChatGPT): prompt "Implement ParseNumbers to parse integers from text, skip blank lines, and report the line number of invalid input." Link: https://chatgpt.com/share/6b219d48-1268-83eb-be9c-02787bfb7e39; References: W3Schools strings, strconv, and errors package documentation.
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
