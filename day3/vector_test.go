package main

import "testing"

func TestTurnCounterClockwise(t *testing.T) {
	tests := []struct {
		name string
		v    Vector
		want Vector
	}{
		{
			name: "down vector",
			v:    Vector{rowOffset: 3, colOffset: 0},
			want: Vector{rowOffset: 0, colOffset: 3},
		},
		{
			name: "left vector",
			v:    Vector{rowOffset: 0, colOffset: -2},
			want: Vector{rowOffset: 2, colOffset: 0},
		},
		{
			name: "right vector",
			v:    Vector{rowOffset: 0, colOffset: 4},
			want: Vector{rowOffset: -4, colOffset: 0},
		},
		{
			name: "up vector",
			v:    Vector{rowOffset: -4, colOffset: 0},
			want: Vector{rowOffset: 0, colOffset: -4},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.v.turnCounterClockwise()
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
