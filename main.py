import logging
import tempfile
import time
from pathlib import Path

import methods
import plotting
from matrix import Matrix

N10 = 10
N20 = 20

MAX_ITER = 100_000_000
TOL = 1e-12

RES = 100

W = 15
H = 9

log = logging.getLogger("num")


def solve(n: int):
    """Solve A x = 1 with A_ij = 1 - 1 / (i + j - 1), interpolate and evaluate."""
    # Setaveni matice + vysledkova matice
    a = Matrix([1.0 - 1.0 / (i + j - 1) for j in range(1, n + 1)] for i in range(1, n + 1))
    b = [1.0] * n
    x = [float(i) for i in range(1, n + 1)]
    midpoints = [i + 0.5 for i in range(1, n)]
    t = [i * n / RES for i in range(1, RES + 1)]

    # Vypocitani matice
    y_axis = methods.gauss_pivot(a, b)
    # Ziskani koeficientu pro matici
    coefs = methods.vandermonde(x, y_axis)
    # Ziskani hodnot pro stredove hodnoty
    at_midpoints = methods.horner(midpoints, coefs)
    # Ziskani polinomu
    curve = methods.horner(t, coefs)
    return x, y_axis, midpoints, at_midpoints, t, curve


def main() -> None:
    log.setLevel(logging.DEBUG)
    log.addHandler(logging.FileHandler(Path(tempfile.gettempdir()) / f"num-{int(time.time())}"))
    log.addHandler(logging.StreamHandler())

    for n in (N10, N20):
        x, y_axis, midpoints, at_midpoints, t, curve = solve(n)
        log.info("Stredni hodnota p(i) (N=%d): %s", n, sum(at_midpoints) / len(at_midpoints))

        # Kresleni grafu
        g = plotting.Graph(f"Linearni rovice N{n}", "i", "x")
        g.add_line(t, curve, color="black")
        g.add_scatter(midpoints, at_midpoints, color="tab:cyan")
        g.add_scatter(x, y_axis, color="tab:purple")
        g.save(f"n{n}.png", W, H)


if __name__ == "__main__":
    main()
