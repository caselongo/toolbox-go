package toolbox

import (
	"math"
)

type Point struct {
	X float64
	Y float64
}

func PointToLineDistance(p1, p2, p3 Point) float64 {
	// Line coefficients for Ax + By + C = 0
	A := p1.Y - p2.Y
	B := p2.X - p1.X
	C := p1.X*p2.Y - p2.X*p1.Y

	// numerator: absolute value of A*x3 + B*y3 + C
	numerator := math.Abs(A*p3.X + B*p3.Y + C)

	// denominator: sqrt(A^2 + B^2)
	denominator := math.Hypot(A, B) // equivalent to math.Sqrt(A*A + B*B)

	// handle degenerate case where p1 == p2 (line is a point)
	if denominator == 0 {
		return math.Hypot(p3.X-p1.X, p3.Y-p1.Y)
	}

	return numerator / denominator
}
