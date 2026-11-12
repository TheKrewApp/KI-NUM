from matrix import Matrix


def gauss_lu(m: Matrix) -> Matrix:
    """Return a new matrix holding the combined L and U factors of m."""
    a = Matrix(m).copy()
    n = len(a)
    if n == 0 or any(len(row) != n for row in a):
        raise ValueError("matrix must be square")

    for k in range(n - 1):
        if a[k][k] == 0:
            raise ValueError("zero pivot encountered in gauss_lu")

        for i in range(k + 1, n):
            c = -a[i][k] / a[k][k]
            a[i][k] = -c
            for j in range(k + 1, n):
                a[i][j] += c * a[k][j]
    return a
