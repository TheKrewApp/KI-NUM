package methods

import (
	"math"
	"num/matrix"
	"num/vector"
)

func Gauss(a matrix.Matrix, b vector.Vector2) vector.Vector2 {
	n := len(b)
	ab := a.Bind(b)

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

func GaussPivot(a matrix.Matrix, b vector.Vector2) vector.Vector2 {
	n := len(b)
	ab := a.Bind(b)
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

func GaussLU(m matrix.Matrix) matrix.Matrix {
	a := m.Copy()
	n := len(a)
	for k := 0; k < n-1; k++ {
		for i := k + 1; i < n; i++ {
			c := -a[i][k] / a[k][k]
			a[i][k] = -c
			for j := k + 1; j < n; j++ {
				a[i][j] += c * a[k][j]
			}
		}
	}
	return a
}
