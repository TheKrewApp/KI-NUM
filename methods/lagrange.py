from math import prod

from vector import Vector


def lagrange(t: Vector, x: Vector, y: Vector) -> Vector:
    """Evaluate the Lagrange interpolating polynomial through (x, y) at each t."""
    if len(x) != len(y):
        raise ValueError("mismatched lengths for x and y")
    if not x or not t:
        raise ValueError("empty input is not supported")

    return [
        sum(
            yi * prod((tk - xj) / (xi - xj) for j, xj in enumerate(x) if j != i)
            for i, (xi, yi) in enumerate(zip(x, y))
        )
        for tk in t
    ]
