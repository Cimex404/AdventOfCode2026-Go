package main

import (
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
		fmt.Printf("%sERROR: Failed to solve: %v\n%s", RED, err, NORMAL)
		return
	}

	fmt.Printf("%sSOLUTION:\t%v\n%s", GREEN, solution, NORMAL)

	//	SOLUTION 2
	solution, err = solve(equations, "X")
	if err != nil {
		fmt.Printf("%sERROR: Failed to solve: %v\n%s", RED, err, NORMAL)
		return
	}

	fmt.Printf("%sSOLUTION 2:\t%v\n%s", GREEN, solution, NORMAL)
}

func collectVariables(equations []*Equation) []string {
	variables := make(map[string]bool)

	for _, eq := range equations {
		for id := range eq.coeffs {
			variables[id] = true
		}
	}

	ids := make([]string, 0, len(variables))

	for id := range variables {
		ids = append(ids, id)
	}

	sort.Strings(ids)

	return ids
}

func buildMatrix(equations []*Equation, ids []string) [][]float64 {
	n := len(ids)

	varIndex := make(map[string]int, n)
	for i, id := range ids {
		varIndex[id] = i
	}

	matrix := make([][]float64, len(equations))

	for i, eq := range equations {
		row := make([]float64, n+2)

		for id, coefficient := range eq.coeffs {
			row[varIndex[id]] = coefficient
		}

		row[n] = eq.x
		row[n+1] = eq.y

		matrix[i] = row
	}

	return matrix
}

func gaussianElimination(matrix [][]float64, ids []string) map[string]int {
	pivotRows := make(map[string]int)
	pivot := 0
	n := len(ids)

	for col, id := range ids {
		selected := findPivot(matrix, pivot, col)

		if selected == -1 {
			continue
		}

		matrix[pivot], matrix[selected] = matrix[selected], matrix[pivot]
		normalizeRow(matrix, pivot, col, n+2)
		eliminateColumn(matrix, pivot, col, n+2)

		pivotRows[id] = pivot
		pivot++
	}

	return pivotRows
}

func findPivot(matrix [][]float64, start, col int) int {
	for row := start; row < len(matrix); row++ {
		if matrix[row][col] != 0 {
			return row
		}
	}

	return -1
}

func normalizeRow(matrix [][]float64, row, col, width int) {
	divisor := matrix[row][col]

	for c := range width {
		matrix[row][c] /= divisor
	}
}

func eliminateColumn(matrix [][]float64, pivot, col, width int) {
	for row := range matrix {
		if row == pivot {
			continue
		}

		factor := matrix[row][col]

		for c := range width {
			matrix[row][c] -= factor * matrix[pivot][c]
		}
	}
}

func checkConsistency(matrix [][]float64, n int) error {
	for _, row := range matrix {
		allZero := true

		for col := range n {
			if row[col] != 0 {
				allZero = false
				break
			}
		}

		if allZero && (row[n] != 0 || row[n+1] != 0) {
			return fmt.Errorf("inconsistent equations")
		}
	}

	return nil
}

func extractSolution(matrix [][]float64, ids []string, pivotRows map[string]int, target string) (string, error) {
	n := len(ids)

	targetCol := sort.SearchStrings(ids, target)
	if targetCol == n || ids[targetCol] != target {
		return "", fmt.Errorf("target is underdetermined")
	}

	targetRow, ok := pivotRows[target]
	if !ok {
		return "", fmt.Errorf("target is underdetermined")
	}

	for col := range n {
		if pivotRows[ids[col]] == -1 && matrix[targetRow][col] != 0 {
			return "", fmt.Errorf("target is underdetermined")
		}
	}

	x := int(math.Round(matrix[targetRow][n]))
	y := int(math.Round(matrix[targetRow][n+1]))

	return fmt.Sprintf("%d,%d", x, y), nil
}

func solve(equations []*Equation, target string) (string, error) {
	ids := collectVariables(equations)
	matrix := buildMatrix(equations, ids)

	pivotRows := gaussianElimination(matrix, ids)
	if err := checkConsistency(matrix, len(ids)); err != nil {
		return "", err
	}

	return extractSolution(matrix, ids, pivotRows, target)
}
