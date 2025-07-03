package methods

import (
	"math"
	"num/matrix"
	"num/vector"

	"github.com/kopytkg/golog"
)

func LSA(x, y vector.Vector2, n int) vector.Vector2 {
	if len(x) == 0 || len(y) == 0 {
		golog.Error("Nil values are not supported.")
		return nil
	}

	if len(x) != len(y) {
		golog.Error("Mismatched lenghts of X and Y are not supported.")
		return nil
	}

	if n <= 0 {
		golog.Error("Unsupported values has been found in n.")
		return nil
	}

	A := matrix.NewMatrix(n)
	b := make(vector.Vector2, n)

	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			s := 0.0
			for k := 0; k < len(x); k++ {
				s += math.Pow(x[k], float64(i+j))
			}
			A[i][j] = s
		}
		s := 0.0
		for k := 0; k < len(x); k++ {
			s += y[k] * math.Pow(x[k], float64(i))
		}
		b[i] = s
	}
	return GaussPivot(A, b)
}
