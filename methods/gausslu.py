import logging

from matrix import Matrix
from vector import fdiv

log = logging.getLogger("num")


def GaussLU(m: Matrix):
    a = m.Copy()
    n = len(a)
    if n != len(a[0]):
        log.error("Mismatched lenghts")
        return None

    for k in range(n - 1):
        if a[k][k] == 0:
            log.error("zero pivot encountered in GaussLU")
            return None

        for i in range(k + 1, n):
            c = -fdiv(a[i][k], a[k][k])
            a[i][k] = -c
            for j in range(k + 1, n):
                a[i][j] += c * a[k][j]
    return a
