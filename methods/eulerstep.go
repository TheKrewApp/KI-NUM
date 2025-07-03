package methods

import (
	"num/vector"

	"github.com/kopytkg/golog"
)

func EulerStep(f func(float64, float64) float64, x0, y0, h float64, n int) vector.Vector2 {
	if n < 1 {
		golog.Error("Number of steps n must be >= 1.")
		return nil
	}
	ys := make(vector.Vector2, n+1)
	ys[0] = y0
	x := x0
	y := y0
	for i := 1; i <= n; i++ {
		y = y + h*f(x, y)
		x = x + h
		ys[i] = y
	}
	return ys
}
