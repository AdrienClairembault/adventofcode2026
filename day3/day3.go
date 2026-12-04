// https://adventofcode.com/2026/day/3
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
)

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	forest, err := parseInput(file)
	file.Close()
	if err != nil {
		log.Fatal(err)
	}

	// Part 1
	fmt.Printf("Solution for part 1: %d.\n", forest.countSquares())
}

// A Forest contains trees at specific positions.
type Forest struct {
	// True if there is a tree at the given row and col.
	trees [][]bool
}

// parseInput scans the input and turns it into a forest structure.
// To be valid, the input must contain only "#", "." and line breaks.
// The resulting forest must be a square.
func parseInput(reader io.Reader) (Forest, error) {
	var trees [][]bool
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		var forestRow []bool
		line := scanner.Text()

		for _, char := range line {
			switch char {
			case '.':
				forestRow = append(forestRow, false)
			case '#':
				forestRow = append(forestRow, true)
			default:
				return Forest{}, fmt.Errorf("invalid char in input: %c", char)
			}
		}

		trees = append(trees, forestRow)
	}

	if err := scanner.Err(); err != nil {
		return Forest{}, err
	}

	for _, forestRow := range trees {
		if len(forestRow) != len(trees) {
			return Forest{}, errors.New("the map must be a square")
		}
	}

	return Forest{trees: trees}, nil
}

// countSquares returns the number of squares delimited by 4 trees in a forest.
func (f Forest) countSquares() int {
	n := 0

	for row, forestRow := range f.trees {
		// Stop if we reached the last row as no more squares can be found.
		if row == len(f.trees)-1 {
			return n
		}

		for col, hasTree := range forestRow {
			if !hasTree {
				continue
			}

			otherRows := f.findTreesSouthOf(row, col)
			for _, otherRow := range otherRows {
				if f.isLeftSegmentOfSquare(row, otherRow, col) {
					n++
				}
			}
		}
	}

	return n
}

// findTreesSouthOf returns the rows of any trees south of the given position.
func (f Forest) findTreesSouthOf(row, col int) []int {
	var rows []int

	for otherRow := row + 1; otherRow < len(f.trees); otherRow++ {
		if f.trees[otherRow][col] {
			rows = append(rows, otherRow)
		}
	}

	return rows
}

// isLeftSegmentOfSquare reports whether a segment starting from a north row and
// descending to a south row at the given col is the left segment of a square of
// trees.
func (f Forest) isLeftSegmentOfSquare(northRow, southRow, col int) bool {
	side := southRow - northRow

	rightSegmentCol := col + side

	// If the potential square would be out of the forest, it can't exist
	if rightSegmentCol >= len(f.trees) {
		return false
	}

	return f.trees[northRow][rightSegmentCol] &&
		f.trees[southRow][rightSegmentCol]
}
