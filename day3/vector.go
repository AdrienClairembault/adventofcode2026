package main

type Vector struct {
	colOffset int
	rowOffset int
}

func (v Vector) turnCounterClockwise() Vector {
	return Vector{colOffset: v.rowOffset, rowOffset: v.colOffset * -1}
}
