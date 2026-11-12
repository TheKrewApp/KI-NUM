from itertools import accumulate, repeat
from operator import mul

from matrix import Matrix
from vector import Vector

from .gausspivot import gauss_pivot


def vandermonde(x: Vector, y: Vector) -> Vector:
    """Coefficients (lowest degree first) of the polynomial through (x, y)."""
    if not x or not y:
        raise ValueError("empty input is not supported")

    n = len(x)
    a = Matrix(list(accumulate(repeat(xi, n - 1), mul, initial=1.0)) for xi in x)
    return gauss_pivot(a, y)
