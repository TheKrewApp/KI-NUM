import logging

import matrix
from vector import Vector2

from .gausspivot import GaussPivot

log = logging.getLogger("num")


def Vandermonde(x: Vector2, y: Vector2):
    if len(x) == 0 or len(y) == 0:
        log.error("Nil values are not supported.")
        return None
    n = len(x)
    A = matrix.NewMatrix(n)
    A.Fill(1)

    for j in range(1, n):
        for i in range(n):
            A[i][j] = A[i][j - 1] * x[i]

    return GaussPivot(A, y)
