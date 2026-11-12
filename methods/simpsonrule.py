import logging

log = logging.getLogger("num")


def SimpsonRule(f, a: float, b: float, n: int):
    if n < 2 or n % 2 != 0:
        log.error("Unsupported value for n. Must be even and >= 2.")
        return None
    h = (b - a) / float(n)
    s = f(a) + f(b)
    for i in range(1, n):
        x = a + float(i) * h
        if i % 2 == 0:
            s += 2 * f(x)
        else:
            s += 4 * f(x)
    return s * h / 3
