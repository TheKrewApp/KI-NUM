package methods

import (
	"num/log"
	"num/matrix"
)

func GaussLU(m matrix.Matrix) matrix.Matrix {
	a := m.Copy()
	n := len(a)
	if n != len(a[0]) {
		log.Err("Mismatched lenghts")
		return nil
	}

	for k := 0; k < n-1; k++ {

		if a[k][k] == 0 {
			log.Err("zero pivot encountered in GaussLU")
			return nil
		}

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
