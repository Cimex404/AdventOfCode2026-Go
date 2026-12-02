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
	data, err := read_file()
	if err != nil {
		fmt.Printf("%sERROR: Failed to read file.\n%s", RED, NORMAL)
	}

	instructions := []rune(data)

	//	SOLUTION
	solution, err := solve(instructions)
	if err != nil {
		fmt.Printf("%sERROR: Failed to solve.\n%s", RED, NORMAL)
	}

	fmt.Printf("%sSOLUTION:\t%v\n%s", GREEN, solution, NORMAL)

	//	SOLUTION 2
	solution, err = solve2(instructions)
	if err != nil {
		fmt.Printf("%sERROR: Failed to solve.\n%s", RED, NORMAL)
	}

	fmt.Printf("%sSOLUTION 2:\t%v\n%s", GREEN, solution, NORMAL)
}

func solve(instructions []rune) (uint16, error) {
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

	return step_cnt, nil
}

func solve2(instructions []rune) (uint16, error) {
	var steps = []rune{'r', 'o', 'y', 'g', 'b', 'v'}
	var step_cnt uint16
	color_map := make(map[rune]uint16)

	for _, instruction := range instructions {
		color_map[instruction]++
	}

	for _, step := range steps {
		step_cnt += 6 * color_map[step]
	}

	step_cnt -= 5

	return step_cnt, nil
}
