package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "leading, trailing, and repeated spaces",
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			name:     "spaces only",
			input:    "   ",
			expected: []string{},
		},
		{
			name:     "one word",
			input:    "hello",
			expected: []string{"hello"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf("%s: got %d words, want %d", c.name, len(actual), len(c.expected))
			continue
		}

		for i, expectedWord := range c.expected {
			if actual[i] != expectedWord {
				t.Errorf("%s: word %d is %q, want %q", c.name, i, actual[i], expectedWord)
			}
		}
	}
}
