import logging

from matrix import Matrix
from vector import Vector2, fdiv

log = logging.getLogger("num")


def Gauss(a: Matrix, b: Vector2):
    n = len(b)
    if n != len(a) or n != len(a[0]):
        log.error("Mismatched lenghts")
        return None
    ab = a.Bind(b)
    if ab is None:
        log.error("ab is nil in Bind")
        return None

    for k in range(n - 1):
        for i in range(k + 1, n):
            c = -fdiv(ab[i][k], ab[k][k])
            for j in range(k, n + 1):
                ab[i][j] += c * ab[k][j]

    x = Vector2([0.0] * n)

    for i in range(n - 1, -1, -1):
        s = ab[i][n]
        for j in range(i + 1, n):
            s -= ab[i][j] * x[j]
        x[i] = fdiv(s, ab[i][i])
    return x
