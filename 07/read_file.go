package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

const input_file = "input.txt"

func read_file() ([]*Equation, error) {
	file, err := os.Open(input_file)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var equations []*Equation
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		eq, err := parse_equation(line)
		if err != nil {
			return nil, err
		}

		equations = append(equations, eq)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return equations, nil
}

func parse_equation(line string) (*Equation, error) {
	switch {
	case strings.Contains(line, "is at"):
		var id string
		var x, y float64
		if _, err := fmt.Sscanf(line, "%s is at %f,%f", &id, &x, &y); err != nil {
			return nil, err
		}

		return &Equation{coeffs: map[string]float64{id: 1}, x: x, y: y}, nil

	case strings.Contains(line, "from"):
		var id, anchor string
		var dx, dy float64
		if _, err := fmt.Sscanf(line, "%s is %f,%f from %s", &id, &dx, &dy, &anchor); err != nil {
			return nil, err
		}

		return &Equation{coeffs: map[string]float64{id: 1, anchor: -1}, x: dx, y: dy}, nil

	case strings.Contains(line, "is between"):
		var id, a, b string
		if _, err := fmt.Sscanf(line, "%s is between %s and %s", &id, &a, &b); err != nil {
			return nil, err
		}

		return &Equation{coeffs: map[string]float64{id: 2, a: -1, b: -1}}, nil

	default:
		return nil, fmt.Errorf("unknown instruction: %s", line)
	}
}
