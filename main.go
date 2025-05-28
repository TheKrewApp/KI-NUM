package main

import (
	"fmt"
	"math"
	"num/log"
	"num/methods"
)

func main() {
	log.LogLevel = 3

	r1 := methods.MidpointRule(methods.TestF, 0, math.Pi, 9999)
	r2 := methods.SimpsonRule(methods.TestF, 0, math.Pi, 9999)

	fmt.Println(*r1)
	fmt.Println(*r2)
}
