package maths

import "fmt"

type Numbers struct {
	Real int
	Img  int
}

func (n Numbers) Display() {
	fmt.Printf("Real: %d, Img: %d\n", n.Real, n.Img)
}

type Real struct {
	Numbers
}

func (Real) Add(a, b int) int { return a + b }
func (Real) Sub(a, b int) int { return a - b }
func (r Real) String() string {
	return fmt.Sprintf("Real: %d", r.Real)
} 

type Imaginary struct {
	Numbers
}

func (Imaginary) Add(r1, i1, r2, i2 int) (int, int) {
	return r1 + r2, i1 + i2
}

func (Imaginary) Sub(r1, i1, r2, i2 int) (int, int) {
	return r1 - r2, i1 - i2
}

func (r Imaginary) String() string {
	return fmt.Sprintf("Real:%d, Img:%d", r.Real, r.Img)
}