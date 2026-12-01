package aoc

import (
	"os"
	"strconv"
	"strings"
)

// ReadInts reads a file of whitespace-separated integers.
func ReadInts(path string) []int {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	var nums []int
	for _, field := range strings.Fields(string(data)) {
		n, err := strconv.Atoi(field)
		if err != nil {
			panic(err)
		}
		nums = append(nums, n)
	}
	return nums
}
