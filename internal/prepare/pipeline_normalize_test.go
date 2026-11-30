// Copyright The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package prepare

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPipeline__normalizeStep(t *testing.T) {
	got := LowerAndRemovePunctuation("Nicolás Maduro")
	require.Equal(t, "nicolas maduro", got)
}

// TestLowerAndRemovePunctuation ensures we are trimming and UTF-8 normalizing strings
// as expected. This is needed since our datafiles are normalized for us.
func TestLowerAndRemovePunctuation(t *testing.T) {
	tests := []struct {
		name, input, expected string
	}{
		{"remove accents", "nicolás maduro", "nicolas maduro"},
		{"convert IAcute", "Delcy Rodríguez", "delcy rodriguez"},
		{"issue 58", "Raúl Castro", "raul castro"},
		{"remove hyphen", "ANGLO-CARIBBEAN ", "anglo caribbean"},
		// Issue 483
		{"issue 483 #1", "11420 CORP.", "11420 corp"},
		{"issue 483 #2", "11,420.2-1 CORP.", "11 420 2 1 corp"},
		// was from norm.Name
		{
			name:     "standard name",
			input:    "AEROCARIBBEAN AIRLINES",
			expected: "aerocaribbean airlines",
		},
		{
			name:     "name with punctuation",
			input:    "ANGLO-CARIBBEAN CO., LTD.",
			expected: "anglo caribbean co ltd",
		},
		{
			name:     "extra whitespace",
			input:    "  BANCO   NACIONAL  DE   CUBA  ",
			expected: "banco nacional de cuba",
		},
		{
			name:     "mixed case with special chars",
			input:    "Banco.Nacional_de@Cuba",
			expected: "banco nacional de cuba",
		},
		{
			name:     "empty string",
			input:    "",
			expected: "",
		},
		{
			name:     "only special chars",
			input:    ".,!@#$%^&*()",
			expected: "",
		},
		{
			name:     "possessive apostrophe stays on the token",
			input:    "GINO'S AUTO MART INC",
			expected: "ginos auto mart inc",
		},
		{
			name:     "curly possessive apostrophe",
			input:    "GINO’S AUTO MART INC",
			expected: "ginos auto mart inc",
		},
		{
			name:     "O'Brien keeps a space at the apostrophe",
			input:    "O'Brien",
			expected: "o brien",
		},
		{
			name:     "O'Doyle keeps a space at the apostrophe",
			input:    "O'Doyle Grazing Co",
			expected: "o doyle grazing co",
		},
		{
			name:     "Ma'agan keeps a space at the apostrophe",
			input:    "Ma'agan",
			expected: "ma agan",
		},
		{
			name:     "leading 's is not a possessive",
			input:    "'s-Hertogenbosch",
			expected: "s hertogenbosch",
		},
		{
			name:     "possessive after s is dropped",
			input:    "Jones's",
			expected: "jones",
		},
		{
			name:     "possessive after s before a word",
			input:    "Jones's Auto",
			expected: "jones auto",
		},
		{
			name:     "James's possessive after s",
			input:    "James's",
			expected: "james",
		},
		{
			name:     "curly possessive after s",
			input:    "Jones’s Auto",
			expected: "jones auto",
		},
		{
			name:     "trailing plural apostrophe",
			input:    "Brothers'",
			expected: "brothers",
		},
		{
			name:     "plural apostrophe before a word",
			input:    "Brothers' Trading",
			expected: "brothers trading",
		},
		{
			name:     "backtick possessive",
			input:    "GINO`S",
			expected: "ginos",
		},
		{
			name:     "backtick keeps a space at the apostrophe",
			input:    "O`Brien",
			expected: "o brien",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			guess := LowerAndRemovePunctuation(tc.input)
			require.Equal(t, tc.expected, guess)
		})
	}
}
