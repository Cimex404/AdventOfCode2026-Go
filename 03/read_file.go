package main

import (
	"os"
	"strings"
)

const input_file = "input.txt"

func read_file() (*Grid, error) {
	data_bytes, err := os.ReadFile(input_file)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(strings.Trim(string(data_bytes), " \n\t"), "\n")

	grid := new(Grid)
	grid.trees = make([][]bool, len(lines))
	grid.width = len([]rune(lines[0]))

	for y, line := range lines {
		grid.height++
		line_runes := []rune(line)
		grid.trees[y] = make([]bool, len(line_runes))

		for x, r := range line_runes {
			grid.trees[y][x] = r == '#'
		}
	}

	return grid, err
}
