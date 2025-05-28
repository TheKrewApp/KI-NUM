package methods

import (
	"math"
	"num/log"
	"num/matrix"
	"num/vector"
)

func GaussSeidel(a matrix.Matrix, b vector.Vector2, maxIter int, tol float64) vector.Vector2 {
	n := len(b)
	if n != len(a) || n != len(a[0]) {
		log.Err("Mismatched lenghts")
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
				log.Err("Zero diagonal element in GaussSeidel")
				return nil
			}
			x[i] = (b[i] - sum) / a[i][i]

		}
		Ax := matrix.MulVec(a, x)
		if Ax == nil {
			log.Err("Ax is nil in MulVec")
			return nil
		}
		for _, v := range Ax {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				log.Err("Did not converge")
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
	log.Err("Did not converge")
	return nil
}
