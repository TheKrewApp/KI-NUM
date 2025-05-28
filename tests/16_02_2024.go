package tests

import (
	"fmt"
	"math"
	"num/methods"
)

func inner(alpha float64) float64 {
	f := func(x float64) float64 {
		return math.Exp(-alpha*x) * math.Sin(x)
	}

	res := methods.SimpsonRule(f, 0, 2*math.Pi, 100)
	return *res
}

func outter(p float64) float64 {
	g := func(alpha float64) float64 {
		return inner(alpha)
	}
	res := methods.SimpsonRule(g, 0, p, 100)
	return *res
}

func f(p float64) float64 {
	return outter(p) - 1.31848
}

func Main_16_02_2024() {
	p := methods.Bisection(f, 0, 20, 1e-6, 100)

	fmt.Println(*p)
}
