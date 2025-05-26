package methods

import "num/matrix"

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
