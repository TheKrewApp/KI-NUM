import logging

from vector import Vector2

log = logging.getLogger("num")


def EulerStep(f, x0: float, y0: float, h: float, n: int):
    if n < 1:
        log.error("Number of steps n must be >= 1.")
        return None
    ys = Vector2([0.0] * (n + 1))
    ys[0] = y0
    x = x0
    y = y0
    for i in range(1, n + 1):
        y = y + h * f(x, y)
        x = x + h
        ys[i] = y
    return ys
