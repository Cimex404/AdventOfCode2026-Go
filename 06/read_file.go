package main

import (
	"os"
	"strings"
)

const input_file = "input.txt"

func read_file() ([]*Node, error) {
	data_bytes, err := os.ReadFile(input_file)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(strings.Trim(string(data_bytes), "\n"), "\n")
	data := make([]*Node, len(lines))

	for i, line := range lines {
		s := strings.Split(line, "-")

		data[i] = &Node{
			id:        s[0],
			neighbors: strings.Split(s[1], ","),
		}
	}

	return data, nil
}
