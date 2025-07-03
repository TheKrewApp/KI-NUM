package methods

import "github.com/kopytkg/golog"

func SimpsonRule(f func(x float64) float64, a float64, b float64, n int) *float64 {
	if n < 2 || n%2 != 0 {
		golog.Error("Unsupported value for n. Must be even and >= 2.")
		return nil
	}
	h := (b - a) / float64(n)
	sum := f(a) + f(b)
	for i := 1; i < n; i++ {
		x := a + float64(i)*h
		if i%2 == 0 {
			sum += 2 * f(x)
		} else {
			sum += 4 * f(x)
		}
	}
	aprox := sum * h / 3
	return &aprox
}
