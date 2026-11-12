import math

import methods
import plotting
from matrix import Matrix


def main_18_02_2024() -> None:
    points = 10
    res = 100

    a = Matrix([math.cos((i - 1) * j) - j for j in range(1, points + 1)] for i in range(1, points + 1))
    y = [math.sin(i) for i in range(1, points + 1)]

    coefs = methods.lss(a, y)

    t = [i * points / res for i in range(1, res + 1)]
    hv = methods.horner(t, coefs)

    g = plotting.Graph("Polynomial Interpolation", "x", "y")
    g.add_line(t, hv, color="red", width=2)
    g.save("18_02_2024.png", 12, 8)
