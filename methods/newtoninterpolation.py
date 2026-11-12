import logging

from vector import Vector2, fdiv

log = logging.getLogger("num")


def NewtonInterpolation(x: Vector2, y: Vector2):
    if len(x) == 0 or len(y) == 0:
        log.error("Nil values are not supported.")
        return None
    n = len(x)
    coef = Vector2(y[:n]) + Vector2([0.0] * max(0, n - len(y)))

    for i in range(1, n):
        for j in range(n - 1, i - 1, -1):
            coef[j] = fdiv(coef[j] - coef[j - 1], x[j] - x[j - i])

    return coef
