package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	solvePart2()
}

func solvePart2() {
	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	totalJoltage := int64(0)

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		maxJoltage := find(line)
		totalJoltage += maxJoltage
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error scanning file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Total: %d", totalJoltage)
}

func find(bank string) int64 {
	if len(bank) < 12 {
		return 0
	}

	selected := make([]byte, 0, 12)
	startIdx := 0

	for len(selected) < 12 {
		remainingNeeded := 12 - len(selected)
		maxSearchIdx := len(bank) - remainingNeeded + 1
		maxDigit := byte('0')
		maxDigitIdx := startIdx

		for i := startIdx; i < maxSearchIdx; i++ {
			if bank[i] > maxDigit {
				maxDigit = bank[i]
				maxDigitIdx = i
			}
		}

		selected = append(selected, maxDigit)
		startIdx = maxDigitIdx + 1
	}

	result := int64(0)
	for _, digit := range selected {
		result = result*10 + int64(digit-'0')
	}

	return result
}
