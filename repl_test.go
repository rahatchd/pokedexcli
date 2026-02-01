package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    " hello world ",
			expected: []string{"hello", "world"},
		},
		{
			input:    " hello CaSE ",
			expected: []string{"hello", "case"},
		},
		{
			input:    "oneword",
			expected: []string{"oneword"},
		},
		{
			input:    "a couple of different words",
			expected: []string{"a", "couple", "of", "different", "words"},
		},
		{
			input:    "Charmander Bulbasaur PIKACHU",
			expected: []string{"charmander", "bulbasaur", "pikachu"},
		},
		{
			input: 	  "",
			expected: nil,
		},
	}

	for _, c := range cases {
		output := cleanInput(c.input)
		expected := c.expected
		if len(output) != len(expected) {
			t.Errorf("Output len %d does not match expected len %d", len(output), len(expected))
		}
		for i := range output {
			if output[i] != expected[i] {
				t.Errorf("Output %s doesn't match expected %s at index %d", output[i], expected[i], i)
			}
		}
	}
}
