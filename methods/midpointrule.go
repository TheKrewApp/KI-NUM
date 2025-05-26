package methods

import "math"

func TestF(x float64) float64 {
	return math.Pow(x, 2) * math.Sin(x)
}

/*
 * a - lower limit of integration
 * b - upper limit of integration
 * n - number of subintervals ( n > 0)
 * f - function to be integrated
 */

func Midpointrule(f func(x float64) float64, a float64, b float64, n int) float64 {
	h := (b - a) / float64(n)
	sum := 0.0
	for i := 1; i <= n; i++ {
		sum += f(a + (h * float64(i)) - (h / 2))
	}
	return h * sum
}
