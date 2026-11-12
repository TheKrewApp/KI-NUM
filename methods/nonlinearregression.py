import math

from vector import Vector2, fdiv


def NonlinearFit(p: Vector2, a: Vector2, amMin, amMax, bMin, bMax, amStep, bStep):
    """NonlinearFit fits the model a(p) = am * b * p / (1 + b * p)
    to the data (p, a) by minimizing the sum of squared errors.
    Returns the best (am, b) as a list: [am, b]."""
    bestErr = math.inf
    bestAm = 0.0
    bestB = 0.0

    am = amMin
    while am <= amMax:
        b = bMin
        while b <= bMax:
            err = 0.0
            for i in range(len(p)):
                model = fdiv(am * b * p[i], 1 + b * p[i])
                diff = a[i] - model
                err += diff * diff
            if err < bestErr:
                bestErr = err
                bestAm = am
                bestB = b
            b += bStep
        am += amStep
    return Vector2([bestAm, bestB])
