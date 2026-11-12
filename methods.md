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

Function names are `snake_case` (e.g. `GaussPivot` -> `gauss_pivot`). Invalid input raises `ValueError`; iterative methods raise `RuntimeError` when they do not converge.

## MidpointRule

estimate the value of an integral

```python
import math

import methods

def f(x):
    return math.pow(x, 2) * math.sin(x)

result = methods.midpoint_rule(f, 0, math.pi, 10000)
print(result)  # Output: ≈ 5.8696
```

### Arguments

`f -> f(x: float) -> float` is integrated function

`a -> float` is lower limit of integration

`b -> float` is upper limit of integration

`n -> int` is number of subintervals (n > 0)


### Returns 

`float` - the estimated value of the definite integral of `f` over `[a, b]`; raises `ValueError` if `n < 1`

---

## Gauss

Solve a system of linear equations (Ax = b) using Gaussian elimination.

```python
import methods
from matrix import Matrix
from vector import Vector

A = Matrix([
    [2, 1, -1],
    [-3, -1, 2],
    [-2, 1, 2],
])
b = [8, -11, -3]

x = methods.gauss(A, b)
print(x)  # Output: [2.0, 3.0, -1.0] (up to rounding)
```

### Arguments

`A -> Matrix (list[list[float]])` is coefficient matrix (A)

`b -> Vector (list[float])` is right-hand side vector (b)

### Returns 

`Vector (list[float])` - the solution vector `x` to the linear system `Ax = b`.

---

## GaussPivot

Like `gauss`, but uses partial pivoting for better numerical stability.

```python
import methods
from matrix import Matrix
from vector import Vector

A = Matrix([
    [2, 1, -1],
    [-3, -1, 2],
    [-2, 1, 2],
])
b = [8, -11, -3]

x = methods.gauss_pivot(A, b)
print(x)  # Output: [2.0, 3.0, -1.0] (up to rounding)
```

### Arguments

`A -> Matrix (list[list[float]])` is coefficient matrix (A)

`b -> Vector (list[float])` is right-hand side vector (b)


### Returns 

`Vector (list[float])` — the solution vector `x` to the linear system `Ax = b`, using partial pivoting.

---

## GaussLU

Performs LU decomposition of matrix (A) (factorizes (A = LU)). The input matrix is copied, not modified.

```python
import methods
from matrix import Matrix

A = Matrix([
    [2, 1, -1],
    [-3, -1, 2],
    [-2, 1, 2],
])

LU = methods.gauss_lu(A)
# LU.from_lu() mutates the LU matrix back into A
LU.from_lu()
print(LU)  # Output: [[2, 1, -1], [-3, -1, 2], [-2, 1, 2]] (up to rounding)
```

### Arguments

`A -> Matrix (list[list[float]])` is coefficient matrix (A)

### Returns 

`Matrix (list[list[float]])` — the LU-decomposed matrix (combined L and U factors).

---

## GaussSeidel

Solves a system of linear equations (Ax = b) using the Gauss-Seidel iterative method.

```python
import methods
from matrix import Matrix
from vector import Vector

A = Matrix([
    [4, 1, 2],
    [1, 3, 1],
    [0, 1, 5],
])
b = [4, 5, 6]

max_iter = 100_000_000
tol = 1e-12

x = methods.gauss_seidel(A, b, max_iter, tol)
print(x)  # Output: [0.2075471698113207, 1.2830188679245282, 0.9433962264150944]
```

### Arguments

`A -> Matrix (list[list[float]])` is coefficient matrix (A)

`b -> Vector (list[float])` is right-hand side vector (b)

`max_iter -> int` is limit for iterations to stop endless loop

`tol -> float` is tolerance limit for output calculation

### Returns 

`Vector (list[float])` — the approximate solution vector `x` to the linear system `Ax = b`.

---

## Jacobi

Solves a system of linear equations (Ax = b) using the Jacobi iterative method.

```python
import methods
from matrix import Matrix
from vector import Vector

A = Matrix([
    [4, 1, 2],
    [1, 3, 1],
    [0, 1, 5],
])
b = [4, 5, 6]

max_iter = 100_000_000
tol = 1e-12

x = methods.jacobi(A, b, max_iter, tol)
print(x)  # Output: [0.20754716981132082, 1.2830188679245282, 0.9433962264150944]
```

### Arguments

