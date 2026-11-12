from math import isfinite

from matrix import Matrix, mul_vec
from vector import Vector

from ._checks import square_system


def gauss_seidel(a: Matrix, b: Vector, max_iter: int, tol: float) -> Vector:
    """Solve Ax = b iteratively. Raises RuntimeError if it does not converge."""
    a = square_system(a, b)
    n = len(b)
    x = [0.0] * n
    for _ in range(max_iter):
        for i, row in enumerate(a):
            if row[i] == 0:
                raise ValueError("zero diagonal element in gauss_seidel")
            s = sum(v * x[k] for k, v in enumerate(row) if k != i)
            x[i] = (b[i] - s) / row[i]

        ax = mul_vec(a, x)
        if not all(map(isfinite, ax)):
            raise RuntimeError("did not converge")

        if sum(abs(p - q) for p, q in zip(ax, b)) < tol:
            return x
    raise RuntimeError("did not converge")
