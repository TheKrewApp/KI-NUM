from matrix import Matrix, mul, mul_vec, transpose
from vector import Vector

from .gausspivot import gauss_pivot


def lss(a: Matrix, y: Vector) -> Vector:
    """Solve the least squares problem A x = y via the normal equations."""
    at = transpose(a)
    return gauss_pivot(mul(at, a), mul_vec(at, y))
