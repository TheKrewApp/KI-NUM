# Methods

## Table of Content
0. [README](README.md)
2. [Methods](methods.md)
    - [MidpointRule](#midpointrule)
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
    - [Least Squares Approximation (LSA)](#least-squares-approximation-lsa)
    - [Bisection](#bisection)
    - [EulerStep](#eulerstep)
    - [NonlinearFit](#nonlinearfit)
    - [Least Squares Solution (LSS)](#least-squares-solution-lss)

## MidpointRule

estimate the value of an integral



```go
import (
    "math"
    "num/methods"
)

func f(x float64) float64 {
    return math.Pow(x, 2) * math.Sin(x)
}

result := methods.MidpointRule(f, 0, math.Pi, 10000)
fmt.Println(result) // Output: ≈ 5.8696
```

### Arguments

`f -> f(x float64) float64` is integrated function

`a -> float64` is lower limit of integration

`b -> float64` is upper limit of integration

`n -> int` is number of subintervals (n > 0)


### Returns 

`*float64` - the estimated value of the definite integral of `f` over `[a, b]`

---

## Gauss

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

### Arguments

`A -> Matrix ([][]float64)` is coefficient matrix (A)

`b -> Vector2 ([]float64)` is right-hand side vector (b)

### Returns 

`Vector2 ([]float64)` - the solution vector `x` to the linear system `Ax = b`.

---

## GaussPivot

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

### Arguments

`A -> Matrix ([][]float64)` is coefficient matrix (A)

`b -> Vector2 ([]float64)` is right-hand side vector (b)


### Returns 

`Vector2 ([]float64)` — the solution vector `x` to the linear system `Ax = b`, using partial pivoting.

---

## GaussLU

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

### Arguments

`A -> Matrix ([][]float64)` is coefficient matrix (A)

### Returns 

`Matrix ([][]float64)` — the LU-decomposed matrix (combined L and U factors).

---

## GaussSeidel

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

### Arguments

`A -> Matrix ([][]float64)` is coefficient matrix (A)

`b -> Vector2 ([]float64)` is right-hand side vector (b)

`maxIter -> int` is limit for iterations to stop endless loop

`tol -> float64` is tolerance limit for output calculation

### Returns 

`Vector2 ([]float64)` — the approximate solution vector `x` to the linear system `Ax = b`.

---

## Jacobi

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

### Arguments

`A -> Matrix ([][]float64)` is coefficient matrix (A)

`b -> Vector2 ([]float64)` is right-hand side vector (b)

`maxIter -> int` is limit for iterations to stop endless loop

`tol -> float64` is tolerance limit for output calculation

### Returns 

`Vector2 ([]float64)` — the approximate solution vector `x` to the linear system `Ax = b`.

---

## LUDecompose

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

### Returns 

`(mutates Matrix in place)` — the original matrix is overwritten with its LU decomposition.

--- 

## Lagrange 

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

### Arguments

`A -> Matrix ([][]float64)` is coefficient matrix (A)

`b -> Vector2 ([]float64)` is right-hand side vector (b)

`maxIter -> int` is limit for iterations to stop endless loop

`tol -> float64` is tolerance limit for output calculation

### Returns 

`Vector2 ([]float64)` — the interpolated values at each point in `t`.

### Plotting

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

## Vandermonde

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

### Arguments

`x -> Vector2 ([]float64)` is vector of data points on the (X)-axis

`y -> Vector2 ([]float64)` is vector of data points on the (Y)-axis

### Returns 

`Vector2 ([]float64)` — the coefficients of the interpolating polynomial (from lowest to highest degree).

### Plotting

To plot the resulting polynomial, use the coefficients with Horner for efficient evaluation at any set of X values.

---

## Horner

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

### Arguments

`t -> Vector2 ([]float64)` is vector of points on (X)-axis at which to evaluate the polynomial

`coefs -> Vector2 ([]float64)` is vector of coefficients of the polynomial (from lowest to highest degree)

### Returns 

`Vector2 ([]float64)` — the polynomial (Y-axis) values at each point on (X)-axis

### Plotting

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

## NewtonInterpolation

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

### Arguments

`x -> Vector2 ([]float64)` is vector of data points on the (X)-axis

`y -> Vector2 ([]float64)` is vector of data points on the (Y)-axis


### Returns 

`Vector2 ([]float64)` — the Newton polynomial coefficients (divided differences).

### Plotting

To plot the resulting polynomial, use the coefficients with NewtonEvaluation for efficient evaluation at any set of X values.


--- 

## NewtonEvaluation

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

### Arguments

`t -> Vector2 ([]float64)` is vector of points on (X)-axis at which to evaluate the polynomial

`x -> Vector2 ([]float64)` is vector of data points on the (X)-axis

`coefs -> Vector2 ([]float64)` is vector of coefficients of the polynomial (from lowest to highest degree)

### Returns 

`Vector2 ([]float64)` — the interpolated values at each point in `t`.

### Plotting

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

---

## Least Squares Approximation (LSA)
Computes the coefficients of the polynomial of specified degree that best fits a set of data points in the least squares sense. The resulting polynomial minimizes the sum of squared differences between the data points and the polynomial values.

```go
import (
	"num/methods"
	"num/vector"
)

x := vector.Vector2{0, 1, 2, 3}
y := vector.Vector2{1, 2, 0, 4}

degree := 2
coef := methods.LSA(x, y, degree)
fmt.Println(coef) // Output: [a0 a1 a2] (example: [0.5 1.2 -0.3])
```

### Arguments

`x -> Vector2 ([]float64)` is vector of data points on the (X)-axis

`y -> Vector2 ([]float64)` is vector of data points on the (Y)-axis

`degree -> int` is the degree of the approximating polynomial


### Returns 

`Vector2 ([]float64)` — the coefficients of the least squares polynomial, ordered from constant term up (a₀, a₁, ..., aₙ).

### Plotting 

To plot the resulting polynomial, use the coefficients with Horner for efficient evaluation at any set of X values.

---

## SimpsonRule

Numerically approximates the definite integral of a function over a given interval using the composite Simpson’s rule. This method is highly accurate for smooth functions and polynomials up to degree three, provided the number of subintervals is even.

```go
import (
    "math"
    "num/methods"
)

func f(x float64) float64 {
    return math.Pow(x, 2) * math.Sin(x)
}

result := methods.SimpsonRule(f, 0, math.Pi, 10000)
fmt.Println(result) // Output: ≈ 5.8696
```

### Arguments

`f -> f(x float64) float64` is integrated function

`a -> float64` is lower limit of integration

`b -> float64` is upper limit of integration

`n -> int` is number of subintervals (must be even and >= 2)


### Returns 

`*float64` - the estimated value of the definite integral of `f` over `[a, b]`

---

## Bisection

Finds a root of a continuous function ( f(x) ) in a given interval ([a, b]) using the bisection method. The function must have opposite signs at the endpoints (i.e., ( f(a) \cdot f(b) < 0 )). The method iteratively narrows the interval until the root is found within a specified tolerance.

```go
import (
    "math"
    "num/methods"
)

func f(x float64) float64 {
    return x*x - 2 // Root at sqrt(2)
}

result := methods.Bisection(f, 0, 2, 1e-8, 100)
if result == nil {
    fmt.Println("No root found or did not converge.")
} else {
    fmt.Println(*result) // Output: ≈ 1.4142
}```

### Arguments

`f -> func(x float64) float64` — function for which to find the root
    
`a -> float64` — lower bound of the interval

`b -> float64` — upper bound of the interval

`tol -> float64` — tolerance for the root (stopping criterion)

`maxIter -> int` — maximum number of iterations

### Returns 

`*float64` — pointer to the estimated root of `f` in `[a, b]`; returns `nil` if no root is found or the method does not converge.

---

## EulerStep

Numerically solves an ordinary differential equation (ODE) of the form ( y' = f(x, y) ) with a given initial value using the explicit Euler method. Returns the sequence of ( y ) values at each step.

```go
import (
    "num/methods"
)

func f(x, y float64) float64 {
    return y - x // Example: y' = y - x
}

ys := methods.EulerStep(f, 0, 1, 0.1, 10)
if ys == nil {
    fmt.Println("Error in EulerStep")
} else {
    fmt.Println(*ys) // Output: slice of y values at each step
}
```

### Arguments

`f -> func(x, y float64) float64` — right-hand side of the ODE ( y' = f(x, y) )

`x0 -> float64` — initial value of ( x )

`y0 -> float64` — initial value of ( y )

`h  -> float64` — step size

`n -> int` — number of steps (must be >= 1)

### Returns 

`Vector2 ([]float64)` — a slice of ( y ) values at each step (length n+1); returns `nil` if input is invalid.

---

## EulerStep

Numerically solves an ordinary differential equation (ODE) of the form ( y' = f(x, y) ) with a given initial value using the explicit Euler method. Returns the sequence of ( y ) values at each step.

```go
import (
    "num/methods"
)

func f(x, y float64) float64 {
    return y - x // Example: y' = y - x
}

ys := methods.EulerStep(f, 0, 1, 0.1, 10)
if ys == nil {
    fmt.Println("Error in EulerStep")
} else {
    fmt.Println(*ys) // Output: slice of y values at each step
}
```

### Arguments

`f -> func(x, y float64) float64` — right-hand side of the ODE ( y' = f(x, y) )

`x0 -> float64` — initial value of ( x )

`y0 -> float64` — initial value of ( y )

`h -> float64` — step size

`n -> int` — number of steps (must be >= 1)

### Returns 

`Vector2 ([]float64)` — a slice of ( y ) values at each step (length n+1); returns `nil` if input is invalid.

---

## NonlinearFit

Fits a nonlinear model of the form ( a(p) = a_m \frac{b p}{1 + b p} ) to experimental data by minimizing the sum of squared errors between the model and the data. Uses a grid search over specified parameter ranges to find the best-fit parameters.

```go
import (
    "num/methods"
    "num/vector"
)

p := vector.Vector2{0.1, 0.2, 0.28, 0.41, 0.98, 1.39, 1.93, 2.75, 3.01, 3.51}
a := vector.Vector2{0.089, 0.127, 0.144, 0.163, 0.189, 0.198, 0.206, 0.208, 0.209, 0.210}

params := methods.NonlinearFit(p, a, 0.1, 0.3, 0.1, 2.0, 0.001, 0.001)
if params == nil {
    fmt.Println("Fit failed")
} else {
    fmt.Printf("Best am: %v, best b: %v\n", (*params)[0], (*params)[1])
}
```

### Arguments

`p -> Vector2 ([]float64)` — vector of independent variable values (e.g., pressure)

`a -> Vector2 ([]float64)` — vector of dependent variable values (e.g., measured data)

`amMin -> float64` — minimum value of parameter ( a_m ) to search

`amMax -> float64` — maximum value of parameter ( a_m ) to search

`bMin -> float64` — minimum value of parameter ( b ) to search

`bMax -> float64` — maximum value of parameter ( b ) to search

`amStep -> float64` — step size for ( a_m ) in the grid search

`bStep -> float64` — step size for ( b ) in the grid search

### Returns 

`Vector2 ([]float64)` —  a slice containing the best-fit parameters ([a_m, b]); returns `nil` if the fit fails..

---

## Least Squares Solution (LSS)

Solves the linear least squares problem for a system \(A\vec{x} = \vec{y}\), where \(A\) is a matrix and \(\vec{y}\) is a vector. Returns the vector \(\vec{x}\) that minimizes the sum of squared residuals \(\|A\vec{x} - \vec{y}\|^2\). Internally, forms and solves the normal equations using your existing linear solver.

```go
import (
    "num/matrix"
    "num/methods"
    "num/vector"
)

A := matrix.NewMatrix(10)
// ... fill A with your data ...
y := vector.Vector2{ /* your data */ }

x := methods.LSS(A, y)
if x == nil {
    fmt.Println("Least squares solution failed")
} else {
    fmt.Printf("Solution: %v\n", x)
}
```

### Arguments

`A -> Matrix ([][]float64)` — the coefficient matrix of the system (size (m \times n))

`y -> Vector2 ([]float64)` — the right-hand side vector (length (m))

### Returns

`Vector2 ([]float64)` — the least squares solution vector (\vec{x}) (length (n)); returns nil if the solution fails.