`A -> Matrix (list[list[float]])` is coefficient matrix (A)

`b -> Vector (list[float])` is right-hand side vector (b)

`max_iter -> int` is limit for iterations to stop endless loop

`tol -> float` is tolerance limit for output calculation

### Returns 

`Vector (list[float])` — the approximate solution vector `x` to the linear system `Ax = b`.

---

## LUDecompose

Performs LU decomposition of matrix (A) (factorizes (A = LU)) in place.

```python
from matrix import Matrix

A = Matrix([
    [2, 1, -1],
    [-3, -1, 2],
    [-2, 1, 2],
])

# A.lu_decompose() mutates original Matrix
A.lu_decompose()
# A.from_lu() mutates original Matrix
A.from_lu()
print(A)  # Output: [[2, 1, -1], [-3, -1, 2], [-2, 1, 2]] (up to rounding)
```

### Returns 

`None` (mutates the matrix in place) — the original matrix is overwritten with its LU decomposition.

--- 

## Lagrange 

Constructs the unique interpolating polynomial that passes through a given set of points using the Lagrange basis formula, and evaluates it at the points `t`.

```python
import methods
from vector import Vector

x = [0, 1, 2]
y = [1, 2, 0]
t = [0, 0.5, 1, 1.5, 2]

values = methods.lagrange(t, x, y)
print(values)  # Output: [1.0, 1.875, 2.0, 1.375, 0.0]
```

### Arguments

`t -> Vector (list[float])` is vector of points on (X)-axis at which to evaluate the polynomial

`x -> Vector (list[float])` is vector of data points on the (X)-axis

`y -> Vector (list[float])` is vector of data points on the (Y)-axis

### Returns 

`Vector (list[float])` — the interpolated values at each point in `t`.

### Plotting

```python
import math

import methods
import plotting
from vector import Vector

points = 10
res = 100

x = [float(i) for i in range(points)]
y = [math.cos(v) for v in x]

t = [i * (points - 1) / (res - 1) for i in range(res)]

l = methods.lagrange(t, x, y)

# Create plot
g = plotting.Graph("Polynomial Interpolation", "x", "y")

# Add scatter plot for original data points
# add_scatter(x, y, color)
g.add_scatter(x, y, color="tab:purple")

# Add line plot for the interpolation
# add_line(x, y, color, width)
g.add_line(t, l, color="tab:blue", width=1)

# Save to PNG (filename, width, height in inches)
g.save("interpolation.png", 12, 8)
```
---

## Vandermonde

Finds the coefficients of the interpolating polynomial that passes through a set of points by solving a linear system with the Vandermonde matrix.

```python
import methods
from vector import Vector

x = [1, 2, 3, 4, 5, 6]
y = [5, 5.1, 5.2, 5, 4.5, 4.2]

v = methods.vandermonde(x, y)

print(v)  # Output: [5.30000000000001, -0.6183333333333527, 0.3625000000000129, -0.03333333333333737, -0.012499999999999413, 0.0016666666666666347]
```

### Arguments

`x -> Vector (list[float])` is vector of data points on the (X)-axis

`y -> Vector (list[float])` is vector of data points on the (Y)-axis

### Returns 

`Vector (list[float])` — the coefficients of the interpolating polynomial (from lowest to highest degree).

### Plotting

To plot the resulting polynomial, use the coefficients with Horner for efficient evaluation at any set of X values.

---

## Horner

Efficiently evaluates a polynomial at one or more points using Horner’s method.

```python
import methods
from vector import Vector

x = [1, 2, 3, 4, 5, 6]
y = [5, 5.1, 5.2, 5, 4.5, 4.2]

v = methods.vandermonde(x, y)

h = methods.horner(x, v)

print(h)  # Output: [5.0, 5.1, 5.2, 5.0, 4.5, 4.2] (up to rounding)
```

### Arguments

`t -> Vector (list[float])` is vector of points on (X)-axis at which to evaluate the polynomial

`coefs -> Vector (list[float])` is vector of coefficients of the polynomial (from lowest to highest degree)

### Returns 

`Vector (list[float])` — the polynomial (Y-axis) values at each point on (X)-axis

### Plotting

