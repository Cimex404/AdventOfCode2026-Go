package main

import (
	"errors"
	"fmt"
	"math"
	"sort"
)

const (
	RED    = "\033[31m"
	GREEN  = "\033[32m"
	NORMAL = "\033[0m"
)

type Equation struct {
	coeffs map[string]float64
	x      float64
	y      float64
}

func main() {
	equations, err := read_file()
	if err != nil {
		fmt.Printf("%sERROR: Failed to read file.\n%s", RED, NORMAL)
		return
	}

	//	SOLUTION
	solution, err := solve(equations, "SHOVEL")
	if err != nil {
		fmt.Printf("%sERROR: Failed to solve.\n%s", RED, NORMAL)
		return
	}

	fmt.Printf("%sSOLUTION:\t%v\n%s", GREEN, solution, NORMAL)

	//	SOLUTION 2
	solution, err = solve(equations, "X")
	if err != nil {
		fmt.Printf("%sERROR: Failed to solve.\n%s", RED, NORMAL)
		return
	}

	fmt.Printf("%sSOLUTION 2:\t%v\n%s", GREEN, solution, NORMAL)
}

func solve(equations []*Equation, target string) (string, error) {
	vars := make(map[string]bool)
	for _, eq := range equations {
		for v := range eq.coeffs {
			vars[v] = true
		}
	}

	ids := make([]string, 0, len(vars))
	for v := range vars {
		ids = append(ids, v)
	}

	sort.Strings(ids)

	varIndex := make(map[string]int, len(ids))
	for i, id := range ids {
		varIndex[id] = i
	}

	n := len(ids)

	matrix := make([][]float64, len(equations))
	for i, eq := range equations {
		row := make([]float64, n+2)
		for v, c := range eq.coeffs {
			row[varIndex[v]] = c
		}

		row[n] = eq.x
		row[n+1] = eq.y
		matrix[i] = row
	}

	pivot := 0
	pivotRows := make(map[string]int)

	for col, id := range ids {
		sel := -1
		for r := pivot; r < len(matrix); r++ {
			if matrix[r][col] != 0 {
				sel = r
				break
			}
		}

		if sel == -1 {
			continue
		}

		matrix[pivot], matrix[sel] = matrix[sel], matrix[pivot]

		div := matrix[pivot][col]
		for c := col; c < n+2; c++ {
			matrix[pivot][c] /= div
		}

		for r := range matrix {
			if r != pivot && matrix[r][col] != 0 {
				factor := matrix[r][col]
				for c := col; c < n+2; c++ {
					matrix[r][c] -= factor * matrix[pivot][c]
				}
			}
		}

		pivotRows[id] = pivot
		pivot++
	}

	for _, row := range matrix {
		allZero := true
		for c := range row {
			if row[c] != 0 {
				allZero = false
				break
			}
		}
		if allZero && (row[n] != 0 || row[n+1] != 0) {
			return "", errors.New("inconsistent equations")
		}
	}

	targetRow, ok := pivotRows[target]
	if !ok {
		return "", errors.New("target is underdetermined")
	}

	targetCol := varIndex[target]
	for c := range n {
		if c != targetCol && matrix[targetRow][c] != 0 {
			return "", errors.New("target is underdetermined")
		}
	}

	x := int(math.Round(matrix[targetRow][n]))
	y := int(math.Round(matrix[targetRow][n+1]))

	return fmt.Sprintf("%d,%d", x, y), nil
}
