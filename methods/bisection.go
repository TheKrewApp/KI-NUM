package methods

import (
	"math"
	"num/log"
)

func Bisection(f func(float64) float64, a, b, tol float64, maxIter int) *float64 {
	fa := f(a)
	fb := f(b)
	if fa*fb > 0 {
		log.Err("No sign change, can't guarantee a root")
		return nil
	}

	var c float64
	for i := 0; i < maxIter; i++ {
		c = (a + b) / 2
		fc := f(c)

		if math.Abs(fc) < tol || (b-a)/2 < tol {
			return &c
		}

		if fa*fc < 0 {
			b = c
			fb = fc
		} else {
			a = c
			fa = fc
		}
	}
	log.Err("Did not converge")
	return nil
}