```python
import math

import methods
import plotting
from vector import Vector

points = 10
res = 100

x = [float(i) for i in range(points)]
y = [math.cos(v) for v in x]

t = [i * (points - 1) / (res - 1) for i in range(res)]

v = methods.vandermonde(x, y)
hv = methods.horner(t, v)

# Create plot
g = plotting.Graph("Polynomial Interpolation", "x", "y")

# Add scatter plot for original data points
# add_scatter(x, y, color)
g.add_scatter(x, y, color="tab:purple")

# Add line plot for the interpolation
# add_line(x, y, color, width)
g.add_line(t, hv, color="tab:blue", width=1)

# Save to PNG (filename, width, height in inches)
g.save("interpolation.png", 12, 8)
```

---

## NewtonInterpolation

Computes the coefficients (divided differences) for the Newton interpolating polynomial that passes through a given set of points.

```python
import methods
from vector import Vector

x = [0, 1, 2]
y = [1, 2, 0]

coef = methods.newton_interpolation(x, y)
print(coef)  # Output: [1, 1.0, -1.5]
```

### Arguments

`x -> Vector (list[float])` is vector of data points on the (X)-axis

`y -> Vector (list[float])` is vector of data points on the (Y)-axis


### Returns 

`Vector (list[float])` — the Newton polynomial coefficients (divided differences).

### Plotting

To plot the resulting polynomial, use the coefficients with NewtonEvaluation for efficient evaluation at any set of X values.


--- 

## NewtonEvaluation

Evaluates the Newton interpolating polynomial (using the coefficients from NewtonInterpolation) at given points.

```python
import methods
from vector import Vector

x = [0, 1, 2]
coef = [1, 1, -1.5]
t = [0, 0.5, 1, 1.5, 2]

values = methods.newton_evaluation(t, x, coef)
print(values)  # Output: [1.0, 1.375, 2.0, 1.875, 0.0]
```

### Arguments

`t -> Vector (list[float])` is vector of points on (X)-axis at which to evaluate the polynomial

`x -> Vector (list[float])` is vector of data points on the (X)-axis

`coefs -> Vector (list[float])` is vector of coefficients of the polynomial (from lowest to highest degree)

### Returns 

`Vector (list[float])` — the interpolated values at each point in `t`.

### Plotting

```python
import math

import methods
import plotting
from vector import Vector

points = 10
res = 100

x = [float(i) for i in range(points)]
y = [math.cos(v) for v in x]

t = [i * (points - 1) / (res - 1) for i in range(res)]

n = methods.newton_interpolation(x, y)
nv = methods.newton_evaluation(t, x, n)

# Create plot
g = plotting.Graph("Newton Evaluation", "x", "y")

# Add scatter plot for original data points
# add_scatter(x, y, color)
g.add_scatter(x, y, color="tab:purple")

# Add line plot for the interpolation
# add_line(x, y, color, width)
g.add_line(t, nv, color="tab:blue", width=1)

# Save to PNG (filename, width, height in inches)
g.save("evaluation.png", 12, 8)
```

---

## Least Squares Approximation (LSA)
Computes the coefficients of the polynomial of specified degree that best fits a set of data points in the least squares sense. The resulting polynomial minimizes the sum of squared differences between the data points and the polynomial values.

```python
import methods
from vector import Vector

x = [0, 1, 2, 3]
y = [1, 2, 0, 4]

n = 2  # number of coefficients (a0, a1)
coef = methods.lsa(x, y, n)
print(coef)  # Output: ≈ [0.7, 0.7]
```

### Arguments

`x -> Vector (list[float])` is vector of data points on the (X)-axis

`y -> Vector (list[float])` is vector of data points on the (Y)-axis

`n -> int` is the number of coefficients of the approximating polynomial (degree + 1)


### Returns 

`Vector (list[float])` — the coefficients of the least squares polynomial, ordered from constant term up (a₀, a₁, ..., aₙ₋₁).

### Plotting 

To plot the resulting polynomial, use the coefficients with Horner for efficient evaluation at any set of X values.

---

## SimpsonRule

Numerically approximates the definite integral of a function over a given interval using the composite Simpson’s rule. This method is highly accurate for smooth functions and polynomials up to degree three, provided the number of subintervals is even.

```python
import math

import methods

def f(x):
    return math.pow(x, 2) * math.sin(x)

result = methods.simpson_rule(f, 0, math.pi, 10000)
print(result)  # Output: ≈ 5.8696
```

### Arguments

`f -> f(x: float) -> float` is integrated function

