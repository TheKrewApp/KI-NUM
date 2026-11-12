import logging
import math

import matrix
from vector import Vector2

from .gausspivot import GaussPivot

log = logging.getLogger("num")


def LSA(x: Vector2, y: Vector2, n: int):
    if len(x) == 0 or len(y) == 0:
        log.error("Nil values are not supported.")
        return None

    if len(x) != len(y):
        log.error("Mismatched lenghts of X and Y are not supported.")
        return None

    if n <= 0:
        log.error("Unsupported values has been found in n.")
        return None

    A = matrix.NewMatrix(n)
    b = Vector2([0.0] * n)

    for i in range(n):
        for j in range(n):
            s = 0.0
            for k in range(len(x)):
                s += math.pow(x[k], float(i + j))
            A[i][j] = s
        s = 0.0
        for k in range(len(x)):
            s += y[k] * math.pow(x[k], float(i))
        b[i] = s
    return GaussPivot(A, b)
