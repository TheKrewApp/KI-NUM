from matrix import Matrix
from vector import Vector


def square_system(a: Matrix, b: Vector) -> Matrix:
    """Validate that Ax = b is a square system and return A as a Matrix."""
    n = len(b)
    if n == 0 or len(a) != n or any(len(row) != n for row in a):
        raise ValueError("a must be a square matrix matching the length of b")
    return Matrix(a)
