package main

import (
	"aoc"
	"aoc/counter"
	"fmt"
	"time"
)

func do(input []int) int {
	c := counter.IntCounter(input)

	var ids, counts [3]int
	for id, n := range c {
		for i := range 3 {
			if n > counts[i] {
				copy(ids[i+1:], ids[i:2])
				copy(counts[i+1:], counts[i:2])
				ids[i], counts[i] = id, n
				break
			}
		}
	}

	return ids[0] * ids[1] * ids[2]
}

func main() {
	input := aoc.ReadIntsFromFile("input.txt")

	start := time.Now()
	result := do(input)
	end := time.Since(start)

	fmt.Println(result)
	fmt.Println("runtime:", end)
}
