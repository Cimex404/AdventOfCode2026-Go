package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const input_file = "input.txt"

func readPlacement(line string) (any, error) {
	data := &Placement{}

	tokens := strings.Split(line, " ")
	if len(tokens) != 4 {
		return nil, ErrTokenCountMismatch
	}

	position := strings.Split(tokens[3], ",")
	if len(position) != 2 {
		return nil, ErrTokenCountMismatch
	}

	data.id = tokens[0]
	data.x, _ = strconv.Atoi(position[0])
	data.y, _ = strconv.Atoi(position[1])

	return data, nil
}

func readOffset(line string) (any, error) {
	data := &Offset{}

	tokens := strings.Split(line, " ")
	if len(tokens) != 5 {
		return nil, ErrTokenCountMismatch
	}

	position := strings.Split(tokens[2], ",")
	if len(position) != 2 {
		return nil, ErrTokenCountMismatch
	}

	data.id = tokens[0]
	data.anchor = tokens[4]
	data.offset_x, _ = strconv.Atoi(position[0])
	data.offset_y, _ = strconv.Atoi(position[1])

	return data, nil
}

func readBetween(line string) (any, error) {
	data := &Between{}

	tokens := strings.Split(line, " ")
	if len(tokens) != 6 {
		return nil, ErrTokenCountMismatch
	}

	data.id = tokens[0]
	data.anchor1 = tokens[3]
	data.anchor2 = tokens[5]

	return data, nil
}

func read_file() (*Queue[any], []any, error) {
	data_bytes, err := os.ReadFile(input_file)
	if err != nil {
		return nil, nil, err
	}

	lines := strings.Split(string(data_bytes), "\n")
	data := NewQueue[any]()
	inst := make([]any, 0)
	var parse_line func(string) (any, error)

	for _, line := range lines {
		if line == "" {
			continue
		}

		switch {
		case strings.Contains(line, "is at"):
			parse_line = readPlacement
		case strings.Contains(line, "is between"):
			parse_line = readBetween
		case strings.Contains(line, "from"):
			parse_line = readOffset
		default:
			return nil, nil, fmt.Errorf("unrecognized line: %q", line)
		}

		in, err := parse_line(line)
		if err != nil {
			return nil, nil, fmt.Errorf("line %q: %w", line, err)
		}

		data.Enqueue(in)
		inst = append(inst, in)
	}

	return data, inst, nil
}
