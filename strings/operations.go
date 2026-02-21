// Package strings provides string manipulation utilities including case
// conversion, character analysis, reversal, palindrome checking, tokenization,
// and alternate merging.
package strings

import (
	"strings"
	"unicode"
)

// ToUpperCase converts every character in s to its uppercase equivalent.
// Delegates to the standard library's strings.ToUpper which handles Unicode.
//
// Example: "Hello" → "HELLO"
//
// Time complexity: O(n)
func ToUpperCase(s string) string {
	return strings.ToUpper(s)
}

// CountVowelsConsonants counts the number of vowels (a, e, i, o, u) and
// consonants in s. Non-letter characters (digits, spaces, punctuation) are
// ignored. The check is case-insensitive.
//
// Returns two named values: vowels and consonants.
//
// Time complexity: O(n)
func CountVowelsConsonants(s string) (vowels, consonants int) {
	for _, ch := range s {
		if unicode.IsLetter(ch) {
			lower := unicode.ToLower(ch) // Normalize to lowercase for comparison.
			if lower == 'a' || lower == 'e' || lower == 'i' || lower == 'o' || lower == 'u' {
				vowels++
			} else {
				consonants++
			}
		}
	}
	return
}

// ReverseString reverses a string using the two-pointer swap technique.
// It converts to []rune first to correctly handle multi-byte Unicode characters.
//
// Example: "Hello" → "olleH"
//
// Time complexity:  O(n)
// Space complexity: O(n) for the rune slice copy
func ReverseString(s string) string {
	runes := []rune(s) // Convert to runes to handle Unicode correctly.
	n := len(runes)
	for i := 0; i < n/2; i++ {
		runes[i], runes[n-1-i] = runes[n-1-i], runes[i] // Swap from both ends inward.
	}
	return string(runes)
}

// IsPalindrome checks whether a string reads the same forwards and backwards.
// The comparison is case-sensitive and includes all characters.
//
// Examples: "racecar" → true, "hello" → false, "" → true
//
// Time complexity:  O(n)
// Space complexity: O(n) for the rune slice
func IsPalindrome(s string) bool {
	runes := []rune(s)
	n := len(runes)
	for i := 0; i < n/2; i++ {
		if runes[i] != runes[n-1-i] {
			return false // Mismatch found — not a palindrome.
		}
	}
	return true // All character pairs matched.
}

// Tokenize splits a string into substrings separated by the given delimiter.
// Wraps the standard library's strings.Split.
//
// Example: Tokenize("x=10;y=20;z=30", ";") → ["x=10", "y=20", "z=30"]
//
// Time complexity: O(n)
func Tokenize(s, delimiter string) []string {
	return strings.Split(s, delimiter)
}

// MergeAlternately interleaves two strings character by character.
// When one string is exhausted, the remaining characters of the other
// are appended to the result.
//
// Uses strings.Builder for efficient concatenation (avoids repeated
// string allocations that += would cause).
//
// Example: MergeAlternately("abc", "defg") → "adbecfg"
//
// Time complexity:  O(n + m)
// Space complexity: O(n + m)
func MergeAlternately(word1, word2 string) string {
	var result strings.Builder
	len1, len2 := len(word1), len(word2)
	maxLen := len1
	if len2 > maxLen {
		maxLen = len2
	}

	for i := 0; i < maxLen; i++ {
		if i < len1 {
			result.WriteByte(word1[i]) // Take next char from word1 if available.
		}
		if i < len2 {
			result.WriteByte(word2[i]) // Take next char from word2 if available.
		}
	}

	return result.String()
}
