package tests

import (
	"image/color"
	"math"
	"num/matrix"
	"num/methods"
	"num/plotting"
	"num/vector"

	"github.com/kopytkg/golog"
	"gonum.org/v1/plot/vg"
)

func Main_18_02_2024() {
	points := 10
	res := 100

	A := matrix.NewMatrix(points)
	y := make(vector.Vector2, points)

	for i := 1; i <= points; i++ {
		for j := 1; j <= points; j++ {
			x := float64(i) - 1.0
			x = x * float64(j)
			A[i-1][j-1] = math.Cos(x) - float64(j)
		}
		y[i-1] = math.Sin(float64(i))
	}

	lss := methods.LSS(A, y)

	t := make(vector.Vector2, res)

	for i := 1; i <= res; i++ {
		t[i-1] = float64(i) * float64(points) / float64(res)
	}

	hv := methods.Horner(t, lss)
	g := plotting.NewGraph("Polynomial Interpolation", "x", "y")
	g.AddLine(t, hv, res, color.RGBA{R: 255, G: 0, B: 0, A: 255}, 2)

	// Save to PNG
	err := g.Save(12*vg.Inch, 8*vg.Inch, "18_02_2024.png")
	if err != nil {
		golog.Errorf("Error saving graph: %v", err)
		return
	}
}
