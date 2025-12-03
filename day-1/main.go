package main

func main() {
	main2()
	// input, err := os.ReadFile("input.txt")
	// if err != nil {
	// 	fmt.Fprintf(os.Stderr, "Error reading input file: %v\n", err)
	// 	os.Exit(1)
	// }

	// inputStr := strings.TrimSpace(string(input))
	// numberArray := strings.Split(inputStr, "\n")
	// currentPosition := 50
	// hitZero := 0

	// for i, line := range numberArray {
	// 	if strings.Contains(line, "L") {
	// 		val, err := strconv.Atoi(strings.Split(line, "L")[1])

	// 		if err != nil {
	// 			fmt.Fprintf(os.Stderr, "Error converting number: %v\n", err)
	// 			continue
	// 		}

	// 		relativePosition := -val
	// 		currentPosition += relativePosition

	// 		currentPosition = keepUnder99(currentPosition)

	// 		if currentPosition == 0 {
	// 			hitZero++
	// 		}

	// 		i++
	// 	} else if strings.Contains(line, "R") {
	// 		val, err := strconv.Atoi(strings.Split(line, "R")[1])

	// 		if err != nil {
	// 			fmt.Fprintf(os.Stderr, "Error converting number: %v\n", err)
	// 			continue
	// 		}

	// 		relativePosition := val
	// 		currentPosition += relativePosition

	// 		currentPosition = keepUnder99(currentPosition)

	// 		if currentPosition == 0 {
	// 			hitZero++
	// 		}

	// 		i++
	// 	}
	// }

	// fmt.Printf("\nFinal position: %d\n", currentPosition)
	// fmt.Printf("Hit zero: %d\n", hitZero)
}

// func keepUnder99(position int) int {
// 	fmt.Println("Checking position:", position)
// 	if position < 0 {
// 		position = 100 + position
// 		return keepUnder99(position)
// 	} else if position > 99 {
// 		position = position - 100
// 		return keepUnder99(position)
// 	}

// 	return position
// }
