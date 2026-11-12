import logging

from matrix import Matrix
from vector import Vector2, fdiv

log = logging.getLogger("num")


def GaussPivot(a: Matrix, b: Vector2):
    n = len(b)
    if n != len(a) or n != len(a[0]):
        log.error("Mismatched lenghts")
        return None
    ab = a.Bind(b)
    if ab is None:
        log.error("ab is nil in Bind")
        return None

    for k in range(n - 1):
        # Find pivot
        pivot = k
        maxVal = abs(ab[k][k])
        for r in range(k + 1, n):
            if abs(ab[r][k]) > maxVal:
                maxVal = abs(ab[r][k])
                pivot = r

        # Swap all columns, including augmented column
        if pivot != k:
            for j in range(n + 1):
                ab[k][j], ab[pivot][j] = ab[pivot][j], ab[k][j]

        # Elimination (all columns, including augmented)
        for i in range(k + 1, n):
            c = -fdiv(ab[i][k], ab[k][k])
            for j in range(k, n + 1):
                ab[i][j] += c * ab[k][j]

    # Back substitution
    x = Vector2([0.0] * n)
    x[n - 1] = fdiv(ab[n - 1][n], ab[n - 1][n - 1])
    for i in range(n - 2, -1, -1):
        s = 0.0
        for j in range(i + 1, n):
            s += ab[i][j] * x[j]
        x[i] = fdiv(ab[i][n] - s, ab[i][i])
    return x
