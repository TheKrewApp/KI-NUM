from matrix import Matrix
from vector import Vector

from ._checks import square_system


def gauss_pivot(a: Matrix, b: Vector) -> Vector:
    """Solve Ax = b by Gaussian elimination with partial pivoting."""
    a = square_system(a, b)
    n = len(b)
    ab = a.bind(b)

    for k in range(n - 1):
        # Find pivot and swap whole rows (including the augmented column)
        pivot = max(range(k, n), key=lambda r: abs(ab[r][k]))
        ab[k], ab[pivot] = ab[pivot], ab[k]

        # Elimination (all columns, including augmented)
        for i in range(k + 1, n):
            c = -ab[i][k] / ab[k][k]
            for j in range(k, n + 1):
                ab[i][j] += c * ab[k][j]

    # Back substitution
    x = [0.0] * n
    for i in reversed(range(n)):
        s = sum(ab[i][j] * x[j] for j in range(i + 1, n))
        x[i] = (ab[i][n] - s) / ab[i][i]
    return x
