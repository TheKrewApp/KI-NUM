import logging
import math

import matrix
from matrix import Matrix
from vector import Vector2, fdiv

log = logging.getLogger("num")


def Jacobi(a: Matrix, b: Vector2, maxIter: int, tol: float):
    n = len(a)
    if n != len(a) or n != len(a[0]):
        log.error("Mismatched lenghts")
        return None
    x = Vector2([0.0] * n)
    x0 = Vector2([0.0] * n)
    for _ in range(maxIter):
        for i in range(n):
            s = 0.0
            for index, el in enumerate(a[i]):
                s += el * x0[index]
            x[i] = fdiv(b[i] - s + a[i][i] * x0[i], a[i][i])
        x0[:] = x

        Ax = matrix.MulVec(a, x0)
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
            return x0
    log.error("Did not converge")
    return None
