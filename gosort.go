// Artun Giray Oztekin 251ADB223
// // Resources used: ChatGPT was used in debugging and helped me when i didnt know/remember something, W3Schools, class materials, geeksforgeeks was also used along with AI. and asked friends for information and help.

package main
import (
    "math"
    "sync"
)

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
    count := int(math.Ceil(math.Sqrt(float64(n))))

    if count < 4 {
        return 4
    }

    return count
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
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
    result := make([]int, 0, len(a)+len(b))
    i := 0
    j := 0

    for i < len(a) && j < len(b) {
        if a[i] <= b[j] {
            result = append(result, a[i]) 
            i++
        } else {
            result = append(result, b[j])
            j++
        }
    }

    result = append(result, a[i:]...)
    result = append(result, b[j:]...)

    return result
}
// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
    result := make([]int, 0)

    for _, chunk := range chunks {
        result = MergeTwo(result, chunk)
    }

    return result
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
    var wg sync.WaitGroup

    for _, chunk := range chunks {
        wg.Add(1)

        go func(c []int) {
            defer wg.Done()
            sortFn(c)
        }(chunk)
    }

    wg.Wait()
}
// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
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
	// TODO
	return nil, nil
}
