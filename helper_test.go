package main

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "test 1 2 3",
			expected: []string{"test", "1", "2", "3"},
		},
		{
			input:    "OK ThIs is PRETtY CoOl",
			expected: []string{"ok", "this", "is", "pretty", "cool"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf("len(cleanInput(%s)) == %d; expected %d", c.input, len(actual), len(c.expected))
		}

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]

			if word != expectedWord {
				t.Errorf("words at index %d differ; actual = %s, expected = %s", i, word, expectedWord)
			}
		}
	}
}
