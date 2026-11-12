from vector import Vector


def horner(t: Vector, coefs: Vector) -> Vector:
    """Evaluate the polynomial with coefficients `coefs` (lowest degree first) at each t."""
    if not t or not coefs:
        raise ValueError("empty input is not supported")

    def evaluate(x: float) -> float:
        acc = 0.0
        for c in reversed(coefs):
            acc = acc * x + c
        return acc

    return [evaluate(x) for x in t]
