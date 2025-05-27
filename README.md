# KI-NUM

## Table of Content
1. [Usecases](#usecases)
    - [Numerical Integration](#numerical-integration)
    - [Linear Systems Solvers](#linear-systems-solvers)
    - [Matrix Decomposition](#matrix-decomposition)
    - [Polynomial Interpolation](#polynomial-interpolation)
    - [Polynomial Evaluation](#polynomial_evaluation)
2. [Methods](#methods)
    - [Midpointrule](#midpointrule)
    - [Gauss](#gauss)
    - [GaussPivot](#gausspivot)
    - [GaussLU](#gausslu)
    - [GaussSeidel](#gaussseidel)
    - [Jacobi](#jacobi)
    - [LUDecompose](#ludecompose)
    - [Lagrange](#lagrange)
    - [Vandermonde](#vandermonde)
    - [Horner](#horner)
    - [NewtonInterpolation](#newtoninterpolation)
    - [NewtonEvaluation](#newtonevaluation)
3. [Documents](#documents)

## Usecases

### Numerical Integration

- [Midpointrule](#Midpointrule)

### Linear Systems Solvers

- [Gauss](#Gauss)
    - Use for small to medium-sized, well-conditioned linear systems where you don’t expect zeros or very small numbers on the diagonal. It’s a direct method (gives an exact solution in finite steps).
- [GaussPivot](#GaussPivot)
    - Use when your system might have zeros or very small values on the diagonal, or if you want better numerical stability. Partial pivoting helps avoid division by small numbers and reduces rounding errors.
- [GaussSeidel](#GaussSeidel)
    - Use for large, sparse, or diagonally dominant systems. It’s an iterative method, so it’s good when you don’t need exact precision or when the system is too big for direct methods. Often converges faster than Jacobi.
- [Jacobi](#Jacobi)
    - Use for large, sparse, or diagonally dominant systems, especially if you want a simple, parallelizable iterative method. It’s less efficient than Gauss-Seidel but easier to implement in parallel.

### Matrix Decomposition

- [GaussLU](#GaussLU)
    - Use when you want to perform LU decomposition using Gaussian elimination and return a new matrix containing both L and U factors, leaving the original matrix unchanged. Good for functional-style code or when you need to preserve the input.
- [LUDecompose](#LUDecompose)
    - Use when you want to decompose a matrix in-place for memory efficiency, especially in object-oriented code. This method modifies the original matrix to store the LU factors directly.

### Polynomial interpolation

- [Lagrange](#lagrange)
    - Use for a straightforward, formula-based approach to interpolation. Good for small datasets and when you want a direct mathematical expression, but not efficient for repeated evaluations or large numbers of points.
- [Vandermonde](#vandermonde)
    - Use when you want to solve for polynomial coefficients by setting up and solving a linear system with a Vandermonde matrix. Suitable for small systems, but can be numerically unstable for large datasets or closely spaced points.
- [NewtonInterpolation](#newtoninterpolation)
    - Use when you want efficient, incremental interpolation—especially if you may add new data points later. Newton’s method is numerically stable and allows for fast evaluation using divided differences.


### Polynomial Evaluation
- [Horner](#horner)
    - Use for fast and numerically stable evaluation of polynomials in standard (power) form. Ideal when you have explicit coefficients for ( a_0 + a_1x + a_2x^2 + \ldots ).
- [NewtonEvaluation](#newtonevaluation)
    - Use for efficient evaluation of polynomials in Newton’s form, especially when you have divided difference coefficients from Newton interpolation. Useful if you’re working with Newton’s method or need to add points incrementally.

## Methods

### Midpointrule

estimate the value of an integral



```go
import (
    "math"
    "num/methods"
)

func f(x float64) float64 {
    return math.Pow(x, 2) * math.Sin(x)
}

result := methods.Midpointrule(f, 0, math.Pi, 10000)
fmt.Println(result) // Output: ≈ 5.8696
```

#### Arguments

`f -> f(x float64) float64` is integrated function

`a -> float64` is lower limit of integration

`b -> float64` is upper limit of integration

`n -> int` is number of subintervals (n > 0)


#### Returns

`float64` - the estimated value of the definite integral of `f` over `[a, b]`

---

### Gauss

Solve a system of linear equations (Ax = b) using Gaussian elimination.

```go
import (
    "num/matrix"
    "num/vector"
    "num/methods"
)

A := matrix.Matrix{
    {2, 1, -1},
    {-3, -1, 2},
    {-2, 1, 2},
}
b := vector.Vector2{8, -11, -3}

x := methods.Gauss(A, b)
fmt.Println(x) // Output: [2 3 -1]
```

#### Arguments

`A -> Matrix ([][]float64)` is coefficient matrix (A)

`b -> Vector2 ([]float64)` is right-hand side vector (b)

#### Returns

`Vector2 ([]float64)` - the solution vector `x` to the linear system `Ax = b`.

---

### GaussPivot

Like `Gauss`, but uses partial pivoting for better numerical stability.

```go
import (
    "num/matrix"
    "num/vector"
    "num/methods"
)

A := matrix.Matrix{
    {2, 1, -1},
    {-3, -1, 2},
    {-2, 1, 2},
}
b := vector.Vector2{8, -11, -3}

x := methods.GaussPivot(A, b)
fmt.Println(x) // Output: [2 3 -1]
```

#### Arguments

`A -> Matrix ([][]float64)` is coefficient matrix (A)

`b -> Vector2 ([]float64)` is right-hand side vector (b)


#### Returns

`Vector2 ([]float64)` — the solution vector `x` to the linear system `Ax = b`, using partial pivoting.

---

### GaussLU

Performs LU decomposition of matrix (A) (factorizes (A = LU)).

```go
import (
    "num/matrix"
    "num/vector"
    "num/methods"
)

A := matrix.Matrix{
    {2, 1, -1},
    {-3, -1, 2},
    {-2, 1, 2},
}
b := vector.Vector2{8, -11, -3}

LU := methods.GaussLU(A)
// A.FromLU mutates original Matrix
LU.FromLU()
fmt.Println(LU) // Output: [[2, 1, -1],[-3, -1, 2],[-2, 1, 2]]
```

#### Arguments

`A -> Matrix ([][]float64)` is coefficient matrix (A)

#### Returns

`Matrix ([][]float64)` — the LU-decomposed matrix (combined L and U factors).

---

### GaussSeidel

Solves a system of linear equations (Ax = b) using the Gauss-Seidel iterative method.

```go
import (
	"num/matrix"
	"num/methods"
	"num/vector"
)

A := matrix.Matrix{
	{4, 1, 2},
	{1, 3, 1},
	{0, 1, 5},
}
b := vector.Vector2{4, 5, 6}

maxIter := 100000000
tol := 0.000000000001

x := methods.GaussSeidel(a, b, maxIter, tol)
fmt.Println(x) // Output: [0.2075471698113207 1.2830188679245282 0.9433962264150944] 
```

#### Arguments

`A -> Matrix ([][]float64)` is coefficient matrix (A)

`b -> Vector2 ([]float64)` is right-hand side vector (b)

`maxIter -> int` is limit for iterations to stop endless loop

`tol -> float64` is tolerance limit for output calculation

#### Returns

`Vector2 ([]float64)` — the approximate solution vector `x` to the linear system `Ax = b`.

---

### Jacobi

Solves a system of linear equations (Ax = b) using the Jacobi iterative method.

```go
import (
	"num/matrix"
	"num/methods"
	"num/vector"
)

A := matrix.Matrix{
	{4, 1, 2},
	{1, 3, 1},
	{0, 1, 5},
}
b := vector.Vector2{4, 5, 6}

maxIter := 100000000
tol := 0.000000000001

x := methods.Jacobi(a, b, maxIter, tol)
fmt.Println(x) // Output: [0.20754716981132082 1.2830188679245282 0.9433962264150944]
```

#### Arguments

`A -> Matrix ([][]float64)` is coefficient matrix (A)

`b -> Vector2 ([]float64)` is right-hand side vector (b)

`maxIter -> int` is limit for iterations to stop endless loop

`tol -> float64` is tolerance limit for output calculation

#### Returns

`Vector2 ([]float64)` — the approximate solution vector `x` to the linear system `Ax = b`.

---

### LUDecompose

Performs LU decomposition of matrix (A) (factorizes (A = LU)).

```go
import (
    "num/matrix"
    "num/vector"
)

A := matrix.Matrix{
    {2, 1, -1},
    {-3, -1, 2},
    {-2, 1, 2},
}

// A.LUDecompose mutates original Matrix
A.LUDecompose()
// A.FromLU mutates original Matrix
A.FromLU()
fmt.Println(A) // Output: [[2, 1, -1],[-3, -1, 2],[-2, 1, 2]]
```

#### Returns

`(mutates Matrix in place)` — the original matrix is overwritten with its LU decomposition.

--- 

### Lagrange 

Constructs the unique interpolating polynomial that passes through a given set of points using the Lagrange basis formula.

```go
import (
	"num/matrix"
	"num/methods"
	"num/vector"
)

A := matrix.Matrix{
	{4, 1, 2},
	{1, 3, 1},
	{0, 1, 5},
}
b := vector.Vector2{4, 5, 6}

maxIter := 100000000
tol := 0.000000000001

x := methods.Jacobi(a, b, maxIter, tol)
fmt.Println(x) // Output: [0.20754716981132082 1.2830188679245282 0.9433962264150944]
```

#### Arguments

`A -> Matrix ([][]float64)` is coefficient matrix (A)

`b -> Vector2 ([]float64)` is right-hand side vector (b)

`maxIter -> int` is limit for iterations to stop endless loop

`tol -> float64` is tolerance limit for output calculation

#### Returns

`Vector2 ([]float64)` — the interpolated values at each point in `t`.

#### Plotting

```go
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
	res := 100

	x := make(vector.Vector2, points)
	y := make(vector.Vector2, points)

	for i := 0; i < points; i++ {
		x[i] = float64(i)
		y[i] = math.Cos(x[i])
	}

	t := make(vector.Vector2, res)

	for i := 0; i < res; i++ {
		t[i] = float64(i) * float64(points-1) / float64(res-1)
	}

	l := methods.Lagrange(t, x, y)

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

	lagrange := make(plotter.XYs, res)
	for i, _ := range t {
		lagrange[i].X = t[i]
		lagrange[i].Y = l[i]
	}
	lagrange_line, _ := plotter.NewLine(lagrange)
	lagrange_line.Width = vg.Points(1)
	lagrange_line.Color = color.RGBA{R: 0, G: 0, B: 255, A: 255}
	p.Add(lagrange_line)

	// Save to PNG
	p.Save(12*vg.Inch, 8*vg.Inch, "interpolation.png")
}
```
---

### Vandermonde

Finds the coefficients of the interpolating polynomial that passes through a set of points by solving a linear system with the Vandermonde matrix.

```go
import (
	"num/matrix"
	"num/methods"
	"num/vector"
)


x := vector.Vector2{1, 2, 3, 4, 5, 6}
y := vector.Vector2{5, 5.1, 5.2, 5, 4.5, 4.2}

v := methods.Vandermonde(x,y)

fmt.Println(v) // Output: [5.30000000000001 -0.6183333333333527 0.3625000000000129 -0.03333333333333737 -0.012499999999999413 0.0016666666666666347]
```

#### Arguments

`x -> Vector2 ([]float64)` is vector of data points on the (X)-axis

`y -> Vector2 ([]float64)` is vector of data points on the (Y)-axis

#### Returns

`Vector2 ([]float64)` — the coefficients of the interpolating polynomial (from lowest to highest degree).

#### Plotting

To plot the resulting polynomial, use the coefficients with Horner for efficient evaluation at any set of X values.

---

### Horner

Efficiently evaluates a polynomial at one or more points using Horner’s method.

```go
import (
	"num/matrix"
	"num/methods"
	"num/vector"
)


x := vector.Vector2{1, 2, 3, 4, 5, 6}
y := vector.Vector2{5, 5.1, 5.2, 5, 4.5, 4.2}

v := methods.Vandermonde(x,y)

fmt.Println(v) // Output: [5.30000000000001 -0.6183333333333527 0.3625000000000129 -0.03333333333333737 -0.012499999999999413 0.0016666666666666347]

h := methods.Horner(x, v)

fmt.Println(h) // Output: [5 5.1 5.2 5 4.5 4.2] 

```

#### Arguments

`t -> Vector2 ([]float64)` is vector of points on (X)-axis at which to evaluate the polynomial

`coefs -> Vector2 ([]float64)` is vector of coefficients of the polynomial (from lowest to highest degree)

#### Returns

`Vector2 ([]float64)` — the polynomial (Y-axis) values at each point on (X)-axis

#### Plotting

```go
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
	res := 100

	x := make(vector.Vector2, points)
	y := make(vector.Vector2, points)

	for i := 0; i < points; i++ {
		x[i] = float64(i)
		y[i] = math.Cos(x[i])
	}

	t := make(vector.Vector2, res)

	for i := 0; i < res; i++ {
		t[i] = float64(i) * float64(points-1) / float64(res-1)
	}

	v := methods.Vandermonde(x, y)

	hv := methods.Horner(t, v)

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

	vander := make(plotter.XYs, res)
	for i, _ := range t {
		vander[i].X = t[i]
		vander[i].Y = hv[i]
	}
	vander_line, _ := plotter.NewLine(vander)
	vander_line.Width = vg.Points(2)
	vander_line.Color = color.RGBA{R: 0, G: 255, B: 0, A: 255}
	p.Add(vander_line)

	// Save to PNG
	p.Save(12*vg.Inch, 8*vg.Inch, "interpolation.png")
}
```

---

### NewtonInterpolation

Computes the coefficients (divided differences) for the Newton interpolating polynomial that passes through a given set of points.

```go
import (
	"num/methods"
	"num/vector"
)

x := vector.Vector2{0, 1, 2}
y := vector.Vector2{1, 2, 0}

coef := methods.NewtonInterpolation(x, y)
fmt.Println(coef) // Output: [1 1 -2]
```

#### Arguments

`x -> Vector2 ([]float64)` is vector of data points on the (X)-axis

`y -> Vector2 ([]float64)` is vector of data points on the (Y)-axis


#### Returns

`Vector2 ([]float64)` — the Newton polynomial coefficients (divided differences).

#### Plotting

To plot the resulting polynomial, use the coefficients with NewtonEvaluation for efficient evaluation at any set of X values.


--- 

### NewtonEvaluation

Evaluates the Newton interpolating polynomial (using the coefficients from NewtonInterpolation) at given points.

```go
import (
	"num/methods"
	"num/vector"
)

x := vector.Vector2{0, 1, 2}
coef := vector.Vector2{1, 1, -2}
t := vector.Vector2{0, 0.5, 1, 1.5, 2}

values := methods.NewtonEvaluation(t, x, coef)
fmt.Println(values) // Output: [1 1.375 2 1.375 0]
```

#### Arguments

`t -> Vector2 ([]float64)` is vector of points on (X)-axis at which to evaluate the polynomial

`x -> Vector2 ([]float64)` is vector of data points on the (X)-axis

`coefs -> Vector2 ([]float64)` is vector of coefficients of the polynomial (from lowest to highest degree)

#### Returns

`Vector2 ([]float64)` — the interpolated values at each point in `t`.

#### Plotting

```go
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
	res := 100

	x := make(vector.Vector2, points)
	y := make(vector.Vector2, points)

	for i := 0; i < points; i++ {
		x[i] = float64(i)
		y[i] = math.Cos(x[i])
	}

	t := make(vector.Vector2, res)

	for i := 0; i < res; i++ {
		t[i] = float64(i) * float64(points-1) / float64(res-1)
	}

	n := methods.NewtonInterpolation(x, y)

	nv := methods.NewtonEvaluation(t, x, n)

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

	newton := make(plotter.XYs, res)
	for i, _ := range t {
		newton[i].X = t[i]
		newton[i].Y = nv[i]
	}
	newton_line, _ := plotter.NewLine(newton)
	newton_line.Width = vg.Points(2)
	newton_line.Color = color.RGBA{R: 255, G: 0, B: 0, A: 255}
	p.Add(newton_line)

	// Save to PNG
	p.Save(12*vg.Inch, 8*vg.Inch, "interpolation.png")
}
```

## Documents

- [Radek Kučera, Zuzana Morávková - Numerická matematika](assets/FINALNI_VERZE_CD.pdf)
- [Jiří Felcman - Numerická matematika](assets/nm.pdf)
- [Miroslav Vicher - Numerika](assets/NUMER.PDF)
- [Vladimír Janovský - Úvod do numerické matematiky](assets/script_num.pdf)
- [Miroslav Vicher - NUMERICKÁ MATEMATIKA](assets/vicher_nm1.pdf)
