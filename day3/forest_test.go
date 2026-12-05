package main

import (
	"strings"
	"testing"
)

func TestCountSquares(t *testing.T) {
	tests := []struct {
		name    string
		rows    []string
		rotated bool
		want    int
	}{
		{name: "big square", rows: []string{"#...#", ".....", ".....", ".....", "#...#"}, rotated: false, want: 1},
		{name: "medium square", rows: []string{".#..#", ".....", ".....", ".#..#", "....."}, rotated: false, want: 1},
		{name: "small square", rows: []string{".....", ".....", ".##..", ".##..", "....."}, rotated: false, want: 1},
		{name: "dense but still one square", rows: []string{"#.###", ".##.#", "##.##", ".#.#.", ".##.#"}, rotated: false, want: 1},
		{name: "nested squares", rows: []string{"#..#", ".##.", ".##.", "#..#"}, rotated: false, want: 2},
		{name: "shared border", rows: []string{"#...#", ".....", "..#.#", ".....", "#.#.#"}, rotated: false, want: 2},
		{name: "crossing borders", rows: []string{"#...#..", ".......", "..#...#", ".......", "#...#..", ".......", "..#...#"}, rotated: false, want: 2},
		{name: "two isolated squares", rows: []string{".##..", ".##.#", ".....", "#.##.", "..##."}, rotated: false, want: 2},
		{name: "square of squares", rows: []string{"#.#.#", ".....", "#.#.#", ".....", "#.#.#"}, rotated: false, want: 5},
		{name: "full forest", rows: []string{"#####", "#####", "#####", "#####", "#####"}, rotated: false, want: 30},
		{name: "one square rotated", rows: []string{".#...", "....#", ".....", "#....", "...#."}, rotated: true, want: 1},
		{name: "full forest, allow rotated", rows: []string{"#######", "#######", "#######", "#######", "#######", "#######", "#######"}, rotated: true, want: 196},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := strings.Join(tt.rows, "\n")
			forest, _ := newForest(strings.NewReader(input))
			got := forest.countSquares(tt.rotated)
			if got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestFindDownVectors(t *testing.T) {
	tests := []struct {
		name string
		p    Position
		want []Vector
	}{
		{
			name: "from top left row",
			p:    Position{row: 0, col: 0},
			want: []Vector{
				{rowOffset: 1, colOffset: 0},
				{rowOffset: 2, colOffset: 0},
				{rowOffset: 3, colOffset: 0},
				{rowOffset: 4, colOffset: 0},
			},
		},
		{
			name: "from middle of the map",
			p:    Position{row: 2, col: 2},
			want: []Vector{
				{rowOffset: 1, colOffset: 0},
				{rowOffset: 2, colOffset: 0},
			},
		},
	}

	testInput := strings.Join([]string{
		"#...#",
		".....",
		".....",
		".....",
		"#...#",
	}, "\n")
	testForest, _ := newForest(strings.NewReader(testInput))

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := testForest.findDownVectors(tt.p)
			if !vectorEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFindVectorsClockwise(t *testing.T) {
	tests := []struct {
		name string
		p    Position
		want []Vector
	}{
		{
			name: "from top left row",
			p:    Position{row: 0, col: 0},
			want: []Vector{
				{rowOffset: 1, colOffset: 0},
				{rowOffset: 2, colOffset: 0},
				{rowOffset: 3, colOffset: 0},
				{rowOffset: 4, colOffset: 0},
			},
		},
		{
			name: "from middle of the map",
			p:    Position{row: 2, col: 2},
			want: []Vector{
				{rowOffset: 1, colOffset: 0},
				{rowOffset: 2, colOffset: 0},
				{rowOffset: 1, colOffset: -1},
				{rowOffset: 2, colOffset: -1},
				{rowOffset: 1, colOffset: -2},
				{rowOffset: 2, colOffset: -2},
			},
		},
	}

	testInput := strings.Join([]string{
		"#...#",
		".....",
		".....",
		".....",
		"#...#",
	}, "\n")
	testForest, _ := newForest(strings.NewReader(testInput))

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := testForest.findVectorsClockwise(tt.p)
			if !vectorEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsSquareOfTrees(t *testing.T) {
	tests := []struct {
		name string
		s    Square
		want bool
	}{
		{
			name: "valid square",
			s: Square{[4]Position{
				{col: 0, row: 0},
				{col: 0, row: 4},
				{col: 4, row: 4},
				{col: 4, row: 0},
			}},
			want: true,
		},
		{
			name: "out of bounds",
			s: Square{[4]Position{
				{col: -10, row: -10},
				{col: -10, row: 10},
				{col: 10, row: 10},
				{col: 10, row: -10},
			}},
			want: false,
		},
		{
			name: "no trees",
			s: Square{[4]Position{
				{col: 1, row: 1},
				{col: 1, row: 3},
				{col: 3, row: 3},
				{col: 3, row: 1},
			}},
			want: false,
		},
		{
			name: "one tree",
			s: Square{[4]Position{
				{col: 0, row: 0},
				{col: 0, row: 3},
				{col: 3, row: 3},
				{col: 3, row: 0},
			}},
			want: false,
		},
	}

	testInput := strings.Join([]string{
		"#...#",
		".....",
		".....",
		".....",
		"#...#",
	}, "\n")
	testForest, _ := newForest(strings.NewReader(testInput))

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := testForest.isSquareOfTrees(tt.s)
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func vectorEqual(a, b []Vector) bool {
	if len(a) != len(b) {
		return false
	}
	for i, v := range a {
		if v != b[i] {
			return false
		}
	}
	return true
}
