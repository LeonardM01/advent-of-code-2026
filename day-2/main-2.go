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

	inputStr := strings.TrimSpace(string(input))
	inputArray := strings.Split(inputStr, ",")
	total := 0

	for _, strNum := range inputArray {
		rangeArray := strings.Split(strNum, "-")
		start, _ := strconv.Atoi(rangeArray[0])
		end, _ := strconv.Atoi(rangeArray[1])

		for i := start; i <= end; i++ {
			s := strconv.Itoa(i)
			length := len(s)

			for patternLen := 1; patternLen <= length/2; patternLen++ {
				if length%patternLen != 0 {
					continue
				}

				pattern := s[:patternLen]
				repeated := strings.Repeat(pattern, length/patternLen)

				if repeated == s {
					total += i
					break
				}
			}
		}
	}

	fmt.Println(total)
}
