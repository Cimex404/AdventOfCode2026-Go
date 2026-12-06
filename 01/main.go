package main

import (
	"fmt"
	"math"
	"strconv"
)

const (
	RED    = "\033[31m"
	GREEN  = "\033[32m"
	NORMAL = "\033[0m"
)

type inventory struct {
	key string
	val uint16
}

func main() {
	data, err := read_file()
	if err != nil {
		fmt.Printf("%sERROR: Failed to read file.\n%s", RED, NORMAL)
		return
	}

	ids := create_id_map(data)

	//	SOLUTION
	solution, err := solve(ids)
	if err != nil {
		fmt.Printf("%sERROR: Failed to solve.\n%s", RED, NORMAL)
		return
	}

	fmt.Printf("%sSOLUTION:\t%v\n%s", GREEN, solution, NORMAL)

	//	SOLUTION 2
	solution, err = solve2(ids)
	if err != nil {
		fmt.Printf("%sERROR: Failed to solve.\n%s", RED, NORMAL)
		return
	}

	fmt.Printf("%sSOLUTION 2:\t%v\n%s", GREEN, solution, NORMAL)
}

func create_id_map(data []string) map[string]uint16 {
	ids := make(map[string]uint16)

	for _, id := range data {
		if id != "" {
			ids[id]++
		}
	}

	return ids
}

func solve(ids map[string]uint16) (int, error) {
	top := make([]inventory, 3)

	for id, count := range ids {
		entry := inventory{key: id, val: count}

		if count > top[0].val {
			top[2], top[1], top[0] = top[1], top[0], entry
		} else if count > top[1].val {
			top[2], top[1] = top[1], entry
		} else if count > top[2].val {
			top[2] = entry
		}
	}

	solution := 1

	for _, entry := range top {
		n, err := strconv.Atoi(entry.key)
		if err != nil {
			return 0, err
		}

		solution *= n
	}

	return solution, nil
}

func solve2(ids map[string]uint16) (int, error) {
	bottom := make([]inventory, 3)

	bottom[0].val = math.MaxUint16
	bottom[1].val = math.MaxUint16
	bottom[2].val = math.MaxUint16

	for id, count := range ids {
		entry := inventory{key: id, val: count}

		if count < bottom[0].val {
			bottom[2], bottom[1], bottom[0] = bottom[1], bottom[0], entry
		} else if count < bottom[1].val {
			bottom[2], bottom[1] = bottom[1], entry
		} else if count < bottom[2].val {
			bottom[2] = entry
		}
	}

	solution := 1

	for _, entry := range bottom {
		n, err := strconv.Atoi(entry.key)
		if err != nil {
			return 0, err
		}

		solution *= n
	}

	return solution, nil
}
