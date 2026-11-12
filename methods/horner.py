import logging

from vector import Vector2

log = logging.getLogger("num")


def Horner(t: Vector2, coefs: Vector2):
    if len(t) == 0 or len(coefs) == 0:
        log.error("Nil values are not supported.")
        return None

    res = Vector2([0.0] * len(t))
    for i in range(len(t)):
        acc = coefs[-1]
        for j in range(len(coefs) - 2, -1, -1):
            acc = acc * t[i] + coefs[j]
        res[i] = acc
    return res
