package main

import (
	"os"
	"strings"
)

const input_file = "input.txt"

func read_file() (string, error) {
	data_bytes, err := os.ReadFile(input_file)
	if err != nil {
		return "", err
	}

	data := strings.Trim(string(data_bytes), " \n\t")

	return data, err
}
