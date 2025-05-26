package methods

import (
	"math"
	"num/log"
	"num/matrix"
	"num/vector"
)

func GaussSeidel(a matrix.Matrix, b vector.Vector2) *vector.Vector2 {
	n := len(b)
	x := make(vector.Vector2, n)
	// max iterations
	for iter := 0; iter < 1000000000; iter++ {
		for i := 0; i < n; i++ {
			sum := 0.0
			for k := 0; k < len(a[i]); k++ {
				if k != i {
					sum += a[i][k] * x[k]
				}
			}
			x[i] = (b[i] - sum) / a[i][i]

		}
		Ax := a.MulVec(x)
		for _, v := range Ax {
			if math.IsNaN(v) {
				log.Err("Nekonverguje...")
				return nil
			}
		}

		sum := 0.0
		for i := 0; i < len(Ax); i++ {
			sum += math.Abs(Ax[i] - b[i])
		}
		// tolerance
		if sum < 0.000000000000001 {
			return &x
		}
	}
	log.Err("Nekonverguje...")
	return nil
}
