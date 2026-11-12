import matplotlib

matplotlib.use("Agg")
import matplotlib.pyplot as plt  # noqa: E402

from vector import Vector  # noqa: E402


class Graph:
    def __init__(self, label: str, xaxis: str, yaxis: str):
        self.label, self.xaxis, self.yaxis = label, xaxis, yaxis
        self._fig, self._ax = plt.subplots()
        self._ax.set_title(label)
        self._ax.set_xlabel(xaxis)
        self._ax.set_ylabel(yaxis)

    def add_scatter(self, x: Vector, y: Vector, color="tab:purple") -> None:
        self._ax.scatter(x, y, color=color)

    def add_line(self, x: Vector, y: Vector, color="tab:blue", width: float = 1) -> None:
        self._ax.plot(x, y, color=color, linewidth=width)

    def save(self, filename: str, width: float = 12, height: float = 8) -> None:
        """Save as an image; width / height are in inches."""
        self._fig.set_size_inches(width, height)
        self._fig.savefig(filename)
        plt.close(self._fig)
