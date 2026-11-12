import logging

from vector import Vector2, fdiv

log = logging.getLogger("num")


class Matrix(list):
    """Matrix is a list of rows (each row a list of floats)."""

    # ---------------------------------------------
    #   Class Methods
    # ---------------------------------------------

    def Fill(self, n: float) -> None:
        for i in range(len(self)):
            for k in range(len(self[i])):
                self[i][k] = n

    def Bind(self, b):
        if len(self) == 0 or len(self) != len(b):
            log.error("dimension mismatch in Bind")
            return None
        return Matrix([list(self[i]) + [b[i]] for i in range(len(b))])

    def LowerTri(self) -> "Matrix":
        n = len(self)
        L = Matrix()
        for i in range(n):
            row = [0.0] * n
            for j in range(n):
                if i > j:
                    row[j] = self[i][j]  # below diagonal
                elif i == j:
                    row[j] = 1  # diagonal
                else:
                    row[j] = 0  # above diagonal
            L.append(row)
        return L

    def UpperTri(self) -> "Matrix":
        n = len(self)
        U = Matrix()
        for i in range(n):
            row = [0.0] * n
            for j in range(n):
                if i <= j:
                    row[j] = self[i][j]  # on or above diagonal
                else:
                    row[j] = 0  # below diagonal
            U.append(row)
        return U

    def LUDecompose(self) -> None:
        n = len(self)
        for k in range(n):
            for i in range(k + 1, n):
                x = fdiv(self[i][k], self[k][k])
                for j in range(k, n):
                    self[i][j], self[i][k] = self[i][j] - x * self[k][j], x

    def FromLU(self) -> None:
        L = self.LowerTri()
        U = self.UpperTri()
        n = len(self)
        for i in range(n):
            for j in range(n):
                s = 0.0
                for k in range(n):
                    s += L[i][k] * U[k][j]
                self[i][j] = s

    def Copy(self) -> "Matrix":
        return Matrix([list(row) for row in self])


def NewMatrix(s: int) -> Matrix:
    return Matrix([[0.0] * s for _ in range(s)])


def Mul(A, B):
    if len(A) == 0 or len(B) == 0 or len(A[0]) != len(B):
        log.error("dimension mismatch in Mul")
        return None
    rows = len(A)
    cols = len(B[0])
    inner = len(B)
    C = NewMatrix(rows)
    # NOTE: like the Go version, C is rows x rows (square)
    for i in range(rows):
        for j in range(cols):
            s = 0.0
            for k in range(inner):
                s += A[i][k] * B[k][j]
            C[i][j] = s
    return C


def MulVec(A, v):
    lA = len(A)
    lv = len(v)
    if lA == 0 or len(A[0]) != lv:
        log.error("dimension mismatch in MulVec")
        return None
    Av = Vector2([0.0] * lA)
    for i in range(lA):
        s = 0.0
        for j in range(lv):
            s += A[i][j] * v[j]
        Av[i] = s
    return Av


def Transpose(A):
    if len(A) == 0:
        return Matrix()
    rows = len(A)
    cols = len(A[0])
    T = NewMatrix(cols)
    for i in range(rows):
        for j in range(cols):
            T[j][i] = A[i][j]
    return T
