package main

import (
	"fmt"
	"num/log"
	"num/matrix"
	"num/methods"
	"num/vector"
)

func main() {
	log.LogLevel = 3

	a := matrix.Matrix{
		{4, 1, 2},
		{1, 3, 1},
		{0, 1, 5},
	}
	b := vector.Vector2{4, 5, 6}

	x := methods.GaussSeidel(a, b, 1000000, 0.000000000000001)
	x2 := methods.Jacobi(a, b, 1000000, 0.000000000000001)
	fmt.Println(x)
	fmt.Println(x2)

}
