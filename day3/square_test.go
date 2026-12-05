package main

import "testing"

func TestBuildSquare(t *testing.T) {
	tests := []struct {
		name string
		p    Position
		v    Vector
		want Square
	}{
		{
			name: "down from top left",
			p:    Position{col: 0, row: 0},
			v:    Vector{rowOffset: 5, colOffset: 0},
			want: Square{[4]Position{
				{col: 0, row: 0},
				{col: 0, row: 5},
				{col: 5, row: 5},
				{col: 5, row: 0},
			}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := buildSquare(tt.p, tt.v)
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
