package plotting

import (
	"image/color"
	"num/vector"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
)

type Graph struct {
	Label string
	Xaxis string
	Yaxis string
	self  *plot.Plot
}

func NewGraph(label, xaxis, yaxis string) *Graph {
	g := &Graph{
		Label: label,
		Xaxis: xaxis,
		Yaxis: yaxis,
	}
	g.self = plot.New()
	g.self.Title.Text = label
	g.self.X.Label.Text = xaxis
	g.self.Y.Label.Text = yaxis
	return g
}

func (g *Graph) AddScatter(x, y vector.Vector2, res int, color color.RGBA) {
	pts := make(plotter.XYs, res)
	for i := range res {
		pts[i].X = float64(x[i])
		pts[i].Y = float64(y[i])
	}

	scatter, err := plotter.NewScatter(pts)
	if err != nil {
		return
	}
	scatter.GlyphStyle.Color = color
	g.self.Add(scatter)
}

func (g *Graph) AddLine(x, y vector.Vector2, res int, color color.RGBA, width float64) {
	pts := make(plotter.XYs, res)
	for i := range res {
		pts[i].X = float64(x[i])
		pts[i].Y = float64(y[i])
	}

	line, err := plotter.NewLine(pts)
	if err != nil {
		return
	}
	line.Color = color
	line.Width = vg.Points(width)
	g.self.Add(line)
}

func (g *Graph) Save(width, height vg.Length, filename string) error {
	if err := g.self.Save(width, height, filename); err != nil {
		return err
	}
	return nil
}
