# Usecases

## Table of Content
0. [README](README.md)
1. [Usecases](usecases.md)
    - [Numerical Integration](#numerical-integration)
    - [Linear Systems Solvers](#linear-systems-solvers)
    - [Matrix Decomposition](#matrix-decomposition)
    - [Polynomial Interpolation](#polynomial-interpolation)
    - [Polynomial Evaluation](#polynomial_evaluation)

## Numerical Integration

- [Midpointrule](#Midpointrule)

## Linear Systems Solvers
 
- [Gauss](#Gauss)
    - Use for small to medium-sized, well-conditioned linear systems where you don’t expect zeros or very small numbers on the diagonal. It’s a direct method (gives an exact solution in finite steps).
- [GaussPivot](#GaussPivot)
    - Use when your system might have zeros or very small values on the diagonal, or if you want better numerical stability. Partial pivoting helps avoid division by small numbers and reduces rounding errors.
- [GaussSeidel](#GaussSeidel)
    - Use for large, sparse, or diagonally dominant systems. It’s an iterative method, so it’s good when you don’t need exact precision or when the system is too big for direct methods. Often converges faster than Jacobi.
- [Jacobi](#Jacobi)
    - Use for large, sparse, or diagonally dominant systems, especially if you want a simple, parallelizable iterative method. It’s less efficient than Gauss-Seidel but easier to implement in parallel.

## Matrix Decomposition

- [GaussLU](#GaussLU)
    - Use when you want to perform LU decomposition using Gaussian elimination and return a new matrix containing both L and U factors, leaving the original matrix unchanged. Good for functional-style code or when you need to preserve the input.
- [LUDecompose](#LUDecompose)
    - Use when you want to decompose a matrix in-place for memory efficiency, especially in object-oriented code. This method modifies the original matrix to store the LU factors directly.

## Polynomial interpolation

- [Lagrange](#lagrange)
    - Use for a straightforward, formula-based approach to interpolation. Good for small datasets and when you want a direct mathematical expression, but not efficient for repeated evaluations or large numbers of points.
- [Vandermonde](#vandermonde)
    - Use when you want to solve for polynomial coefficients by setting up and solving a linear system with a Vandermonde matrix. Suitable for small systems, but can be numerically unstable for large datasets or closely spaced points.
- [NewtonInterpolation](#newtoninterpolation)
    - Use when you want efficient, incremental interpolation—especially if you may add new data points later. Newton’s method is numerically stable and allows for fast evaluation using divided differences.


## Polynomial Evaluation
- [Horner](#horner)
    - Use for fast and numerically stable evaluation of polynomials in standard (power) form. Ideal when you have explicit coefficients for ( a_0 + a_1x + a_2x^2 + \ldots ).
- [NewtonEvaluation](#newtonevaluation)
    - Use for efficient evaluation of polynomials in Newton’s form, especially when you have divided difference coefficients from Newton interpolation. Useful if you’re working with Newton’s method or need to add points incrementally.

