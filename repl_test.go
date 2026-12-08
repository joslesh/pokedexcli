package main

import (
	"testing"
	"reflect"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input	  string
		expected []string
	}{
		{
			input: "      hello    world     ",
			expected: []string{"hello", "world"},
		},
		{
			input: "Charmander  Bulbasaur     PIKACHU",
			expected: []string{"charmander", "bulbasaur", "pikachu"},
		},

	}

	for i, c := range cases {
		actual := cleanInput(c.input)
		
		if !reflect.DeepEqual(c.expected, actual) {
			t.Errorf("test %d: expected: %v, got: %v", i+1, c.expected, actual)
		}
	}
}

