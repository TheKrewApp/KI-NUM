package methods

import (
	"num/vector"

	"github.com/kopytkg/golog"
)

func Lagrange(t, x, y vector.Vector2) vector.Vector2 {
	if len(x) != len(y) {
		golog.Error("Mismatched lengths for x and y.")
		return nil
	}

	ln := len(x)
	lt := len(t)

	if ln == 0 || lt == 0 {
		golog.Error("Nil values are not supported.")
		return nil
	}

	sum := make(vector.Vector2, lt)
	for k := 0; k < lt; k++ {
		for i := 0; i < ln; i++ {
			m := 1.0
			for j := 0; j < ln; j++ {
				if j != i {
					m *= (t[k] - x[j]) / (x[i] - x[j])
				}
			}
			sum[k] += y[i] * m
		}
	}
	return sum
}
