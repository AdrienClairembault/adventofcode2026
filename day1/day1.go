package main

import (
	"bufio"
	"cmp"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
)

// Goal: Analyze your list of IDs. What do you get if you multiply together the
// three IDs which appear most often?
// Then, what do you get if you multiply together the three IDs which appear
// least often?
func main() {
	input, err := getInput()
	if err != nil {
		log.Fatal(err)
	}

	occurrences := countOccurrences(input)
	sortedInput := sortInputByOccurrences(occurrences)

	length := len(sortedInput)
	if length < 3 {
		log.Fatal("input has fewer than 3 distinct values")
	}

	// Part 1
	fmt.Printf(
		"The three IDs that appear most often are %d, %d and %d.\n",
		sortedInput[0],
		sortedInput[1],
		sortedInput[2],
	)
	solution1 := sortedInput[0] * sortedInput[1] * sortedInput[2]
	fmt.Printf("Solution for part 1: %d.\n", solution1)

	// Part 2
	fmt.Printf(
		"The three IDs that appear least often are %d, %d and %d.\n",
		sortedInput[length-1],
		sortedInput[length-2],
		sortedInput[length-3],
	)
	solution2 := sortedInput[length-1] * sortedInput[length-2] * sortedInput[length-3]
	fmt.Printf("Solution for part 2: %d.\n", solution2)
}

func getInput() ([]int, error) {
	file, err := os.Open("input.txt")
	if err != nil {
		return nil, err
	}
	defer file.Close()

	// We expect a somewhat big input so let's start at 2000 for the capacity
	input := make([]int, 0, 2000)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		currentNumber, err := strconv.Atoi(scanner.Text())
		if err != nil {
			return nil, err
		}
		input = append(input, currentNumber)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return input, nil
}

func countOccurrences(input []int) map[int]int {
	// We expect about 500 unique values so let's use it as the default capacity
	occurrences := make(map[int]int, 500)

	for _, number := range input {
		occurrences[number]++
	}

	return occurrences
}

func sortInputByOccurrences(occurrences map[int]int) []int {
	return slices.SortedFunc(maps.Keys(occurrences), func(a, b int) int {
		return cmp.Or(
			cmp.Compare(occurrences[b], occurrences[a]),
			cmp.Compare(a, b), // Break possible ties
		)
	})
}
