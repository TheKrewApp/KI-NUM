# KI-NUM

## Table of Content
1. [Usecases](#usecases)
    - [Numerical Integration](#numerical-integration)
    - [Linear Systems Solvers](#linear-systems-solvers)
    - [Matrix Decomposition](#matrix-decomposition)
2. [Methods](#methods)
    - [Midpointrule](#midpointrule)
    - [Gauss](#gauss)
    - [GaussPivot](#gausspivot)
    - [GaussLU](#gausslu)
    - [GaussSeidel](#gaussseidel)
    - [Jacobi](#jacobi)
    - [LUDecompose](#ludecompose)
3. [Documents](#documents)

## Usecases

### Numerical Integration

- [Midpointrule](#Midpointrule)

### Linear Systems Solvers

- [Gauss](#Gauss)
- [GaussPivot](#GaussPivot)
- [GaussSeidel](#GaussSeidel)
- [Jacobi](#Jacobi)

### Matrix Decomposition

- [GaussLU](#GaussLU)
- [LUDecompose](#LUDecompose)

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

## Documents

- [Radek Kučera, Zuzana Morávková - Numerická matematika](assets/FINALNI_VERZE_CD.pdf)
- [Jiří Felcman - Numerická matematika](assets/nm.pdf)
- [Miroslav Vicher - Numerika](assets/NUMER.PDF)
- [Vladimír Janovský - Úvod do numerické matematiky](assets/script_num.pdf)
- [Miroslav Vicher - NUMERICKÁ MATEMATIKA](assets/vicher_nm1.pdf)
