package methods

import (
	"math"
	"num/matrix"
	"num/vector"

	"github.com/kopytkg/golog"
)

func GaussSeidel(a matrix.Matrix, b vector.Vector2, maxIter int, tol float64) vector.Vector2 {
	n := len(b)
	if n != len(a) || n != len(a[0]) {
		golog.Error("Mismatched lenghts")
		return nil
	}
	x := make(vector.Vector2, n)
	// max iterations
	for iter := 0; iter < maxIter; iter++ {
		for i := 0; i < n; i++ {
			sum := 0.0
			for k := 0; k < len(a[i]); k++ {
				if k != i {
					sum += a[i][k] * x[k]
				}
			}
			if a[i][i] == 0 {
				golog.Error("Zero diagonal element in GaussSeidel")
				return nil
			}
			x[i] = (b[i] - sum) / a[i][i]

		}
		Ax := matrix.MulVec(a, x)
		if Ax == nil {
			golog.Error("Ax is nil in MulVec")
			return nil
		}
		for _, v := range Ax {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				golog.Error("Did not converge")
				return nil
			}
		}

		sum := 0.0
		for i := 0; i < len(Ax); i++ {
			sum += math.Abs(Ax[i] - b[i])
		}
		// tolerance
		if sum < tol {
			return x
		}
	}
	golog.Error("Did not converge")
	return nil
}
