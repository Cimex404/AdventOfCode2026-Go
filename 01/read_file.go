package main

import (
	"os"
	"strings"
)

const input_file = "input.txt"

func read_file() ([]string, error) {
	data_bytes, err := os.ReadFile(input_file)
	if err != nil {
		return []string{}, err
	}

	data := string(data_bytes)

	return strings.Split(data, "\n"), err
}
