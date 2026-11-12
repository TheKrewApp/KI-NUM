from matrix import Matrix
from vector import Vector

from ._checks import square_system


def gauss(a: Matrix, b: Vector) -> Vector:
    """Solve Ax = b by Gaussian elimination (no pivoting)."""
    a = square_system(a, b)
    n = len(b)
    ab = a.bind(b)

    for k in range(n - 1):
        for i in range(k + 1, n):
            c = -ab[i][k] / ab[k][k]
            for j in range(k, n + 1):
                ab[i][j] += c * ab[k][j]

    x = [0.0] * n
    for i in reversed(range(n)):
        s = ab[i][n] - sum(ab[i][j] * x[j] for j in range(i + 1, n))
        x[i] = s / ab[i][i]
    return x
