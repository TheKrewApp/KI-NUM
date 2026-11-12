from __future__ import annotations

from vector import Vector


class Matrix(list):
    """A matrix stored as a list of rows (each row a list of floats)."""

    @classmethod
    def zeros(cls, rows: int, cols: int | None = None) -> Matrix:
        cols = rows if cols is None else cols
        return cls([0.0] * cols for _ in range(rows))

    @property
    def shape(self) -> tuple[int, int]:
        return len(self), len(self[0]) if self else 0

    def fill(self, value: float) -> None:
        for row in self:
            row[:] = [value] * len(row)

    def bind(self, b: Vector) -> Matrix:
        """Return the augmented matrix [A | b]."""
        if not self or len(self) != len(b):
            raise ValueError("dimension mismatch in bind")
        return Matrix([*row, bi] for row, bi in zip(self, b))

    def lower_tri(self) -> Matrix:
        """Unit lower triangular part (ones on the diagonal)."""
        n = len(self)
        return Matrix(
            [self[i][j] if i > j else float(i == j) for j in range(n)]
            for i in range(n)
        )

    def upper_tri(self) -> Matrix:
        """Upper triangular part (including the diagonal)."""
        n = len(self)
        return Matrix(
            [self[i][j] if i <= j else 0.0 for j in range(n)] for i in range(n)
        )

    def lu_decompose(self) -> None:
        """In-place LU decomposition (L below the diagonal, U on and above it)."""
        n = len(self)
        for k in range(n):
            for i in range(k + 1, n):
                x = self[i][k] / self[k][k]
                for j in range(k, n):
                    self[i][j], self[i][k] = self[i][j] - x * self[k][j], x

    def from_lu(self) -> None:
        """In-place reconstruction of A from a matrix holding the LU factors."""
        product = mul(self.lower_tri(), self.upper_tri())
        for row, new_row in zip(self, product):
            row[:] = new_row

    def copy(self) -> Matrix:
        return Matrix(list(row) for row in self)


def mul(a: Matrix, b: Matrix) -> Matrix:
    if not a or not b or len(a[0]) != len(b):
        raise ValueError("dimension mismatch in mul")
    return Matrix([sum(x * y for x, y in zip(row, col)) for col in zip(*b)] for row in a)


def mul_vec(a: Matrix, v: Vector) -> Vector:
    if not a or len(a[0]) != len(v):
        raise ValueError("dimension mismatch in mul_vec")
    return [sum(x * y for x, y in zip(row, v)) for row in a]


def transpose(a: Matrix) -> Matrix:
    return Matrix(list(col) for col in zip(*a))
