from typing import Callable


def simpson_rule(f: Callable[[float], float], a: float, b: float, n: int) -> float:
    if n < 2 or n % 2:
        raise ValueError("n must be even and >= 2")

    h = (b - a) / n
    s = f(a) + f(b) + sum((4 if i % 2 else 2) * f(a + i * h) for i in range(1, n))
    return s * h / 3
