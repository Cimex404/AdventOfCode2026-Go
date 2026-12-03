package main

import (
	"os"
	"strings"
)

const input_file = "input.txt"

func read_file() ([]rune, error) {
	data_bytes, err := os.ReadFile(input_file)
	if err != nil {
		return []rune{}, err
	}

	data := strings.Trim(string(data_bytes), " \n\t")

	instructions := []rune(data)

	return instructions, err
}
