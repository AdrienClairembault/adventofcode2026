package main

import (
	"strings"
	"testing"
)

func TestCountSquares(t *testing.T) {
	tests := []struct {
		name string
		rows []string
		want int
	}{
		{name: "big square", rows: []string{"#...#", ".....", ".....", ".....", "#...#"}, want: 1},
		{name: "medium square", rows: []string{".#..#", ".....", ".....", ".#..#", "....."}, want: 1},
		{name: "small square", rows: []string{".....", ".....", ".##..", ".##..", "....."}, want: 1},
		{name: "dense but still one square", rows: []string{"#.###", ".##.#", "##.##", ".#.#.", ".##.#"}, want: 1},
		{name: "nested squares", rows: []string{"#..#", ".##.", ".##.", "#..#"}, want: 2},
		{name: "shared border", rows: []string{"#...#", ".....", "..#.#", ".....", "#.#.#"}, want: 2},
		{name: "crossing borders", rows: []string{"#...#..", ".......", "..#...#", ".......", "#...#..", ".......", "..#...#"}, want: 2},
		{name: "two isolated squares", rows: []string{".##..", ".##.#", ".....", "#.##.", "..##."}, want: 2},
		{name: "square of squares", rows: []string{"#.#.#", ".....", "#.#.#", ".....", "#.#.#"}, want: 5},
		{name: "full forest", rows: []string{"#####", "#####", "#####", "#####", "#####"}, want: 30},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := strings.Join(tt.rows, "\n")
			forest, _ := parseInput(strings.NewReader(input))
			got := forest.countSquares()
			if got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}
