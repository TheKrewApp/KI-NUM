from vector import Vector


def newton_interpolation(x: Vector, y: Vector) -> Vector:
    """Divided-difference coefficients of the Newton interpolating polynomial."""
    if not x or not y:
        raise ValueError("empty input is not supported")
    if len(x) != len(y):
        raise ValueError("mismatched lengths for x and y")

    n = len(x)
    coef = list(y)
    for i in range(1, n):
        for j in range(n - 1, i - 1, -1):
            coef[j] = (coef[j] - coef[j - 1]) / (x[j] - x[j - i])
    return coef
