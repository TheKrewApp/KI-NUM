import matplotlib

matplotlib.use("Agg")
import matplotlib.pyplot as plt  # noqa: E402

from vector import Vector2  # noqa: E402


def _rgba(c):
    """color.RGBA{R,G,B,A} 0-255 tuple -> matplotlib 0-1 tuple."""
    return tuple(v / 255.0 for v in c)


class Graph:
    def __init__(self, label: str, xaxis: str, yaxis: str):
        self.Label = label
        self.Xaxis = xaxis
        self.Yaxis = yaxis
        self._fig, self._ax = plt.subplots()
        self._ax.set_title(label)
        self._ax.set_xlabel(xaxis)
        self._ax.set_ylabel(yaxis)

    def AddScatter(self, x: Vector2, y: Vector2, res: int, color):
        self._ax.scatter(list(x[:res]), list(y[:res]), color=_rgba(color))

    def AddLine(self, x: Vector2, y: Vector2, res: int, color, width: float):
        self._ax.plot(list(x[:res]), list(y[:res]), color=_rgba(color), linewidth=width)

    def Save(self, width: float, height: float, filename: str):
        """width / height in inches."""
        self._fig.set_size_inches(width, height)
        self._fig.savefig(filename)


def NewGraph(label: str, xaxis: str, yaxis: str) -> Graph:
    return Graph(label, xaxis, yaxis)
