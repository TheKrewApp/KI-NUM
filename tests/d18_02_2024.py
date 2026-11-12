import logging
import math

import matrix
import methods
import plotting
from vector import Vector2

log = logging.getLogger("num")


def Main_18_02_2024():
    points = 10
    res = 100

    A = matrix.NewMatrix(points)
    y = Vector2([0.0] * points)

    for i in range(1, points + 1):
        for j in range(1, points + 1):
            x = float(i) - 1.0
            x = x * float(j)
            A[i - 1][j - 1] = math.cos(x) - float(j)
        y[i - 1] = math.sin(float(i))

    lss = methods.LSS(A, y)

    t = Vector2([0.0] * res)
    for i in range(1, res + 1):
        t[i - 1] = float(i) * float(points) / float(res)

    hv = methods.Horner(t, lss)
    g = plotting.NewGraph("Polynomial Interpolation", "x", "y")
    g.AddLine(t, hv, res, (255, 0, 0, 255), 2)

    # Save to PNG
    try:
        g.Save(12, 8, "18_02_2024.png")
    except Exception as e:
        log.error("Error saving graph: %s", e)
        return
