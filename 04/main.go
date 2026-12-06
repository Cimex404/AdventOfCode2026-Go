package main

import (
	"fmt"
)

const (
	RED    = "\033[31m"
	GREEN  = "\033[32m"
	NORMAL = "\033[0m"
)

func main() {
	//	SOLUTION
	data, err := read_file()
	if err != nil {
		fmt.Printf("%sERROR: Failed to read file.\n%s", RED, NORMAL)
		return
	}

	solution := solve(data)
	fmt.Printf("%sSOLUTION:\t%v\n%s", GREEN, solution, NORMAL)

	//	SOLUTION 2
	data, err = read_file2()
	if err != nil {
		fmt.Printf("%sERROR: Failed to read file.\n%s", RED, NORMAL)
		return
	}

	solution = solve2(data)
	fmt.Printf("%sSOLUTION:\t%v\n%s", GREEN, solution, NORMAL)
}

// Basically just to weed out the codes with easy solutions like: ??? or ?b?
func checkEasySolution(colors map[rune]uint8) bool {
	delete(colors, '?')

	if len(colors) <= 1 {
		return true
	}

	return false
}

func calculateCodeLen(code []rune) uint {
	for p := 1; p <= len(code); p++ {
		valid := true
		pattern := make([]rune, p)

		for i, c := range code {
			if c == '?' {
				continue
			}

			index := i % p
			if pattern[index] != 0 && pattern[index] != c {
				valid = false
				break
			}

			pattern[index] = c
		}

		if valid {
			return uint(p)
		}
	}

	return uint(len(code))
}

func solve(data [][]rune) uint {
	var solution uint

	for _, code := range data {
		colors := make(map[rune]uint8)
		for _, n := range code {
			colors[n]++
		}

		if checkEasySolution(colors) {
			solution++
			continue
		}

		solution += calculateCodeLen(code)
	}

	return solution
}

func solve2(data [][]rune) uint {
	var solution uint

	solution += calculateCodeLen(data[0])

	return solution
}
