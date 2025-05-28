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

	points := 40
	maxVal := 20.0
	step := maxVal / float64(points)
	res := 1000

	x := make(vector.Vector2, points)
	y := make(vector.Vector2, points)

	for i := 0; i < points; i++ {
		x[i] = float64(i) * step
		y[i] = math.Exp(x[i])
	}

	t := make(vector.Vector2, res)

	for i := 0; i < res; i++ {
		t[i] = float64(i) * float64(maxVal) / float64(res-1)
	}

	v := methods.Vandermonde(x, y)
	l := methods.Lagrange(t, x, y)
	n := methods.NewtonInterpolation(x, y)
	ls := methods.LSA(x, y, 10)

	hv := methods.Horner(t, v)
	nv := methods.NewtonEvaluation(t, x, n)

	hls := methods.Horner(t, ls)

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

	lsa := make(plotter.XYs, res)
	for i := range t {
		lsa[i].X = t[i]
		lsa[i].Y = hls[i]
	}
	lsa_line, _ := plotter.NewLine(lsa)
	lsa_line.Width = vg.Points(7)
	lsa_line.Color = color.RGBA{R: 0, G: 0, B: 255, A: 255}
	p.Add(lsa_line)

	newton := make(plotter.XYs, res)
	for i := range t {
		newton[i].X = t[i]
		newton[i].Y = nv[i]
	}
	newton_line, _ := plotter.NewLine(newton)
	newton_line.Width = vg.Points(5)
	newton_line.Color = color.RGBA{R: 255, G: 0, B: 0, A: 255}
	p.Add(newton_line)

	vander := make(plotter.XYs, res)
	for i := range t {
		vander[i].X = t[i]
		vander[i].Y = hv[i]
	}
	vander_line, _ := plotter.NewLine(vander)
	vander_line.Width = vg.Points(3)
	vander_line.Color = color.RGBA{R: 0, G: 255, B: 0, A: 255}
	p.Add(vander_line)

	lagrange := make(plotter.XYs, res)
	for i := range t {
		lagrange[i].X = t[i]
		lagrange[i].Y = l[i]
	}
	lagrange_line, _ := plotter.NewLine(lagrange)
	lagrange_line.Width = vg.Points(1)
	lagrange_line.Color = color.RGBA{R: 0, G: 0, B: 255, A: 255}

	// Save to PNG
	p.Save(12*vg.Inch, 8*vg.Inch, "interpolation.png")
}
