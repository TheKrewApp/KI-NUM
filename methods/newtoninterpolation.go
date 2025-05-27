package methods

import (
	"num/log"
	"num/vector"
)

func NewtonInterpolation(x, y vector.Vector2) vector.Vector2 {
	if len(x) == 0 || len(y) == 0 {
		log.Err("Nil values are not supported.")
		return nil
	}
	n := len(x)
	coef := make(vector.Vector2, n)
	copy(coef, y)

	for i := 1; i < n; i++ {
		for j := n - 1; j >= i; j-- {
			coef[j] = (coef[j] - coef[j-1]) / (x[j] - x[j-i])
		}
	}

	return coef
}
