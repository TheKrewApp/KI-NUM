import logging
import os
import tempfile
import time

import matrix
import methods
import plotting
from vector import Vector2

N10 = 10
N20 = 20

maxIter = 100000000
tol = 0.000000000001

res = 100

w = 15
h = 9

log = logging.getLogger("num")


def main():
    #  LOGGING
    logging.basicConfig(level=logging.WARNING, format="%(levelname)s %(message)s")
    log.setLevel(logging.DEBUG)
    timestamp = int(time.time())
    fh = logging.FileHandler(os.path.join(tempfile.gettempdir(), f"num-{timestamp}"))
    log.addHandler(fh)

    # Ax=b
    # A_ij = 1- (1/i+j-1)
    # Main matrix

    # for i,j := 1 ... N
    # For 1) N = 10 | 2) N = 20

    # ab=1
    # Values vector

    def solve(N):
        A = matrix.NewMatrix(N)

        b = Vector2()
        x = Vector2()

        t = Vector2([0.0] * res)
        # Setaveni matice + vysledkova matice
        midpoints = Vector2()
        for i in range(N):
            for j in range(N):
                A[i][j] = 1.0 - (1.0 / (float(i + 1) + float(j + 1) - 1.0))
            b.append(1.0)
            x.append(float(i + 1))
            if i < N - 1:
                midpoints.append(float(i + 1) + 0.5)

        for i in range(res):
            t[i] = float(i + 1) * float(N) / float(res)

        # Vypocitani matice
        yAxis = methods.GaussPivot(A, b)

        # Ziskani koeficientu pro matici
        v = methods.Vandermonde(x, yAxis)

        # Ziskani hodnot pro stredove hodnoty
        valuesAtMidpoints = methods.Horner(midpoints, v)

        # Ziskani polinomu
        hv = methods.Horner(t, v)
        return x, t, midpoints, yAxis, valuesAtMidpoints, hv

    #  N = 10
    x10, t10, midpoints10, yAxis10, valuesAtMidpoints10, h10 = solve(N10)
    #  N = 20
    x20, t20, midpoints20, yAxis20, valuesAtMidpoints20, h20 = solve(N20)

    avg10 = sum(valuesAtMidpoints10) / len(valuesAtMidpoints10)
    log.info("Stredni hodnota p(i) (N=10): %s", avg10)

    avg20 = sum(valuesAtMidpoints20) / len(valuesAtMidpoints20)
    log.info("Stredni hodnota p(i) (N=20): %s", avg20)

    # Kresleni grafu
    g10 = plotting.NewGraph("Linearni rovice N10", "i", "x")
    g10.AddLine(t10, h10, res, (255, 255, 255, 0), 1)
    g10.AddScatter(midpoints10, valuesAtMidpoints10, N10 - 1, (0, 255, 255, 1))
    g10.AddScatter(x10, yAxis10, N10, (255, 0, 255, 1))

    # Kresleni grafu
    g20 = plotting.NewGraph("Linearni rovice N20", "i", "x")
    g20.AddLine(t20, h20, res, (255, 255, 255, 0), 1)
    g20.AddScatter(midpoints20, valuesAtMidpoints20, N20 - 1, (0, 255, 255, 1))
    g20.AddScatter(x20, yAxis20, N20, (255, 0, 255, 1))

    g10.Save(w, h, "n10.png")
    g20.Save(w, h, "n20.png")


if __name__ == "__main__":
    main()
