package main

import (
	"errors"
	"fmt"
	"slices"
)

const (
	RED    = "\033[31m"
	GREEN  = "\033[32m"
	NORMAL = "\033[0m"
)

var (
	ErrNoStartNode     = errors.New("Start Node is nil")
	ErrNoSolutionFound = errors.New("No Solution found")
)

type Node struct {
	id        string
	neighbors []string
}

type Vec2 struct {
	x int
	y int
}

func main() {
	data, err := read_file()
	if err != nil {
		fmt.Printf("%sERROR: Failed to read file.\n%s", RED, NORMAL)
	}

	grid, err := buildGrid(data)
	if err != nil {
		fmt.Printf("%sERROR: %v\n%s", RED, err, NORMAL)
		return
	}

	//	SOLUTION
	solution := solve(grid)
	fmt.Printf("%sSOLUTION:\t%v\n%s", GREEN, solution, NORMAL)

	//	SOLUTION 2
	solution, err = solve2(grid)
	if err != nil {
		fmt.Printf("%sERROR: %v\n%s", RED, err, NORMAL)
		return
	}

	fmt.Printf("%sSOLUTION 2:\t%v\n%s", GREEN, solution, NORMAL)
}

func walkEdge(first, start string, neighbor_map map[string][]string) []string {
	edge := []string{start}
	prev := start
	current := first

	for {
		edge = append(edge, current)
		if len(neighbor_map[current]) == 2 {
			break
		}

		next := ""
		for _, n := range neighbor_map[current] {
			if n == prev {
				continue
			}

			deg := len(neighbor_map[n])
			if deg == 2 {
				next = n
				break
			} else if deg == 3 {
				next = n
			}
		}

		if next == "" {
			break
		}

		prev, current = current, next
	}

	return edge
}

func buildGrid(data []*Node) ([][]string, error) {
	neighbor_map := make(map[string][]string)
	for _, node := range data {
		for _, neighbor := range node.neighbors {
			neighbor_map[node.id] = append(neighbor_map[node.id], neighbor)
			neighbor_map[neighbor] = append(neighbor_map[neighbor], node.id)
		}
	}

	// Corner = real degree 2 (any corner works)
	start := ""
	for id, nb := range neighbor_map {
		if len(nb) == 2 {
			start = id
			break
		}
	}
	if start == "" {
		return nil, ErrNoStartNode
	}

	row := walkEdge(neighbor_map[start][0], start, neighbor_map)
	col := walkEdge(neighbor_map[start][1], start, neighbor_map)
	width := len(row)
	height := len(col)

	//	Create Grid
	grid := make([][]string, height)
	for i := range grid {
		grid[i] = make([]string, width)
	}

	//	First row
	for i := 0; i < width; i++ {
		grid[0][i] = row[i]
	}

	//	First column
	for i := 0; i < height; i++ {
		grid[i][0] = col[i]
	}

	//	Fill remaining
	for y := 1; y < height; y++ {
		for x := 1; x < width; x++ {
			above := grid[y-1][x]
			left := grid[y][x-1]
			diag := grid[y-1][x-1]

			for _, neighbor := range neighbor_map[above] {
				if neighbor == diag {
					continue
				}
				if slices.Contains(neighbor_map[left], neighbor) {
					grid[y][x] = neighbor
					break
				}
			}
		}
	}

	return grid, nil
}

func solve(grid [][]string) string {
	h, w := len(grid), len(grid[0])

	return grid[h/2][w/2]
}
func transform(p Vec2, rotation int, flip bool) Vec2 {
	if flip {
		p.x = -p.x
	}

	switch rotation {
	case 0:
		return Vec2{p.x, p.y}
	case 1:
		return Vec2{-p.y, p.x}
	case 2:
		return Vec2{-p.x, -p.y}
	case 3:
		return Vec2{p.y, -p.x}
	}

	return p
}

func findInGrid(grid [][]string, id string) Vec2 {
	for y := range grid {
		for x := range grid[y] {
			if grid[y][x] == id {
				return Vec2{x, y}
			}
		}
	}

	return Vec2{-1, -1}
}

func solve2(grid [][]string) (string, error) {
	references := map[string]Vec2{
		"1": {47, 30},
		"2": {29, 59},
		"3": {56, 35},
	}

	grid_positions := map[string]Vec2{
		"1":    findInGrid(grid, "1"),
		"2":    findInGrid(grid, "2"),
		"3":    findInGrid(grid, "3"),
		"2026": findInGrid(grid, "2026"),
	}

	for rotation := 0; rotation < 4; rotation++ {
		for _, flip := range []bool{false, true} {

			// 1
			p1 := transform(grid_positions["1"], rotation, flip)
			offset := Vec2{
				references["1"].x - p1.x,
				references["1"].y - p1.y,
			}

			valid := true

			for _, id := range []string{"2", "3"} {
				p := transform(grid_positions[id], rotation, flip)

				p.x += offset.x
				p.y += offset.y

				if p != references[id] {
					valid = false
					break
				}
			}

			if !valid {
				continue
			}

			result := transform(grid_positions["2026"], rotation, flip)
			result.x += offset.x
			result.y += offset.y

			return fmt.Sprintf("%v,%v", result.x, result.y), nil
		}
	}

	return "", ErrNoSolutionFound
}
