// Mehmet Arslan Vatan 251AIB047
// Resources used: Claude (Anthropic) via Claude Code, conversation link: <PASTE LINK HERE>; A Tour of Go (go.dev/tour); assignment text section 6 (sync.WaitGroup, strings/strconv hints)

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "MehmetArslan"
	StudentSurname = "Vatan"
	StudentID      = "251AIB047"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
//
// AI (Claude, via Claude Code): prompt "tasklari incele ve go dilinde ona gore yap. Hedef puan fullemek olucak claude code uzerinden tasklarin gereksinimlerini karsila" Link: see line 2
// Claude wrote this function. Idea: find the smallest k with k*k >= n using only integers, so there
// are no float rounding mistakes (math.Sqrt can be slightly off for big n).
func ChunkCount(n int) int {
	k := 0
	for k*k < n {
		k++
	}
	if k < 4 {
		k = 4
	}
	return k
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
//
// AI (Claude, via Claude Code): prompt "tasklari incele ve go dilinde ona gore yap. Hedef puan fullemek olucak claude code uzerinden tasklarin gereksinimlerini karsila" Link: see line 2
// Claude wrote this function. Idea: base size = len/k, and the first len%k chunks get one extra element.
// The chunks are sub-slices of nums (they share memory), so ConcurrentSort
// copies nums first. The third index (start:end:end) limits each chunk's
// capacity, so an append to one chunk can never overwrite the next one.
func SplitChunks(nums []int, k int) [][]int {
	chunks := make([][]int, k)
	base := len(nums) / k
	extra := len(nums) % k
	start := 0
	for i := 0; i < k; i++ {
		size := base
		if i < extra {
			size++
		}
		end := start + size
		chunks[i] = nums[start:end:end]
		start = end
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
//
// AI (Claude, via Claude Code): prompt "tasklari incele ve go dilinde ona gore yap. Hedef puan fullemek olucak claude code uzerinden tasklarin gereksinimlerini karsila" Link: see line 2
// Claude wrote this function. Idea: i walks a, j walks b; always take the smaller front element,
// then copy whatever is left. a and b are only read, never changed.
func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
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
//
// AI (Claude, via Claude Code): prompt "tasklari incele ve go dilinde ona gore yap. Hedef puan fullemek olucak claude code uzerinden tasklarin gereksinimlerini karsila" Link: see line 2
// Claude wrote this function. Idea: merge in rounds, pairing neighbours (0+1, 2+3, ...), like a
// tournament. Each round halves the number of slices, so every number is
// copied only about log2(k) times (faster than merging one by one).
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return nil
	}
	current := chunks
	for len(current) > 1 {
		next := make([][]int, 0, (len(current)+1)/2)
		for i := 0; i < len(current); i += 2 {
			if i+1 < len(current) {
				next = append(next, MergeTwo(current[i], current[i+1]))
			} else {
				next = append(next, current[i]) // odd one out waits for the next round
			}
		}
		current = next
	}
	// MergeTwo with an empty slice returns a new copy, so the result never
	// shares memory with the input chunks.
	return MergeTwo(current[0], nil)
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
//
// AI (Claude, via Claude Code): prompt "tasklari incele ve go dilinde ona gore yap. Hedef puan fullemek olucak claude code uzerinden tasklarin gereksinimlerini karsila" Link: see line 2
// Claude wrote this function. Idea: sync.WaitGroup from the assignment, section 6. Each goroutine
// gets its own chunk as a parameter and only touches that chunk, so no two
// goroutines write to the same memory (no data race).
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1) // add BEFORE starting the goroutine
		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}
	wg.Wait() // blocks until every goroutine has called Done
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
//
// AI (Claude, via Claude Code): prompt "tasklari incele ve go dilinde ona gore yap. Hedef puan fullemek olucak claude code uzerinden tasklarin gereksinimlerini karsila" Link: see line 2
// Claude wrote this function. Idea: copy nums first, because the chunks are sub-slices; sorting them
// in place would otherwise sort the caller's slice too.
func ConcurrentSort(nums []int) []int {
	work := make([]int, len(nums))
	copy(work, nums)

	k := ChunkCount(len(work))
	chunks := SplitChunks(work, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
//
// AI (Claude, via Claude Code): prompt "tasklari incele ve go dilinde ona gore yap. Hedef puan fullemek olucak claude code uzerinden tasklarin gereksinimlerini karsila" Link: see line 2
// Claude wrote this function. Idea: strings.Split / strings.TrimSpace / strconv.Atoi / fmt.Errorf
// from the assignment, section 6. Line numbers count blank lines too (i+1).
func ParseNumbers(text string) ([]int, error) {
	var nums []int
	for i, line := range strings.Split(text, "\n") {
		s := strings.TrimSpace(line) // removes spaces, tabs and \r
		if s == "" {
			continue
		}
		n, err := strconv.Atoi(s)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, s)
		}
		nums = append(nums, n)
	}
	return nums, nil
}
