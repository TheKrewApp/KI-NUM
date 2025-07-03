package methods

import (
	"math"
	"num/matrix"
	"num/vector"

	"github.com/kopytkg/golog"
)

func Jacobi(a matrix.Matrix, b vector.Vector2, maxIter int, tol float64) vector.Vector2 {
	n := len(a)
	if n != len(a) || n != len(a[0]) {
		golog.Error("Mismatched lenghts")
		return nil
	}
	x := make(vector.Vector2, n)
	x0 := make(vector.Vector2, n)
	for k := 0; k < maxIter; k++ {
		for i := 0; i < n; i++ {
			sum := 0.0
			for index, el := range a[i] {
				sum += el * x0[index]
			}
			x[i] = (b[i] - sum + a[i][i]*x0[i]) / a[i][i]
		}
		copy(x0, x)

		Ax := matrix.MulVec(a, x0)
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
			return x0
		}

	}
	golog.Error("Did not converge")
	return nil
}
