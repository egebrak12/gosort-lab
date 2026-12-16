// EgeBurak Ergun 251ADB009
// Resources used:  ChatGPT https://chatgpt.com/share/6b21f750-dd28-83ed-9859-81710cdf4d14

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

const (
	StudentName    = "EgeBurak"
	StudentSurname = "Ergun"
	StudentID      = "251ADB009"
)

// Grade 4 - ChunkCount
func ChunkCount(n int) int {
	if n <= 16 {
		return 4
	}

	k := int(math.Ceil(math.Sqrt(float64(n))))

	if (n-1)/k >= k {
		k++
	} else if (n-1)/(k-1) < k-1 {
		k--
	}

	return k
}

// Grade 5 - SplitChunks
// AI review prompt: "for splitting the chunks I was thinking of using division and remainder but whats the easiest way to make sure the bigger chunks always come first?"
// Link: https://chatgpt.com/share/6b21f750-dd28-83ed-9859-81710cdf4d14
func SplitChunks(nums []int, k int) [][]int {
	if k <= 0 {
		return nil
	}

	chunks := make([][]int, k)
	size := len(nums) / k
	extra := len(nums) % k
	start := 0

	for i := 0; i < k; i++ {
		length := size

		if i < extra {
			length++
		}

		end := start + length
		chunks[i] = nums[start:end:end]
		start = end
	}

	return chunks
}

// Grade 6 - MergeTwo
// AI review prompt: "im thinking about using two indexes to compare the elements but what should I do with the remaining elements when one of the slices ends before the other?"
// Link: https://chatgpt.com/share/6b21f750-dd28-83ed-9859-81710cdf4d14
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

// Grade 7 - MergeAll
// AI review prompt: "would it be more efficient to merge the chunks in pairs instead of merging them one by one? the teacher mentioned that there will be tests with really large inputs"
// Link: https://chatgpt.com/share/6b21f750-dd28-83ed-9859-81710cdf4d14
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return nil
	}

	for len(chunks) > 1 {
		next := make([][]int, 0, (len(chunks)+1)/2)

		for i := 0; i < len(chunks); i += 2 {
			if i+1 < len(chunks) {
				next = append(next, MergeTwo(chunks[i], chunks[i+1]))
			} else {
				next = append(next, chunks[i])
			}
		}

		chunks = next
	}

	return append([]int(nil), chunks[0]...)
}

// Grade 8 - SortChunks
// AI review prompt: "I get the idea of WaitGroup from the teachers example but should I pass each chunk as an argument to the goroutine? im mostly worried about race conditions here"
// Link: https://chatgpt.com/share/6b21f750-dd28-83ed-9859-81710cdf4d14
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

// Grade 9 - ConcurrentSort
// AI review prompt: "since slices share the same underlying array wouldnt sorting the chunks also modify the original nums? is making a copy before splitting enough to prevent that?"
// Link: https://chatgpt.com/share/6b21f750-dd28-83ed-9859-81710cdf4d14
func ConcurrentSort(nums []int) []int {
	data := make([]int, len(nums))
	copy(data, nums)

	k := ChunkCount(len(data))
	chunks := SplitChunks(data, k)

	SortChunks(chunks, SortChunk)

	return MergeAll(chunks)
}

// Grade 10 - ParseNumbers
// Resources: Assignment instructions, section 6.
func ParseNumbers(text string) ([]int, error) {
	var nums []int

	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)

		if line == "" {
			continue
		}

		n, err := strconv.Atoi(line)

		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}

		nums = append(nums, n)
	}

	return nums, nil
}
