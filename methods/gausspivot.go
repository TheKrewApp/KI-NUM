package methods

import (
	"math"
	"num/matrix"
	"num/vector"

	"github.com/kopytkg/golog"
)

func GaussPivot(a matrix.Matrix, b vector.Vector2) vector.Vector2 {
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
		// Find pivot
		pivot := k
		maxVal := math.Abs(ab[k][k])
		for r := k + 1; r < n; r++ {
			if math.Abs(ab[r][k]) > maxVal {
				maxVal = math.Abs(ab[r][k])
				pivot = r
			}
		}

		// Swap all columns, including augmented column
		if pivot != k {
			for j := 0; j <= n; j++ {
				ab[k][j], ab[pivot][j] = ab[pivot][j], ab[k][j]
			}
		}

		// Elimination (all columns, including augmented)
		for i := k + 1; i < n; i++ {
			c := -ab[i][k] / ab[k][k]
			for j := k; j <= n; j++ {
				ab[i][j] += c * ab[k][j]
			}
		}
	}

	// Back substitution
	x := make(vector.Vector2, n)
	x[n-1] = ab[n-1][n] / ab[n-1][n-1]
	for i := n - 2; i >= 0; i-- {
		sum := 0.0
		for j := i + 1; j < n; j++ {
			sum += ab[i][j] * x[j]
		}
		x[i] = (ab[i][n] - sum) / ab[i][i]
	}
	return x
}
