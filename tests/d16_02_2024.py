import math

import methods


def inner(alpha: float) -> float:
    def f(x):
        return math.exp(-alpha * x) * math.sin(x)

    return methods.SimpsonRule(f, 0, 2 * math.pi, 100)


def outter(p: float) -> float:
    def g(alpha):
        return inner(alpha)

    return methods.SimpsonRule(g, 0, p, 100)


def f(p: float) -> float:
    return outter(p) - 1.31848


def Main_16_02_2024():
    p = methods.Bisection(f, 0, 20, 1e-6, 100)

    print(p)
