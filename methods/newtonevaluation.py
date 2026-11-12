from vector import Vector


def newton_evaluation(t: Vector, x: Vector, coef: Vector) -> Vector:
    """Evaluate a Newton-form polynomial (coefficients from newton_interpolation) at each t."""
    if not t or not x or not coef:
        raise ValueError("empty input is not supported")

    res = [coef[-1]] * len(t)
    for xi, ci in zip(reversed(x[: len(coef) - 1]), reversed(coef[:-1])):
        res = [r * (tj - xi) + ci for r, tj in zip(res, t)]
    return res
