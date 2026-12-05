package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
)

type Forest struct {
	// True if there is a tree at the given row and col.
	trees [][]bool
}

// newForest scans the reader and turns it into a forest structure.
// To be valid, the input must contain only "#", "." and line breaks.
// The resulting forest must be a square.
func newForest(reader io.Reader) (Forest, error) {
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
func (f Forest) countSquares(includeRotated bool) int {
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

			p := Position{row: row, col: col}
			var vectors []Vector
			if includeRotated {
				vectors = f.findVectorsClockwise(p)
			} else {
				vectors = f.findDownVectors(p)
			}

			for _, vector := range vectors {
				if f.isSquareOfTrees(buildSquare(p, vector)) {
					n++
				}
			}
		}
	}

	return n
}

func (f Forest) findDownVectors(p Position) []Vector {
	var vectors []Vector

	for rowOffset := 1; rowOffset+p.row < len(f.trees); rowOffset++ {
		vectors = append(vectors, Vector{rowOffset: rowOffset, colOffset: 0})
	}

	return vectors
}

func (f Forest) findVectorsClockwise(p Position) []Vector {
	var vectors []Vector

	for colOffset := 0; p.col+colOffset >= 0; colOffset-- {
		for rowOffset := 1; rowOffset+p.row < len(f.trees); rowOffset++ {
			vectors = append(vectors, Vector{rowOffset: rowOffset, colOffset: colOffset})
		}
	}

	return vectors
}

func (f Forest) isSquareOfTrees(s Square) bool {
	for _, p := range s.points {
		isOutOfBound := p.row < 0 ||
			p.row >= len(f.trees) ||
			p.col < 0 ||
			p.col >= len(f.trees[p.row])
		if isOutOfBound || !f.trees[p.row][p.col] {
			return false
		}
	}

	return true
}
