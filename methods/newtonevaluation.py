import logging

from vector import Vector2

log = logging.getLogger("num")


def NewtonEvaluation(t: Vector2, x: Vector2, coef: Vector2):
    if len(x) == 0 or len(coef) == 0 or len(t) == 0:
        log.error("Nil values are not supported.")
        return None

    n = len(coef)
    m = len(t)
    res = Vector2([coef[n - 1]] * m)

    for i in range(n - 2, -1, -1):
        for j in range(m):
            res[j] = res[j] * (t[j] - x[i]) + coef[i]
    return res
