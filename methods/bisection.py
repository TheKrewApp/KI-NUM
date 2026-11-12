from typing import Callable


def bisection(f: Callable[[float], float], a: float, b: float, tol: float, max_iter: int) -> float:
    """Find a root of f in [a, b]. Raises ValueError without a sign change,
    RuntimeError if it does not converge."""
    fa = f(a)
    if fa * f(b) > 0:
        raise ValueError("no sign change, can't guarantee a root")

    for _ in range(max_iter):
        c = (a + b) / 2
        fc = f(c)

        if abs(fc) < tol or (b - a) / 2 < tol:
            return c

        if fa * fc < 0:
            b = c
        else:
            a, fa = c, fc
    raise RuntimeError("did not converge")
