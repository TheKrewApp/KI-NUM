import math

# Go: type Vector2 []float64 / type Vector2i []int
Vector2 = list
Vector2i = list


def fdiv(a: float, b: float) -> float:
    """IEEE-754 division (like Go): x/0 gives +-Inf or NaN instead of raising."""
    try:
        return a / b
    except ZeroDivisionError:
        if a == 0 or math.isnan(a):
            return math.nan
        return math.copysign(math.inf, a) * math.copysign(1.0, b)
