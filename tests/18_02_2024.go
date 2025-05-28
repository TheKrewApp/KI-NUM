package tests

import (
	"fmt"
	"image/color"
	"math"
	"num/matrix"
	"num/methods"
	"num/vector"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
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
	fmt.Println(lss)

	t := make(vector.Vector2, res)

	for i := 1; i <= res; i++ {
		t[i-1] = float64(i) * float64(points) / float64(res)
	}

	hv := methods.Horner(t, lss)

	// Create plot
	p := plot.New()
	p.Title.Text = "Polynomial Interpolation"
	p.X.Label.Text = "x"
	p.Y.Label.Text = "y"

	vander := make(plotter.XYs, res)
	for i := range t {
		vander[i].X = t[i]
		vander[i].Y = hv[i]
	}
	vander_line, _ := plotter.NewLine(vander)
	vander_line.Width = vg.Points(2)
	vander_line.Color = color.RGBA{R: 0, G: 255, B: 0, A: 255}
	p.Add(vander_line)

	// Save to PNG
	p.Save(12*vg.Inch, 8*vg.Inch, "18_02_2024.png")
}
