import math

import methods


def inner(alpha: float) -> float:
    return methods.simpson_rule(lambda x: math.exp(-alpha * x) * math.sin(x), 0, 2 * math.pi, 100)


def outer(p: float) -> float:
    return methods.simpson_rule(inner, 0, p, 100)


def f(p: float) -> float:
    return outer(p) - 1.31848


def main_16_02_2024() -> None:
    print(methods.bisection(f, 0, 20, 1e-6, 100))
