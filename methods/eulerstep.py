from typing import Callable

from vector import Vector


def euler_step(f: Callable[[float, float], float], x0: float, y0: float, h: float, n: int) -> Vector:
    """Explicit Euler method; returns the n + 1 values y_0 ... y_n."""
    if n < 1:
        raise ValueError("number of steps n must be >= 1")
    x, y = x0, y0
    ys = [y]
    for _ in range(n):
        y += h * f(x, y)
        x += h
        ys.append(y)
    return ys
