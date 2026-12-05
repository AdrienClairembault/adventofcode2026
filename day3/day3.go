// https://adventofcode.com/2026/day/3
package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	forest, err := newForest(file)
	file.Close()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Solution for part 1: %d.\n", forest.countSquares(false))
	fmt.Printf("Solution for part 2: %d.\n", forest.countSquares(true))
}
