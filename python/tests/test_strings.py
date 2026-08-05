"""Tests for string functions."""

import unittest

import sys
import os
sys.path.insert(0, os.path.join(os.path.dirname(__file__), ".."))

from ds import (
    to_upper_case,
    count_vowels_consonants,
    reverse_string,
    is_string_palindrome,
    tokenize,
    merge_alternately,
)


class TestToUpperCase(unittest.TestCase):
    def test_to_upper(self):
        cases = [("hello", "HELLO"), ("World", "WORLD"), ("GoLang", "GOLANG"), ("", "")]
        for input, expected in cases:
            with self.subTest(input=input):
                self.assertEqual(to_upper_case(input), expected)


class TestCountVowelsConsonants(unittest.TestCase):
    def test_count(self):
        cases = [
            ("hello", 2, 3),
            ("WORLD", 1, 4),
            ("aeiou", 5, 0),
            ("bcdfg", 0, 5),
            ("Hello World", 3, 7),
            ("", 0, 0),
        ]
        for input, expected_vowels, expected_consonants in cases:
            with self.subTest(input=input):
                self.assertEqual(count_vowels_consonants(input), (expected_vowels, expected_consonants))


class TestReverseString(unittest.TestCase):
    def test_reverse(self):
        cases = [("hello", "olleh"), ("Go", "oG"), ("racecar", "racecar"), ("", ""), ("a", "a")]
        for input, expected in cases:
            with self.subTest(input=input):
                self.assertEqual(reverse_string(input), expected)


class TestIsStringPalindrome(unittest.TestCase):
    def test_palindrome(self):
        cases = [
            ("racecar", True), ("hello", False), ("madam", True),
            ("a", True), ("", True), ("noon", True),
        ]
        for input, expected in cases:
            with self.subTest(input=input):
                self.assertEqual(is_string_palindrome(input), expected)


class TestTokenize(unittest.TestCase):
    def test_tokenize(self):
        cases = [
            ("x=10;y=20;z=30", ";", 3),
            ("a,b,c,d", ",", 4),
            ("hello", ",", 1),
            ("", ",", 1),
        ]
        for input, delimiter, expected in cases:
            with self.subTest(input=input, delimiter=delimiter):
                self.assertEqual(len(tokenize(input, delimiter)), expected)


class TestMergeAlternately(unittest.TestCase):
    def test_merge(self):
        cases = [
            ("abc", "def", "adbecf"),
            ("ab", "defg", "adbefg"),
            ("abcd", "ef", "aebfcd"),
            ("", "abc", "abc"),
            ("abc", "", "abc"),
        ]
        for word1, word2, expected in cases:
            with self.subTest(word1=word1, word2=word2):
                self.assertEqual(merge_alternately(word1, word2), expected)


if __name__ == "__main__":
    unittest.main()
