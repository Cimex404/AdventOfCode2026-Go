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

const (
	UP = iota
	RIGHT
	DOWN
	LEFT
)

var (
	left_symbols  = []rune{'-', 'J', '7'}
	right_symbols = []rune{'-', 'L', 'F'}
	up_symbols    = []rune{'|', 'L', 'J'}
	down_symbols  = []rune{'|', 'F', '7'}
	cost          = map[rune]int{'|': 2, '-': 3, 'F': 5, '7': 7, 'L': 11, 'J': 13}
)

func main() {
	data, err := read_file()
	if err != nil {
		fmt.Printf("%sERROR: Failed to read file.\n%s", RED, NORMAL)
		return
	}

	data, err = csa(data)
	if err != nil {
		fmt.Printf("%sERROR: Failed to solve: %v\n%s", RED, err, NORMAL)
		return
	}

	//	SOLUTION
	solution := solve(data)
	fmt.Printf("%sSOLUTION:\t%v\n%s", GREEN, solution, NORMAL)
}

func eliminate(valid_symbols []rune, symbol rune) []rune {
	idx := slices.Index(valid_symbols, symbol)
	if idx == -1 {
		return valid_symbols
	}

	return slices.Delete(valid_symbols, idx, idx+1)
}

func eliminateCorners(valid_symbols []rune, x, y, w, h int) []rune {
	if x == 0 && y == 0 {
		return []rune{'F'}
	} else if x == w-1 && y == 0 {
		return []rune{'7'}
	} else if x == 0 && y == h-1 {
		return []rune{'L'}
	} else if x == w-1 && y == h-1 {
		return []rune{'J'}
	}

	return valid_symbols
}

func eliminateEdges(valid_symbols []rune, x, y, w, h int) []rune {
	if x == 0 {
		valid_symbols = eliminate(valid_symbols, '-')
		valid_symbols = eliminate(valid_symbols, '7')
		valid_symbols = eliminate(valid_symbols, 'J')
		return valid_symbols
	} else if x == w-1 {
		valid_symbols = eliminate(valid_symbols, '-')
		valid_symbols = eliminate(valid_symbols, 'F')
		valid_symbols = eliminate(valid_symbols, 'L')
		return valid_symbols
	} else if y == 0 {
		valid_symbols = eliminate(valid_symbols, '|')
		valid_symbols = eliminate(valid_symbols, 'L')
		valid_symbols = eliminate(valid_symbols, 'J')
		return valid_symbols
	} else if y == h-1 {
		valid_symbols = eliminate(valid_symbols, '|')
		valid_symbols = eliminate(valid_symbols, 'F')
		valid_symbols = eliminate(valid_symbols, '7')
		return valid_symbols
	}

	return valid_symbols
}

func connects(symbol rune, direction int) bool {
	switch direction {
	case UP:
		return slices.Contains(up_symbols, symbol)
	case RIGHT:
		return slices.Contains(right_symbols, symbol)
	case DOWN:
		return slices.Contains(down_symbols, symbol)
	case LEFT:
		return slices.Contains(left_symbols, symbol)
	}

	return false
}

func hasSupport(symbol rune, direction int, neighbor_symbols []rune) bool {
	if len(neighbor_symbols) == 0 {
		return !connects(symbol, direction)
	}

	for _, neighbor := range neighbor_symbols {
		if connects(symbol, direction) == connects(neighbor, (direction+2)%4) {
			return true
		}
	}

	return false
}

func validCandidate(symbol rune, possible_symbols [][]rune, x, y, w, h int) bool {
	directions := []int{UP, RIGHT, DOWN, LEFT}
	dx := []int{0, 1, 0, -1}
	dy := []int{-1, 0, 1, 0}

	for i, direction := range directions {
		nx := x + dx[i]
		ny := y + dy[i]

		if nx < 0 || nx >= w || ny < 0 || ny >= h {
			if connects(symbol, direction) {
				return false
			}
			continue
		}

		neighbor_symbols := possible_symbols[ny*w+nx]

		if !hasSupport(symbol, direction, neighbor_symbols) {
			return false
		}
	}

	return true
}

func eliminateRest(valid_symbols []rune, possible_symbols [][]rune, x, y, w, h int) []rune {
	symbols := slices.Clone(valid_symbols)

	for _, symbol := range symbols {
		if !validCandidate(symbol, possible_symbols, x, y, w, h) {
			valid_symbols = eliminate(valid_symbols, symbol)
		}
	}

	return valid_symbols
}

func csa(data [][]rune) ([][]rune, error) {
	height := len(data)
	width := len(data[0])
	possible_symbols := make([][]rune, height*width)

	for y := range data {
		for x := range data[y] {
			switch data[y][x] {
			case '#':
				possible_symbols[y*width+x] = []rune{}

			case '.':
				valid_symbols := []rune{'-', '|', 'F', '7', 'L', 'J'}
				valid_symbols = eliminateCorners(valid_symbols, x, y, width, height)
				valid_symbols = eliminateEdges(valid_symbols, x, y, width, height)
				possible_symbols[y*width+x] = valid_symbols

			default:
				possible_symbols[y*width+x] = []rune{data[y][x]}
			}
		}
	}

	for {
		changed := false

		for y := range data {
			for x := range data[y] {

				if data[y][x] != '.' {
					continue
				}

				idx := y*width + x

				valid_symbols := slices.Clone(possible_symbols[idx])
				valid_symbols = eliminateRest(valid_symbols, possible_symbols, x, y, width, height)

				if len(valid_symbols) == 0 {
					return nil, fmt.Errorf("No valid symbols at (%d,%d)", x, y)
				}

				if !slices.Equal(valid_symbols, possible_symbols[idx]) {
					changed = true
				}

				possible_symbols[idx] = valid_symbols

				if len(valid_symbols) == 1 {
					data[y][x] = valid_symbols[0]
				}
			}
		}

		if !changed {
			break
		}
	}

	return data, nil
}

func solve(data [][]rune) int {
	solution := 0

	for y := range data {
		for x := range data[y] {
			if data[y][x] == '.' || data[y][x] == '#' {
				continue
			}

			solution += cost[data[y][x]] * (1 + y + 1000*x)
		}
	}

	return solution
}
