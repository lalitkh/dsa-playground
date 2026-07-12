package ds

import "testing"

func TestToUpperCase(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"hello", "HELLO"},
		{"World", "WORLD"},
		{"GoLang", "GOLANG"},
		{"", ""},
	}

	for _, tt := range tests {
		result := ToUpperCase(tt.input)
		if result != tt.expected {
			t.Errorf("ToUpperCase(%q) = %q; expected %q", tt.input, result, tt.expected)
		}
	}
}

func TestCountVowelsConsonants(t *testing.T) {
	tests := []struct {
		input              string
		expectedVowels     int
		expectedConsonants int
	}{
		{"hello", 2, 3},
		{"WORLD", 1, 4},
		{"aeiou", 5, 0},
		{"bcdfg", 0, 5},
		{"Hello World", 3, 7},
		{"", 0, 0},
	}

	for _, tt := range tests {
		vowels, consonants := CountVowelsConsonants(tt.input)
		if vowels != tt.expectedVowels || consonants != tt.expectedConsonants {
			t.Errorf("CountVowelsConsonants(%q) = (%d, %d); expected (%d, %d)",
				tt.input, vowels, consonants, tt.expectedVowels, tt.expectedConsonants)
		}
	}
}

func TestReverseString(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"hello", "olleh"},
		{"Go", "oG"},
		{"racecar", "racecar"},
		{"", ""},
		{"a", "a"},
	}

	for _, tt := range tests {
		result := ReverseString(tt.input)
		if result != tt.expected {
			t.Errorf("ReverseString(%q) = %q; expected %q", tt.input, result, tt.expected)
		}
	}
}

func TestIsStringPalindrome(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{"racecar", true},
		{"hello", false},
		{"madam", true},
		{"a", true},
		{"", true},
		{"noon", true},
	}

	for _, tt := range tests {
		result := IsStringPalindrome(tt.input)
		if result != tt.expected {
			t.Errorf("IsStringPalindrome(%q) = %v; expected %v", tt.input, result, tt.expected)
		}
	}
}

func TestTokenize(t *testing.T) {
	tests := []struct {
		input     string
		delimiter string
		expected  int
	}{
		{"x=10;y=20;z=30", ";", 3},
		{"a,b,c,d", ",", 4},
		{"hello", ",", 1},
		{"", ",", 1},
	}

	for _, tt := range tests {
		result := Tokenize(tt.input, tt.delimiter)
		if len(result) != tt.expected {
			t.Errorf("Tokenize(%q, %q) returned %d tokens; expected %d",
				tt.input, tt.delimiter, len(result), tt.expected)
		}
	}
}

func TestMergeAlternately(t *testing.T) {
	tests := []struct {
		word1    string
		word2    string
		expected string
	}{
		{"abc", "def", "adbecf"},
		{"ab", "defg", "adbefg"},
		{"abcd", "ef", "aebfcd"},
		{"", "abc", "abc"},
		{"abc", "", "abc"},
	}

	for _, tt := range tests {
		result := MergeAlternately(tt.word1, tt.word2)
		if result != tt.expected {
			t.Errorf("MergeAlternately(%q, %q) = %q; expected %q",
				tt.word1, tt.word2, result, tt.expected)
		}
	}
}

func BenchmarkReverseString(b *testing.B) {
	s := "The quick brown fox jumps over the lazy dog"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ReverseString(s)
	}
}

func BenchmarkMergeAlternately(b *testing.B) {
	word1 := "abcdefghij"
	word2 := "klmnopqrst"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		MergeAlternately(word1, word2)
	}
}
