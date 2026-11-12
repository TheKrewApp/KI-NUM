import logging
import math

import matrix
from matrix import Matrix
from vector import Vector2

log = logging.getLogger("num")


def GaussSeidel(a: Matrix, b: Vector2, maxIter: int, tol: float):
    n = len(b)
    if n != len(a) or n != len(a[0]):
        log.error("Mismatched lenghts")
        return None
    x = Vector2([0.0] * n)
    # max iterations
    for _ in range(maxIter):
        for i in range(n):
            s = 0.0
            for k in range(len(a[i])):
                if k != i:
                    s += a[i][k] * x[k]
            if a[i][i] == 0:
                log.error("Zero diagonal element in GaussSeidel")
                return None
            x[i] = (b[i] - s) / a[i][i]

        Ax = matrix.MulVec(a, x)
        if Ax is None:
            log.error("Ax is nil in MulVec")
            return None
        for v in Ax:
            if math.isnan(v) or math.isinf(v):
                log.error("Did not converge")
                return None

        s = 0.0
        for i in range(len(Ax)):
            s += abs(Ax[i] - b[i])
        # tolerance
        if s < tol:
            return x
    log.error("Did not converge")
    return None
