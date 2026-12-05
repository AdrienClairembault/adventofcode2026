package main

type Square struct {
	points [4]Position
}

func buildSquare(p Position, v Vector) Square {
	p2 := Position{col: p.col + v.colOffset, row: p.row + v.rowOffset}

	v2 := v.turnCounterClockwise()
	p3 := Position{col: p2.col + v2.colOffset, row: p2.row + v2.rowOffset}

	v3 := v2.turnCounterClockwise()
	p4 := Position{col: p3.col + v3.colOffset, row: p3.row + v3.rowOffset}

	return Square{[4]Position{p, p2, p3, p4}}
}
