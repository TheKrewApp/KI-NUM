package main

import (
	"fmt"
	"math"
	"num/log"
	"num/methods"
)

func main() {
	log.LogLevel = 3
	x := methods.Midpointrule(methods.TestF, 0, math.Pi, 10000)
	log.Info(fmt.Sprintf("%f", x))

	a := methods.Matrix{
		{2, 1, -1},
		{-3, -1, 2},
		{-2, 1, 2},
	}
	b := methods.Vector2{8, -11, -3}
	k := methods.Gauss(a, b)
	fmt.Println(k)
}
