package methods

import (
	"num/log"
	"num/matrix"
	"num/vector"
)

func Vandermonde(x, y vector.Vector2) vector.Vector2 {
	if len(x) == 0 || len(y) == 0 {
		log.Err("Nil values are not supported.")
		return nil
	}
	n := len(x)
	A := matrix.NewMatrix(n)

	for i := 0; i < n; i++ {
		A[i][0] = 1
	}

	for j := 1; j < n; j++ {
		for i := 0; i < n; i++ {
			A[i][j] = A[i][j-1] * x[i]
		}
	}

	return GaussPivot(A, y)
}
