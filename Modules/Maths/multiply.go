package maths

func (Real) mult(a, b int) int {
	return a * b
}

type Rational struct {
	Numbers
	Numerator   int
	Denomenator int
}