package main

import (
	"image/color"
	"math"
	"num/log"
	"num/methods"
	"num/vector"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
)

func main() {
	log.LogLevel = 3

	points := 10

	x := make(vector.Vector2, points)
	y := make(vector.Vector2, points)

	for i := 0; i < points; i++ {
		x[i] = float64(i)
		y[i] = math.Cos(x[i])
	}
	log.Debug("Data generated")

	v := methods.Vandermonde(x, y)

	log.Debug("Data processed by Vandermonde")

	res := 100

	t := make(vector.Vector2, res)

	for i := 0; i < res; i++ {
		t[i] = float64(i) * float64(points-1) / float64(res-1)
	}

	log.Debug("t generated")

	h := methods.Horner(t, v)

	log.Debug("Horner Done")

	// Create plot
	p := plot.New()
	p.Title.Text = "Polynomial Interpolation"
	p.X.Label.Text = "x"
	p.Y.Label.Text = "y"

	// Plot original data points
	pts := make(plotter.XYs, len(x))
	for i := range x {
		pts[i].X = x[i]
		pts[i].Y = y[i]
	}
	scatter, _ := plotter.NewScatter(pts)
	scatter.GlyphStyle.Color = color.RGBA{R: 255, G: 0, B: 255, A: 255}
	p.Add(scatter) // Plot interpolated curve

	curve := make(plotter.XYs, 100)
	for i := range x {
		curve[i].X = t[i]
		curve[i].Y = h[i]
	}
	line, _ := plotter.NewLine(curve)
	line.Width = vg.Points(3)
	p.Add(line)

	// Save to PNG
	p.Save(12*vg.Inch, 8*vg.Inch, "interpolation.png")
}
