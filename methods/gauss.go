package methods

import "fmt"

type Matrix [][]float64
type Vector2 []float64

func cbind(a Matrix, b Vector2) Matrix {
	n := len(b)
	Ab := make(Matrix, n)

	for i := 0; i < n; i++ {
		Ab[i] = append(a[i], b[i])
	}
	return Ab
}

func Gauss(a Matrix, b Vector2) Vector2 {
	n := len(b)
	ab := cbind(a, b)

	for k := 0; k < n-1; k++ {
		for i := k + 1; i < n; i++ {
			c := -ab[i][k] / ab[k][k]
			for j := k; j <= n; j++ {
				ab[i][j] += c * ab[k][j]
			}
		}
	}

	x := make(Vector2, n)

	for i := n - 1; i >= 0; i-- {
		sum := ab[i][n]
		for j := i + 1; j < n; j++ {
			sum -= ab[i][j] * x[j]
		}
		x[i] = sum / ab[i][i]
	}
	return x
}

func GaussPivot(a Matrix, b Vector2) Vector2 {
	n := len(b)
	ab := cbind(a, b)
	fmt.Println(ab)
	for k := 0; k < n-1; k++ {
		// TO BE ADDED
		for i := k + 1; i < n; i++ {
			// TO BE ADDED
		}
	}
	return b
}
