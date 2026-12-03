package main

import (
	"fmt"
)

const (
	RED    = "\033[31m"
	GREEN  = "\033[32m"
	NORMAL = "\033[0m"
)

type Grid struct {
	width  int
	height int
	trees  [][]bool
}

func main() {
	grid, err := read_file()
	if err != nil {
		fmt.Printf("%sERROR: Failed to read file.\n%s", RED, NORMAL)
	}

	//	SOLUTION
	solution := solve(grid)
	if err != nil {
		fmt.Printf("%sERROR: Failed to solve.\n%s", RED, NORMAL)
	}

	fmt.Printf("%sSOLUTION:\t%v\n%s", GREEN, solution, NORMAL)

	//	SOLUTION 2
	solution = solve2(grid)
	if err != nil {
		fmt.Printf("%sERROR: Failed to solve.\n%s", RED, NORMAL)
	}

	fmt.Printf("%sSOLUTION 2:\t%v\n%s", GREEN, solution, NORMAL)
}

// I know I know. I can't be bothered to find a better solution
func solve(grid *Grid) uint {
	var solution uint
	t := grid.trees

	for a := grid.width - 1; a > 0; a-- {
		for y := 0; y < grid.height-a; y++ {
			for x := 0; x < grid.width-a; x++ {
				if t[y][x] && t[y][x+a] && t[y+a][x] && t[y+a][x+a] {
					solution++
				}
			}
		}
	}

	return solution
}

func solve2(grid *Grid) uint {
	var solution uint
	t := grid.trees

	for a := 1; a < grid.width; a++ {
		for b := 0; a+b < min(grid.width, grid.height); b++ {
			for y := 0; y+a+b < grid.height; y++ {
				for x := b; x+a < grid.width; x++ {
					if t[y][x] && t[y+b][x+a] && t[y+a+b][x+a-b] && t[y+a][x-b] {
						solution++
					}
				}
			}
		}
	}

	return solution
}
