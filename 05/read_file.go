package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const input_file = "input.txt"

func read_file() ([]*Operation, error) {
	data_bytes, err := os.ReadFile(input_file)
	if err != nil {
		return nil, err
	}

	tokens := strings.Fields(string(data_bytes))
	operations := make([]*Operation, 0, len(tokens))

	for _, token := range tokens {
		op := strings.Trim(token, "[]")

		k := OpAc_Num
		n := 0
		r := 0

		switch {
		case strings.Contains(op, "->"):
			k = OpAc_Replace
			parts := strings.SplitN(op, "->", 2)

			n, err = strconv.Atoi(parts[0])
			if err != nil {
				return nil, fmt.Errorf("%sERROR: Invalid number in %q: %w\n%s", RED, token, err, NORMAL)
			}

			r, err = strconv.Atoi(parts[1])
			if err != nil {
				return nil, fmt.Errorf("%sERROR: Invalid replacement in %q: %w\n%s", RED, token, err, NORMAL)
			}

		case strings.HasPrefix(op, "*"):
			k = OpAc_Times
			n, err = strconv.Atoi(strings.TrimPrefix(op, "*"))

		case strings.HasPrefix(op, "/"):
			k = OpAc_Div
			n, err = strconv.Atoi(strings.TrimPrefix(op, "/"))

		case op == "oct":
			k = OpAc_Oct

		case op == "bksp":
			k = OpAc_Bksp

		default:
			n, err = strconv.Atoi(op)
		}

		if err != nil {
			return nil, fmt.Errorf("%sERROR: Invalid operation %q: %w\n%s", RED, token, err, NORMAL)
		}

		operations = append(operations, &Operation{
			kind:    k,
			number:  n,
			replace: r,
		})
	}

	return operations, nil
}
