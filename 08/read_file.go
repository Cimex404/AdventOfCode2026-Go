package main

import (
	"os"
	"strconv"
	"strings"
)

const input_file = "input.txt"

func parse_line(data *Config, line string) error {
	tokens := strings.Split(line, " ")

	var err error

	if strings.Contains(line, "Seed") {
		if len(tokens) != 2 {
			return ErrParse
		}

		data.seed = []rune(tokens[1])
	} else if strings.Contains(line, "Password start") {
		if len(tokens) != 3 {
			return ErrParse
		}

		data.start, err = strconv.Atoi(tokens[2])
		if err != nil {
			return err
		}
	} else if strings.Contains(line, "Password length") {
		if len(tokens) != 3 {
			return ErrParse
		}

		data.length, err = strconv.Atoi(tokens[2])
		if err != nil {
			return err
		}
	}

	return nil
}

func read_file() (*Config, error) {
	data_bytes, err := os.ReadFile(input_file)
	if err != nil {
		return nil, err
	}

	data := &Config{}

	lines := strings.Split(string(data_bytes), "\n")
	for _, line := range lines {
		err := parse_line(data, line)
		if err != nil {
			return nil, err
		}
	}

	return data, nil
}
