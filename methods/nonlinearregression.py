import math
from typing import Iterator

from vector import Vector


def _frange(start: float, stop: float, step: float) -> Iterator[float]:
    value = start
    while value <= stop:
        yield value
        value += step


def nonlinear_fit(
    p: Vector, a: Vector,
    am_min: float, am_max: float, b_min: float, b_max: float,
    am_step: float, b_step: float,
) -> Vector:
    """Fit a(p) = am * b * p / (1 + b * p) by grid search minimizing the squared error.
    Returns [am, b]."""
    best_err = math.inf
    best = [0.0, 0.0]

    for am in _frange(am_min, am_max, am_step):
        for b in _frange(b_min, b_max, b_step):
            err = sum((ai - am * b * pi / (1 + b * pi)) ** 2 for pi, ai in zip(p, a))
            if err < best_err:
                best_err, best = err, [am, b]
    return best
