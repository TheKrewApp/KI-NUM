package main

import (
	"fmt"
	"image/color"
	"num/matrix"
	"num/methods"
	"num/plotting"
	"num/vector"
	"os"
	"time"

	"github.com/kopytkg/golog"
	"gonum.org/v1/plot/vg"
)

const (
	N10 = 10
	N20 = 20

	maxIter = 100000000
	tol     = 0.000000000001

	res = 100

	w = 15
	h = 9
)

func main() {
	/*
	   LOGGING
	*/
	golog.LOGLEVEL = golog.DEBUG
	golog.CLILOG = golog.ENABLED

	timestamp := time.Now().Unix()
	tmp := os.TempDir()
	err := golog.EnableLogFile(fmt.Sprintf("%s/num-%d", tmp, timestamp))
	if err != nil {
		panic(err)
	}

	// Ax=b
	// A_ij = 1- (1/i+j-1)
	// Main matrix

	// for i,j := 1 ... N
	// For 1) N = 10 | 2) N = 20

	// ab=1
	// Values vector

	/*
		N = 10
	*/
	A10 := matrix.NewMatrix(N10)

	b10 := vector.Vector2{}
	x10 := vector.Vector2{}

	t10 := make(vector.Vector2, res)
	// Setaveni matice + vysledkova matice
	midpoints10 := vector.Vector2{}
	for i := range N10 {
		for j := range N10 {
			A10[i][j] = 1.0 - (1.0 / (float64(i+1) + float64(j+1) - 1.0))
		}
		b10 = append(b10, 1.0)
		x10 = append(x10, float64(i+1))
		if i < N10-1 {
			midpoints10 = append(midpoints10, float64(i+1)+0.5)
		}
	}

	for i := range res {
		t10[i] = float64(i+1) * float64(N10) / float64(res)
	}

	// Vypocitani matice
	yAxis10 := methods.GaussPivot(A10, b10)

	// Ziskani koeficientu pro matici
	v10 := methods.Vandermonde(x10, yAxis10)

	// Ziskani hodnot pro stredove hodnoty
	valuesAtMidpoints10 := methods.Horner(midpoints10, v10)

	// Ziskani polinomu
	h10 := methods.Horner(t10, v10)

	/*
		N = 20
	*/
	A20 := matrix.NewMatrix(N20)

	b20 := vector.Vector2{}
	x20 := vector.Vector2{}

	t20 := make(vector.Vector2, res)
	// Setaveni matice + vysledkova matice
	midpoints20 := vector.Vector2{}
	for i := range N20 {
		for j := range N20 {
			A20[i][j] = 1.0 - (1.0 / (float64(i+1) + float64(j+1) - 1.0))
		}
		b20 = append(b20, 1.0)
		x20 = append(x20, float64(i+1))
		if i < N20-1 {
			midpoints20 = append(midpoints20, float64(i+1)+0.5)
		}
	}

	for i := range res {
		t20[i] = float64(i+1) * float64(N20) / float64(res)
	}

	// Vypocitani matice
	yAxis20 := methods.GaussPivot(A20, b20)

	// Ziskani koeficientu pro matici
	v20 := methods.Vandermonde(x20, yAxis20)

	// Ziskani hodnot pro stredove hodnoty
	valuesAtMidpoints20 := methods.Horner(midpoints20, v20)

	// Ziskani polinomu
	h20 := methods.Horner(t20, v20)

	avg10 := 0.0
	for _, v := range valuesAtMidpoints10 {
		avg10 += v
	}
	avg10 /= float64(len(valuesAtMidpoints10))
	golog.Infof("Stredni hodnota p(i) (N=10): %v", avg10)

	avg20 := 0.0
	for _, v := range valuesAtMidpoints20 {
		avg20 += v
	}
	avg20 /= float64(len(valuesAtMidpoints20))
	golog.Infof("Stredni hodnota p(i) (N=20): %v", avg20)

	// Kresleni grafu
	g10 := plotting.NewGraph("Linearni rovice N10", "i", "x")
	g10.AddLine(t10, h10, res, color.RGBA{R: 255, G: 255, B: 255}, 1)
	g10.AddScatter(midpoints10, valuesAtMidpoints10, N10-1, color.RGBA{R: 0, G: 255, B: 255, A: 1})
	g10.AddScatter(x10, yAxis10, N10, color.RGBA{R: 255, G: 0, B: 255, A: 1})

	// Kresleni grafu
	g20 := plotting.NewGraph("Linearni rovice N20", "i", "x")
	g20.AddLine(t20, h20, res, color.RGBA{R: 255, G: 255, B: 255}, 1)
	g20.AddScatter(midpoints20, valuesAtMidpoints20, N20-1, color.RGBA{R: 0, G: 255, B: 255, A: 1})
	g20.AddScatter(x20, yAxis20, N20, color.RGBA{R: 255, G: 0, B: 255, A: 1})

	g10.Save(w*vg.Inch, h*vg.Inch, "n10.png")
	g20.Save(w*vg.Inch, h*vg.Inch, "n20.png")
}
