package main

import (
	"os"
	"strings"
)

const input_file = "input.txt"

func read_file() ([][]rune, error) {
	data_bytes, err := os.ReadFile(input_file)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(strings.Trim(string(data_bytes), "\n"), "\n")
	data := make([][]rune, len(lines))

	for i, line := range lines {
		line = strings.Trim(line, "\n")

		data[i] = []rune(line)
	}

	return data, nil
}
