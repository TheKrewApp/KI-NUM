package methods

import (
	"math"

	"github.com/kopytkg/golog"
)

func TestF(x float64) float64 {
	return math.Pow(x, 2) * math.Sin(x)
}

func MidpointRule(f func(x float64) float64, a float64, b float64, n int) *float64 {
	if n < 1 {
		golog.Error("Unsupported value for n. Must be n >= 1.")
		return nil
	}

	h := (b - a) / float64(n)
	sum := 0.0
	for i := 1; i <= n; i++ {
		sum += f(a + (h * float64(i)) - (h / 2))
	}
	aprox := h * sum
	return &aprox
}
