# KI-NUM

## Table of Content
1. [**Usecases**](usecases.md)
    - [Numerical Integration](usecases.md#numerical-integration)
    - [Linear Systems Solvers](usecases.md#linear-systems-solvers)
    - [Matrix Decomposition](usecases.md#matrix-decomposition)
    - [Polynomial Interpolation](usecases.md#polynomial-interpolation)
    - [Polynomial Evaluation](usecases.md#polynomial_evaluation)
    - [Polynomial Approximation](usecases.md#polynomial-approximation)
    - [Root Finding](usecases.md#root-finding)
    - [ODE Solvers](usecases.md#ode-solvers)
    - [Nonlinear Regression](usecases.md#nonlinear-regression)
2. [**Methods**](methods.md)
    - [Midpointrule](methods.md#midpointrule)
    - [Gauss](methods.md#gauss)
    - [GaussPivot](methods.md#gausspivot)
    - [GaussLU](methods.md#gausslu)
    - [GaussSeidel](methods.md#gaussseidel)
    - [Jacobi](methods.md#jacobi)
    - [LUDecompose](methods.md#ludecompose)
    - [Lagrange](methods.md#lagrange)
    - [Vandermonde](methods.md#vandermonde)
    - [Horner](methods.md#horner)
    - [NewtonInterpolation](methods.md#newtoninterpolation)
    - [NewtonEvaluation](methods.md#newtonevaluation)
    - [SimpsonRule](methods.md#simpsonrule)
    - [Least Squares Approximation (LSA)](methods.md#least-squares-approximation-lsa)
    - [Bisection](methods.md#bisection)
    - [EulerStep](methods.md#eulerstep)
    - [NonlinearFit](methods.md#nonlinearfit)
    - [Least Squares Solution (LSS)](methods.md#least-squares-solution-lss)
3. [**Documents**](#documents)

## Usage

### How to Identify Which Method to Use
1. Numerical Integration
    - **Task**: Compute a definite integral (area under a curve).
    - **Methods**: MidpointRule, SimpsonRule, TrapezoidalRule
    - **Clues**: You see an integral sign, e.g. (\int_a^b f(x) dx).

2. Root-Finding
   - **Task**: Find where a function equals zero or where two curves intersect.
   - **Methods**: Bisection, Newton, Secant
   - **Clues**: You see “find ( x ) such that ( f(x) = 0 )” or “intersection”.

3. Solving Linear Systems
   - **Task**: Solve ( A\vec{x} = \vec{b} ) for ( \vec{x} ).
   - **Methods**: Gauss, GaussPivot, Jacobi, GaussSeidel, LSS
   - **Clues**: You see a system of equations or a matrix equation. Use LSS if any cell on diagonal is 0.

4. ODE Solving
   - **Task**: Solve ( y'(x) = f(x, y) ) with initial/boundary conditions.
   - **Methods**: EulerStep, RungeKutta
   - **Clues**: You see a differential equation, e.g. ( y'(x) = ... ).

5. Interpolation
   - **Task**: Find a function that passes through all given data points.
   - **Methods**: Lagrange, NewtonInterpolation, Vandermonde
   - **Clues**: “Interpolate”, “find a polynomial through these points”.

6. Approximation/Regression
   - **Task**: Find a function that best fits data (not necessarily passing through all points).
   - **Methods**: LSA (for polynomials), NonlinearFit (for nonlinear models)
   - **Clues**: “Best fit”, “approximate”, “regression”, “least squares”.



## Documents

- [Radek Kučera, Zuzana Morávková - Numerická matematika](assets/FINALNI_VERZE_CD.pdf)
- [Jiří Felcman - Numerická matematika](assets/nm.pdf)
- [Miroslav Vicher - Numerika](assets/NUMER.PDF)
- [Vladimír Janovský - Úvod do numerické matematiky](assets/script_num.pdf)
- [Miroslav Vicher - NUMERICKÁ MATEMATIKA](assets/vicher_nm1.pdf)