`a -> float` is lower limit of integration

`b -> float` is upper limit of integration

`n -> int` is number of subintervals (must be even and >= 2)


### Returns 

`float` - the estimated value of the definite integral of `f` over `[a, b]`

---

## Bisection

Finds a root of a continuous function ( f(x) ) in a given interval ([a, b]) using the bisection method. The function must have opposite signs at the endpoints (i.e., ( f(a) \cdot f(b) < 0 )). The method iteratively narrows the interval until the root is found within a specified tolerance.

```python
import methods

def f(x):
    return x * x - 2  # Root at sqrt(2)

try:
    print(methods.bisection(f, 0, 2, 1e-8, 100))  # Output: ≈ 1.4142
except (ValueError, RuntimeError) as e:
    print(f"No root found: {e}")
```
### Arguments

`f -> f(x: float) -> float` — the function whose root is searched

`a -> float` — left end of the interval

`b -> float` — right end of the interval

`tol -> float` — tolerance

`max_iter -> int` — maximum number of iterations

### Returns 

`float` — the approximate root. Raises `ValueError` if there is no sign change and `RuntimeError` if it does not converge.

---

## EulerStep

Numerically solves an ordinary differential equation (ODE) of the form ( y' = f(x, y) ) with a given initial value using the explicit Euler method. Returns the sequence of ( y ) values at each step.

```python
import methods

def f(x, y):
    return y - x  # Example: y' = y - x

ys = methods.euler_step(f, 0, 1, 0.1, 10)
print(ys)  # Output: list of y values at each step
```

### Arguments

`f -> f(x: float, y: float) -> float` — right-hand side of the ODE ( y' = f(x, y) )

`x0 -> float` — initial value of ( x )

`y0 -> float` — initial value of ( y )

`h -> float` — step size

`n -> int` — number of steps (must be >= 1)

### Returns 

`Vector (list[float])` — a list of ( y ) values at each step (length n+1); raises `ValueError` if input is invalid.

---

## NonlinearFit

Fits a nonlinear model of the form ( a(p) = a_m \frac{b p}{1 + b p} ) to experimental data by minimizing the sum of squared errors between the model and the data. Uses a grid search over specified parameter ranges to find the best-fit parameters.

```python
import methods
from vector import Vector

p = [0.1, 0.2, 0.28, 0.41, 0.98, 1.39, 1.93, 2.75, 3.01, 3.51]
a = [0.089, 0.127, 0.144, 0.163, 0.189, 0.198, 0.206, 0.208, 0.209, 0.210]

params = methods.nonlinear_fit(p, a, 0.1, 0.3, 0.1, 2.0, 0.001, 0.001)
print(f"Best am: {params[0]}, best b: {params[1]}")
```

### Arguments

`p -> Vector (list[float])` — vector of independent variable values (e.g., pressure)

`a -> Vector (list[float])` — vector of dependent variable values (e.g., measured data)

`am_min -> float` — minimum value of parameter ( a_m ) to search

`am_max -> float` — maximum value of parameter ( a_m ) to search

`b_min -> float` — minimum value of parameter ( b ) to search

`b_max -> float` — maximum value of parameter ( b ) to search

`am_step -> float` — step size for ( a_m ) in the grid search

`b_step -> float` — step size for ( b ) in the grid search

### Returns 

`Vector (list[float])` —  a list containing the best-fit parameters ([a_m, b]).

---

## Least Squares Solution (LSS)

Solves the linear least squares problem for a system \(A\vec{x} = \vec{y}\), where \(A\) is a matrix and \(\vec{y}\) is a vector. Returns the vector \(\vec{x}\) that minimizes the sum of squared residuals \(\|A\vec{x} - \vec{y}\|^2\). Internally, forms and solves the normal equations using `gauss_pivot`.

```python
import methods
from matrix import Matrix
from vector import Vector

A = Matrix([
    [1, 2],
    [1, 3],
    [1, 4],
])
y = [1, 2, 2]

x = methods.lss(A, y)
print(f"Solution: {x}")  # Output: Solution: [0.1666..., 0.5]
```

### Arguments

`A -> Matrix (list[list[float]])` — the coefficient matrix of the system (size (m \times n))

`y -> Vector (list[float])` — the right-hand side vector (length (m))

### Returns

`Vector (list[float])` — the least squares solution vector (\vec{x}) (length (n)).
