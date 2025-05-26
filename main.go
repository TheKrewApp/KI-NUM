package main

import (
	"fmt"
	"math"
	"num/log"
	"num/matrix"
	"num/methods"
	"num/vector"
)

func main() {
	log.LogLevel = 3
	x := methods.Midpointrule(methods.TestF, 0, math.Pi, 10000)
	log.Info(fmt.Sprintf("%f", x))

	a := matrix.Matrix{
		{2, 1, -1},
		{-3, -1, 2},
		{-2, 1, 2},
	}
	b := vector.Vector2{8, -11, -3}
	k := methods.Gauss(a, b)
	kk := methods.GaussPivot(a, b)
	kkk := methods.GaussLU(a)
	fmt.Println(k)
	fmt.Println(kk)
	fmt.Println(kkk)
	fmt.Println(kkk.LowerTri())
	fmt.Println(kkk.UpperTri())
	fmt.Println(kkk.LU())
	fmt.Println(a)

}
