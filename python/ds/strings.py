"""String manipulation functions in Python."""

def to_upper_case(s: str) -> str:
    """Converts every character in s to uppercase."""
    return s.upper()


def count_vowels_consonants(s: str) -> tuple[int, int]:
    """Counts vowels (a, e, i, o, u) and consonants in s. Ignores non-letters."""
    vowels = 0
    consonants = 0
    vowel_set = {'a', 'e', 'i', 'o', 'u'}
    for ch in s:
        if ch.isalpha():
            if ch.lower() in vowel_set:
                vowels += 1
            else:
                consonants += 1
    return vowels, consonants


def reverse_string(s: str) -> str:
    """Reverses a string."""
    return s[::-1]


def is_string_palindrome(s: str) -> bool:
    """Checks whether a string reads the same forwards and backwards."""
    return s == s[::-1]


def tokenize(s: str, delimiter: str) -> list[str]:
    """Splits a string into substrings separated by the given delimiter."""
    return s.split(delimiter)


def merge_alternately(word1: str, word2: str) -> str:
    """Interleaves two strings character by character."""
    result = []
    len1, len2 = len(word1), len(word2)
    max_len = max(len1, len2)

    for i in range(max_len):
        if i < len1:
            result.append(word1[i])
        if i < len2:
            result.append(word2[i])

    return "".join(result)


# Go compatibility aliases
ToUpperCase = to_upper_case
CountVowelsConsonants = count_vowels_consonants
ReverseString = reverse_string
IsStringPalindrome = is_string_palindrome
Tokenize = tokenize
MergeAlternately = merge_alternately
