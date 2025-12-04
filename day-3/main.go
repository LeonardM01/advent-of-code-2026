package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input file: %v", err)
		os.Exit(1)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	totalJoltage := 0

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		maxJoltage := 0

		for i := 0; i < len(line); i++ {
			for j := i + 1; j < len(line); j++ {
				tensDigit := int(line[i] - '0')
				onesDigit := int(line[j] - '0')
				joltage := tensDigit*10 + onesDigit

				if joltage > maxJoltage {
					maxJoltage = joltage
				}
			}
		}
		totalJoltage += maxJoltage
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error scanning file: %v", err)
		os.Exit(1)
	}

	fmt.Printf("Total: %d", totalJoltage)
}
