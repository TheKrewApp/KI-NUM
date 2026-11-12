import math
from typing import Callable


def test_f(x: float) -> float:
    return x**2 * math.sin(x)


def midpoint_rule(f: Callable[[float], float], a: float, b: float, n: int) -> float:
    if n < 1:
        raise ValueError("n must be >= 1")

    h = (b - a) / n
    return h * sum(f(a + h * i - h / 2) for i in range(1, n + 1))
