from matrix import Matrix
from vector import Vector

from .gausspivot import gauss_pivot


def lsa(x: Vector, y: Vector, n: int) -> Vector:
    """Least squares polynomial with n coefficients (a0 ... a_{n-1})."""
    if not x or not y:
        raise ValueError("empty input is not supported")
    if len(x) != len(y):
        raise ValueError("mismatched lengths of x and y are not supported")
    if n <= 0:
        raise ValueError("n must be positive")

    a = Matrix([sum(xk ** (i + j) for xk in x) for j in range(n)] for i in range(n))
    b = [sum(yk * xk**i for xk, yk in zip(x, y)) for i in range(n)]
    return gauss_pivot(a, b)
