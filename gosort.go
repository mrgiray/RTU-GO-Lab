// Artun Giray Oztekin 251ADB223
// Resources used: ChatGPT (https://chatgpt.com/share/6b21914c-c86c-83eb-a856-0f6d3ab9d62a), W3Schools, class materials, GeeksforGeeks and help from friends

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

// class materials were used throughout the lab
// also discussed the lab with friends to better understand the logic

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "ArtunGiray"
	StudentSurname = "Oztekin"
	StudentID      = "251ADB223"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
func ChunkCount(n int) int {
	// used W3Schools and GeeksforGeeks to check examples and understand the syntax
	count := int(math.Ceil(math.Sqrt(float64(n))))

	if count < 4 {
		return 4
	}

	return count
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	// used W3Schools and GeeksforGeeks to check examples and understand the syntax
	chunks := make([][]int, k)
	size := len(nums) / k
	remainder := len(nums) % k
	start := 0

	for i := 0; i < k; i++ {
		end := start + size

		if i < remainder {
			end++
		}

		chunks[i] = nums[start:end]
		start = end
	}

	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	// used W3Schools and GeeksforGeeks to check examples and understand the syntax
	result := make([]int, 0, len(a)+len(b))
	i := 0
	j := 0

	// AI (ChatGPT): prompt "i am trying to understand merging slices in go but
	// idk why result = append(result, a[i:]) give an error?
	// how tf am i supposed to add all the remaining numbers to result?"
	// helped me debug append and understand the difference between a[i] and a[i:]

	// AI (ChatGPT): prompt "if i just use a[i] whoudnt this only add one number?"
	// explained why i need to add only one number at a time inside the loop
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}

	// chatgpt explained that ... expands the remaining slice into individual elements
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)

	return result
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	// used W3Schools and GeeksforGeeks to check examples and understand the syntax
	if len(chunks) == 0 {
		return make([]int, 0)
	}

	if len(chunks) == 1 {
		return MergeTwo(nil, chunks[0])
	}

	middle := len(chunks) / 2

	left := MergeAll(chunks[:middle])
	right := MergeAll(chunks[middle:])

	return MergeTwo(left, right)
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	// used W3Schools and GeeksforGeeks to check examples and understand the syntax

	// AI (ChatGPT): prompt "wouldnt this already sort each chunk concurrently?
	// the instructions also mention sync.WaitGrup but i dont understand why tf
	// we need that. what am i missing here?"
	// explained that starting goroutines does not wait for them to finish
	// and how WaitGroup keeps track of unfinished tasks
	var wg sync.WaitGroup

	for _, chunk := range chunks {
		wg.Add(1)

		// AI (ChatGPT): prompt "but how do i put wg.Done() inside the goroutine
		// if i am just calling go sortFn(chunk)?"
		// explained anonymous functions and how defer works
		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}

	// wait until all goroutines finish sorting
	wg.Wait()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	// used W3Schools and GeeksforGeeks to check examples and understand the syntax
	copied := make([]int, len(nums))
	copy(copied, nums)

	k := ChunkCount(len(copied))
	chunks := SplitChunks(copied, k)

	SortChunks(chunks, SortChunk)

	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	// used W3Schools and GeeksforGeeks to check examples and understand the syntax
	numbers := make([]int, 0)
	lines := strings.Split(text, "\n")

	// AI (ChatGPT): prompt "would using i+1 from the range loop work
	// even if i use continue to skip empty lines?"
	// explained that continue does not change the original line index
	// and that whitespace should be removed before checking for empty lines
	for i, line := range lines {
		line = strings.TrimSpace(line)

		if line == "" {
			continue
		}

		// AI (ChatGPT): prompt "how does error handling work in go?
		// why does strconv.Atoi return both a number and an error?
		// also what does returning nil fmt.Errorf(...) do?"
		// explained multiple return values, nil and how fmt.Errorf creates an error
		number, err := strconv.Atoi(line)

		// AI (ChatGPT): prompt "what is the difference between %q and %s
		// in fmt.Errorf? why we use %q here?"
		// explained that %q shows the string with quotes and escapes special characters
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}

		numbers = append(numbers, number)
	}

	return numbers, nil
}
