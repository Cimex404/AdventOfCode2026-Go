package main

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	RED          = "\033[31m"
	GREEN        = "\033[32m"
	NORMAL       = "\033[0m"
	OpAc_Num int = iota
	OpAc_Times
	OpAc_Div
	OpAc_Replace
	OpAc_Oct
	OpAc_Bksp
)

type Operation struct {
	kind    int
	number  int
	replace int
}

func main() {
	operations, err := read_file()
	if err != nil {
		fmt.Printf("%sERROR: Failed to read file.\n%s", RED, NORMAL)
		return
	}

	//	SOLUTION
	solution := solve(operations, exec, 3)
	fmt.Printf("%sSOLUTION:\t%v\n%s", GREEN, solution, NORMAL)

	//	SOLUTION2
	solution = solve(operations, exec2, 0)
	fmt.Printf("%sSOLUTION 2:\t%v\n%s", GREEN, solution, NORMAL)
}

func exec(dial int, operation *Operation) int {
	switch operation.kind {
	case OpAc_Num:
		dial = 10*dial + operation.number
	case OpAc_Times:
		dial = dial * operation.number
	case OpAc_Div:
		dial = dial / operation.number
	case OpAc_Replace:
		dial_str := strconv.Itoa(dial)
		n := strconv.Itoa(operation.number)
		r := strconv.Itoa(operation.replace)

		dial, _ = strconv.Atoi(
			strings.ReplaceAll(dial_str, n, r),
		)
	case OpAc_Oct:
		dial, _ = strconv.Atoi(strconv.FormatInt(int64(dial), 8))
	case OpAc_Bksp:
		dial = dial / 10
	}

	return dial
}

func exec2(dial int, operation *Operation) int {
	result := exec(dial, operation)

	if result < 0 || result > 9999 {
		return dial
	}

	return result
}

func solve(
	operations []*Operation,
	exec func(int, *Operation) int,
	op_count int,
) uint {
	var solution uint
	visited := map[int]bool{0: true}
	frontier := []int{0}

	for presses := 0; len(frontier) > 0; presses++ {
		if op_count > 0 && presses >= op_count {
			break
		}

		var next []int

		for _, dial := range frontier {
			for _, op := range operations {
				result := exec(dial, op)

				if !visited[result] {
					visited[result] = true
					solution += uint(result)
					next = append(next, result)
				}
			}
		}

		frontier = next
	}

	return solution
}
