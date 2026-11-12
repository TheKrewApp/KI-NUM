import matrix
from matrix import Matrix
from vector import Vector2

from .gausspivot import GaussPivot


def LSS(A: Matrix, y: Vector2):
    """LSS solves the least squares problem for A*x = y.
    Returns the least squares solution vector x."""
    AT = matrix.Transpose(A)
    ATA = matrix.Mul(AT, A)
    ATy = matrix.MulVec(AT, y)
    return GaussPivot(ATA, ATy)
