import logging
import math

log = logging.getLogger("num")


def TestF(x: float) -> float:
    return math.pow(x, 2) * math.sin(x)


def MidpointRule(f, a: float, b: float, n: int):
    if n < 1:
        log.error("Unsupported value for n. Must be n >= 1.")
        return None

    h = (b - a) / float(n)
    s = 0.0
    for i in range(1, n + 1):
        s += f(a + (h * float(i)) - (h / 2))
    return h * s
