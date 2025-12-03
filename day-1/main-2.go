package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main2() {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input file: %v\n", err)
		os.Exit(1)
	}

	lines := strings.Split(strings.TrimSpace(string(input)), "\n")
	position := 50
	totalZeroHits := 0

	for _, line := range lines {
		direction := line[0]
		val, err := strconv.Atoi(line[1:])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error parsing line %s: %v\n", line, err)
			continue
		}

		delta := val
		if direction == 'L' {
			delta = -val
		}

		newPos, zeros := countZeros(position, delta)
		totalZeroHits += zeros
		position = newPos
	}

	fmt.Printf("Final position: %d\n", position)
	fmt.Printf("Total times pointing at 0: %d\n", totalZeroHits)
}

func countZeros(pos int, delta int) (int, int) {
	target := pos + delta
	zeros := 0

	if delta > 0 {
		firstZero := 100 - pos
		if delta >= firstZero {
			zeros = 1 + (delta-firstZero)/100
		}
	} else if delta < 0 {
		distance := -delta
		if pos > 0 && distance >= pos {
			zeros = 1 + (distance-pos)/100
		} else if pos == 0 && distance >= 100 {
			zeros = distance / 100
		}
	}

	finalPos := ((target % 100) + 100) % 100

	if finalPos == 0 && zeros == 0 {
		zeros = 1
	}

	return finalPos, zeros
}
