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
}
