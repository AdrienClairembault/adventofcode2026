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

// https://adventofcode.com/2026/day/1
func main() {
	input, err := readAndParseInput()
	if err != nil {
		log.Fatal(err)
	}

	occurrences := countOccurrences(input)
	sortedIDs := sortByOccurrences(occurrences)

	numberOfIDs := len(sortedIDs)
	if numberOfIDs < 3 {
		log.Fatal("input has fewer than 3 distinct values")
	}

	// Part 1
	fmt.Printf(
		"The three IDs that appear most often are %d, %d and %d.\n",
		sortedIDs[0],
		sortedIDs[1],
		sortedIDs[2],
	)
	solution1 := sortedIDs[0] * sortedIDs[1] * sortedIDs[2]
	fmt.Printf("Solution for part 1: %d.\n", solution1)

	// Part 2
	fmt.Printf(
		"The three IDs that appear least often are %d, %d and %d.\n",
		sortedIDs[numberOfIDs-1],
		sortedIDs[numberOfIDs-2],
		sortedIDs[numberOfIDs-3],
	)
	solution2 := sortedIDs[numberOfIDs-1] * sortedIDs[numberOfIDs-2] * sortedIDs[numberOfIDs-3]
	fmt.Printf("Solution for part 2: %d.\n", solution2)
}

func readAndParseInput() ([]int, error) {
	file, err := os.Open("input.txt")
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var input []int

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		number, err := strconv.Atoi(scanner.Text())
		if err != nil {
			return nil, err
		}
		input = append(input, number)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return input, nil
}

func countOccurrences(input []int) map[int]int {
	occurrences := make(map[int]int)

	for _, number := range input {
		occurrences[number]++
	}

	return occurrences
}

func sortByOccurrences(occurrences map[int]int) []int {
	return slices.SortedFunc(maps.Keys(occurrences), func(a, b int) int {
		return cmp.Or(
			cmp.Compare(occurrences[b], occurrences[a]),
			cmp.Compare(a, b), // Break possible ties
		)
	})
}
