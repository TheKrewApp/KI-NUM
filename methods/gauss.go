package methods

import (
	"num/matrix"
	"num/vector"

	"github.com/kopytkg/golog"
)

func Gauss(a matrix.Matrix, b vector.Vector2) vector.Vector2 {
	n := len(b)
	if n != len(a) || n != len(a[0]) {
		golog.Error("Mismatched lenghts")
		return nil
	}
	ab := a.Bind(b)
	if ab == nil {
		golog.Error("ab is nil in Bind")
		return nil
	}

	for k := 0; k < n-1; k++ {
		for i := k + 1; i < n; i++ {
			c := -ab[i][k] / ab[k][k]
			for j := k; j <= n; j++ {
				ab[i][j] += c * ab[k][j]
			}
		}
	}

	x := make(vector.Vector2, n)

	for i := n - 1; i >= 0; i-- {
		sum := ab[i][n]
		for j := i + 1; j < n; j++ {
			sum -= ab[i][j] * x[j]
		}
		x[i] = sum / ab[i][i]
	}
	return x
}
