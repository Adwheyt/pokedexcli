package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct{
		input string
		expected []string
	}{
		{input: "   hello world   ", expected: []string{"hello", "world"},},
		{input: "Cart Qwewe FarzaB", expected: []string{"cart", "qwewe", "farzab"},},
		{input: "   ", expected: []string{},},
		{input: "minstrel CARTS THE WAY TO bay123", expected: []string{"minstrel", "carts", "the", "way", "to", "bay123"},},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("Actual number of words different form expected\n")
		}

		for idx, _ := range actual {
			if actual[idx] != c.expected[idx] {
				t.Errorf("Expected %v, got %v", actual[idx], c.expected[idx])
			}
		}
	}
}
