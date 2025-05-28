package methods

import (
	"math"
	"num/vector"
)

// NonlinearFit fits the model a(p) = am * b * p / (1 + b * p)
// to the data (p, a) by minimizing the sum of squared errors.
// Returns the best (am, b) as a slice: [am, b].
func NonlinearFit(p, a vector.Vector2, amMin, amMax, bMin, bMax, amStep, bStep float64) vector.Vector2 {
	bestErr := math.Inf(1)
	var bestAm, bestB float64

	for am := amMin; am <= amMax; am += amStep {
		for b := bMin; b <= bMax; b += bStep {
			err := 0.0
			for i := range p {
				model := am * b * p[i] / (1 + b*p[i])
				diff := a[i] - model
				err += diff * diff
			}
			if err < bestErr {
				bestErr = err
				bestAm = am
				bestB = b
			}
		}
	}
	result := vector.Vector2{bestAm, bestB}
	return result
}
