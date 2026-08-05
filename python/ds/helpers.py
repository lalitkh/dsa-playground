"""Helper utility functions."""

def find_gcd(a: int, b: int) -> int:
    """Finds the greatest common divisor of two integers using the Euclidean algorithm."""
    a, b = abs(a), abs(b)
    while b != 0:
        a, b = b, a % b
    return a


# Go compatibility alias
FindGCD = find_gcd
