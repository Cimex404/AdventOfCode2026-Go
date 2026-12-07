package main

import (
	"errors"
	"fmt"
	"math/big"
	"sort"
)

const (
	RED    = "\033[31m"
	GREEN  = "\033[32m"
	NORMAL = "\033[0m"
)

var (
	ErrTokenCountMismatch = errors.New("Token Count Mismatch")
	ErrQueueFault         = errors.New("Queue Fault")
	ErrNoShovel           = errors.New("No Shovel Found")
)

type Placement struct {
	id string
	x  int
	y  int
}

type Offset struct {
	id       string
	anchor   string
	offset_x int
	offset_y int
}

type Between struct {
	id      string
	anchor1 string
	anchor2 string
}

type Vec2 struct {
	x int
	y int
}

func main() {
	data, instructions, err := read_file()
	if err != nil {
		fmt.Printf("%sERROR: Failed to read file: %v\n%s", RED, err, NORMAL)
		return
	}

	//	Grid
	grid := make(map[string]*Vec2)

	grid, err = buildGrid(grid, data)
	if err != nil {
		fmt.Printf("%sERROR: Failed to build grid: %v\n%s", RED, err, NORMAL)
		return
	}

	//	SOLUTION
	solution, err := solve(grid, "SHOVEL")
	if err != nil {
		fmt.Printf("%sERROR: Failed to solve: %v\n%s", RED, err, NORMAL)
		return
	}

	fmt.Printf("%sSOLUTION:\t%v\n%s", GREEN, solution, NORMAL)

	//	SOLUTION 2
	solution, err = solve2(instructions, "X")
	if err != nil {
		fmt.Printf("%sERROR: Failed to solve Part 2: %v\n%s", RED, err, NORMAL)
		return
	}

	fmt.Printf("%sSOLUTION 2:\t%v\n%s", GREEN, solution, NORMAL)
}

func buildGrid(grid map[string]*Vec2, data *Queue[any]) (map[string]*Vec2, error) {
	stalled := 0

	for !data.IsEmpty() {
		if stalled > data.Size() {
			break
		}

		instruction, ok := data.Dequeue()
		if !ok {
			return grid, ErrQueueFault
		}

		placed := false

		switch v := instruction.(type) {
		case *Placement:
			placed = true
			grid[v.id] = &Vec2{x: v.x, y: v.y}

		case *Offset:
			a, hasAnchor := grid[v.anchor]
			t, hasTarget := grid[v.id]

			if hasAnchor && !hasTarget {
				placed = true
				grid[v.id] = &Vec2{
					x: a.x + v.offset_x,
					y: a.y + v.offset_y,
				}
			}

			if hasTarget && !hasAnchor {
				grid[v.anchor] = &Vec2{
					x: t.x - v.offset_x,
					y: t.y - v.offset_y,
				}
			}

		case *Between:
			t, hasTarget := grid[v.id]
			a, hasA := grid[v.anchor1]
			b, hasB := grid[v.anchor2]

			if hasA && hasB && !hasTarget {
				placed = true
				grid[v.id] = &Vec2{
					x: (a.x + b.x) / 2,
					y: (a.y + b.y) / 2,
				}
			}

			if hasTarget && hasA && !hasB {
				grid[v.anchor2] = &Vec2{
					x: 2*t.x - a.x,
					y: 2*t.y - a.y,
				}
			}

			if hasTarget && hasB && !hasA {
				grid[v.anchor1] = &Vec2{
					x: 2*t.x - b.x,
					y: 2*t.y - b.y,
				}
			}
		}

		if placed {
			stalled = 0
		} else {
			stalled++
			data.Enqueue(instruction)
		}
	}

	return grid, nil
}

func solve(grid map[string]*Vec2, target string) (string, error) {
	g, ok := grid[target]
	if !ok {
		return "", ErrNoShovel
	}

	return fmt.Sprintf("%v,%v", g.x, g.y), nil
}

func solve2(instructions []any, target string) (string, error) {
	variables := make(map[string]bool)

	for _, instruction := range instructions {
		switch v := instruction.(type) {
		case *Placement:
			variables[v.id] = true

		case *Offset:
			variables[v.id] = true
			variables[v.anchor] = true

		case *Between:
			variables[v.id] = true
			variables[v.anchor1] = true
			variables[v.anchor2] = true
		}
	}

	if !variables[target] {
		return "", ErrNoShovel
	}

	ids := make([]string, 0, len(variables))
	for id := range variables {
		ids = append(ids, id)
	}

	sort.Strings(ids)

	index := make(map[string]int)

	for i, id := range ids {
		index[id] = i
	}

	n := len(ids)

	matrix := make([][]*big.Rat, 0)

	addEquation := func(coefficients map[string]int, x, y int) {
		row := make([]*big.Rat, n+2)

		for i := range row {
			row[i] = new(big.Rat)
		}

		for id, coefficient := range coefficients {
			row[index[id]].SetInt64(int64(coefficient))
		}

		row[n].SetInt64(int64(x))
		row[n+1].SetInt64(int64(y))

		matrix = append(matrix, row)
	}

	for _, instruction := range instructions {
		switch v := instruction.(type) {
		case *Placement:
			addEquation(
				map[string]int{
					v.id: 1,
				},
				v.x, v.y,
			)

		case *Offset:
			addEquation(
				map[string]int{
					v.id:     1,
					v.anchor: -1,
				},
				v.offset_x, v.offset_y,
			)

		case *Between:
			addEquation(
				map[string]int{
					v.id:      2,
					v.anchor1: -1,
					v.anchor2: -1,
				},
				0, 0,
			)
		}
	}

	// Gaussian elimination
	pivotRows := make([]int, n)
	for i := range pivotRows {
		pivotRows[i] = -1
	}

	pivot := 0

	for col := 0; col < n && pivot < len(matrix); col++ {
		selected := -1

		for row := pivot; row < len(matrix); row++ {
			if matrix[row][col].Sign() != 0 {
				selected = row
				break
			}
		}

		if selected == -1 {
			continue
		}

		matrix[pivot], matrix[selected] =
			matrix[selected], matrix[pivot]

		divisor := new(big.Rat).Set(matrix[pivot][col])

		for j := 0; j < n+2; j++ {
			matrix[pivot][j].Quo(matrix[pivot][j], divisor)
		}

		for row := 0; row < len(matrix); row++ {
			if row == pivot {
				continue
			}

			factor := new(big.Rat).Set(matrix[row][col])

			if factor.Sign() == 0 {
				continue
			}

			for j := 0; j < n+2; j++ {
				term := new(big.Rat).Mul(
					factor,
					matrix[pivot][j],
				)

				matrix[row][j].Sub(matrix[row][j], term)
			}
		}

		pivotRows[col] = pivot
		pivot++
	}

	for _, row := range matrix {
		zero := true

		for col := 0; col < n; col++ {
			if row[col].Sign() != 0 {
				zero = false
				break
			}
		}

		if zero && (row[n].Sign() != 0 || row[n+1].Sign() != 0) {
			return "", fmt.Errorf("inconsistent equations")
		}
	}

	targetIndex := index[target]
	targetRow := pivotRows[targetIndex]

	if targetRow == -1 {
		return "", fmt.Errorf("target %s is underdetermined", target)
	}

	for col := 0; col < n; col++ {
		if pivotRows[col] == -1 &&
			matrix[targetRow][col].Sign() != 0 {
			return "", fmt.Errorf("target %s is underdetermined", target)
		}
	}

	x := matrix[targetRow][n]
	y := matrix[targetRow][n+1]

	return fmt.Sprintf("%s,%s", x.RatString(), y.RatString()), nil
}
