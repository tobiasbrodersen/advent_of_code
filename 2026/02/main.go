package main

import (
	"aoc"
	"fmt"
	"strings"
	"time"
)

// pos is each colour's place in roygbv, starting at 1 so 0 means "not a colour".
var pos = [256]int{'r': 1, 'o': 2, 'y': 3, 'g': 4, 'b': 5, 'v': 6}

// do returns the answers to part 1 and part 2. README.md explains how it got here.
func do(input string) (int, int) {
	in := strings.TrimSpace(input)

	// Part 1: the distance to the next waypoint of a colour is the difference in
	// their place in roygbv, plus a full lap (6) if that colour isn't ahead of us.
	t := 0
	i := pos['r'] // where the robot is; it starts on red
	for p := 0; p < len(in); p++ {
		next := pos[in[p]]
		if next == 0 {
			panic(fmt.Sprintf("unknown colour %q at position %d", in[p], p))
		}
		s := next - i
		if s <= 0 {
			s = s + 6
		}
		t = t + s
		i = next
	}

	// Part 2: the greedy order empties one colour at a time, going backwards
	// r, v, b, g, y, o. Every move is 6 except the jumps between colours, and
	// those jumps add up to how far back from red the last colour is.
	count := "roygbv"
	total := 6 * len(in)
	for l := 1; l < len(count); l++ { // o is 5 colours back from red, y 4, ... v 1
		if strings.IndexByte(in, count[l]) >= 0 {
			total = total - (len(count) - l)
			break
		}
	}

	return t, total
}

func main() {
	// examples from the puzzle
	for program, want := range map[string]int{"obbvb": 16, "roygbv": 11, "vbgyor": 30, "vvvvvv": 35} {
		if got, _ := do(program); got != want {
			panic(fmt.Sprintf("part 1 of %q = %d, want %d", program, got, want))
		}
	}
	for program, want := range map[string]int{"rybryb": 32, "vrvbvg": 33, "groovyyoyo": 55, "roygbvroygbvroygbv": 103} {
		if _, got := do(program); got != want {
			panic(fmt.Sprintf("part 2 of %q = %d, want %d", program, got, want))
		}
	}

	input := aoc.ReadFile("input.txt")

	start := time.Now()
	part1, part2 := do(input)
	end := time.Since(start)

	fmt.Println("part 1:", part1)
	fmt.Println("part 2:", part2)
	fmt.Println("runtime:", end)
}
