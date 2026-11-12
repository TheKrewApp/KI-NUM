import logging

log = logging.getLogger("num")


def Bisection(f, a: float, b: float, tol: float, maxIter: int):
    fa = f(a)
    fb = f(b)
    if fa * fb > 0:
        log.error("No sign change, can't guarantee a root")
        return None

    for _ in range(maxIter):
        c = (a + b) / 2
        fc = f(c)

        if abs(fc) < tol or (b - a) / 2 < tol:
            return c

        if fa * fc < 0:
            b = c
            fb = fc
        else:
            a = c
            fa = fc
    log.error("Did not converge")
    return None
