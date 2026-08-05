"""Bitwise operations module in Python."""

class BitwiseResult:
    """Holds maximum values for AND, OR, XOR operations."""
    def __init__(self, max_and: int = 0, max_or: int = 0, max_xor: int = 0):
        self.MaxAnd = max_and
        self.MaxOr = max_or
        self.MaxXor = max_xor


def calculate_maximum(n: int, k: int) -> BitwiseResult:
    """Evaluates every unique pair (i, j) with 1 <= i < j <= n and returns max AND, OR, XOR < k."""
    result = BitwiseResult()

    for i in range(1, n + 1):
        for j in range(i + 1, n + 1):
            and_result = i & j
            or_result = i | j
            xor_result = i ^ j

            if and_result < k and and_result > result.MaxAnd:
                result.MaxAnd = and_result
            if or_result < k and or_result > result.MaxOr:
                result.MaxOr = or_result
            if xor_result < k and xor_result > result.MaxXor:
                result.MaxXor = xor_result

    return result


# Go compatibility aliases
bitwise_result = BitwiseResult
BitwiseResult = BitwiseResult
CalculateMaximum = calculate_maximum
calculate_maximum = calculate_maximum
