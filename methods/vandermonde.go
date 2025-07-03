package methods

import (
	"num/matrix"
	"num/vector"

	"github.com/kopytkg/golog"
)

func Vandermonde(x, y vector.Vector2) vector.Vector2 {
	if len(x) == 0 || len(y) == 0 {
		golog.Error("Nil values are not supported.")
		return nil
	}
	n := len(x)
	A := matrix.NewMatrix(n)
	A.Fill(1)

	for j := 1; j < n; j++ {
		for i := 0; i < n; i++ {
			A[i][j] = A[i][j-1] * x[i]
		}
	}

	return GaussPivot(A, y)
}
