package main

import (
	"fmt"
	"slices"
)

const (
	RED    = "\033[31m"
	GREEN  = "\033[32m"
	NORMAL = "\033[0m"
)

func main() {
	instructions, err := read_file()
	if err != nil {
		fmt.Printf("%sERROR: Failed to read file.\n%s", RED, NORMAL)
		return
	}

	//	SOLUTION
	solution := solve(instructions)
	fmt.Printf("%sSOLUTION:\t%v\n%s", GREEN, solution, NORMAL)

	//	SOLUTION 2
	solution = solve2(instructions)
	fmt.Printf("%sSOLUTION 2:\t%v\n%s", GREEN, solution, NORMAL)
}

func solve(instructions []rune) uint16 {
	var steps = []rune{'r', 'o', 'y', 'g', 'b', 'v', 'r', 'o', 'y', 'g', 'b', 'v'}
	var step_cnt uint16
	current := 'r'

	for _, instruction := range instructions {
		start := slices.Index(steps, current)
		end := slices.Index(steps, instruction)

		if start >= end {
			end += 6
		}

		step_cnt += uint16(end - start)
		current = instruction
	}

	return step_cnt
}

// Kinda proud of myself for this one
// (note: this only works if there is at least one occurance of each color in the input)
func solve2(instructions []rune) uint16 {
	return uint16(len(instructions)*6 - 5)
}
