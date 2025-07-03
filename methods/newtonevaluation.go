package methods

import (
	"num/vector"

	"github.com/kopytkg/golog"
)

func NewtonEvaluation(t, x, coef vector.Vector2) vector.Vector2 {
	if len(x) == 0 || len(coef) == 0 || len(t) == 0 {
		golog.Error("Nil values are not supported.")
		return nil
	}

	n := len(coef)
	m := len(t)
	res := make(vector.Vector2, m)

	for j := 0; j < m; j++ {
		res[j] = coef[n-1]
	}

	for i := n - 2; i >= 0; i-- {
		for j := 0; j < m; j++ {
			res[j] = res[j]*(t[j]-x[i]) + coef[i]
		}
	}
	return res
}
