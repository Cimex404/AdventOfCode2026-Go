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
		data[i] = []rune(line)
	}

	return data, err
}

func read_file2() ([][]rune, error) {
	data_bytes, err := os.ReadFile(input_file)
	if err != nil {
		return nil, err
	}

	line := strings.ReplaceAll(string(data_bytes), "\n", "")

	data := make([][]rune, 1)
	data[0] = []rune(line)

	return data, err
}
