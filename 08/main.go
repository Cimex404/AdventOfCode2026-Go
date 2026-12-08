package main

import (
	"errors"
	"fmt"
)

const (
	RED    = "\033[31m"
	GREEN  = "\033[32m"
	NORMAL = "\033[0m"
)

var ErrParse = errors.New("parse error")

type Config struct {
	seed   []rune
	start  int
	length int
}

func main() {
	data, err := read_file()
	if err != nil {
		fmt.Printf("%sERROR: Failed to read file.\n%s", RED, NORMAL)
	}

	//	SOLUTION
	solution := solve(data, 0)
	fmt.Printf("%sSOLUTION:\t%v\n%s", GREEN, solution, NORMAL)

	//	SOLUTION 2
	solution = solve(data, 100000000000000)
	fmt.Printf("%sSOLUTION 2:\t%v\n%s", GREEN, solution, NORMAL)
}

func findIteration(pos uint64, seedLen uint64) uint64 {
	var iteration uint64 = 0
	currentLen := seedLen

	for currentLen < pos {
		iteration++
		currentLen += iteration
	}

	return iteration
}

func solve(data *Config, offset uint64) string {
	solution := ""
	start := uint64(data.start-1) + offset
	seed_len := uint64(len(data.seed))

	for p := start; p < start+uint64(data.length); p++ {
		iteration := findIteration(p, seed_len)
		current_len := seed_len + (iteration*(iteration+1))/2
		position := p + 1

		for iteration > 0 {
			prev_len := current_len - iteration

			if position > prev_len {
				position = 2*iteration - (position - prev_len)
			}

			current_len = prev_len
			iteration--
		}

		solution += string(data.seed[position-1])
	}

	return solution
}
