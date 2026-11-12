import logging

from vector import Vector2, fdiv

log = logging.getLogger("num")


def Lagrange(t: Vector2, x: Vector2, y: Vector2):
    if len(x) != len(y):
        log.error("Mismatched lengths for x and y.")
        return None

    ln = len(x)
    lt = len(t)

    if ln == 0 or lt == 0:
        log.error("Nil values are not supported.")
        return None

    total = Vector2([0.0] * lt)
    for k in range(lt):
        for i in range(ln):
            m = 1.0
            for j in range(ln):
                if j != i:
                    m *= fdiv(t[k] - x[j], x[i] - x[j])
            total[k] += y[i] * m
    return total
